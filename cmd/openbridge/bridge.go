package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"github.com/gorilla/websocket"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

type obj = map[string]any
type peer struct {
	conn             *websocket.Conn
	write            sync.Mutex
	pending          sync.Map
	done             chan struct{}
	id               string
	paused, evaluate bool
}
type lease struct {
	owner *peer
	until time.Time
}
type bridge struct {
	mu        sync.Mutex
	peers     []*peer
	leases    map[float64]lease
	mutations sync.Mutex
	dir       string
	paused    bool
}

func (p *peer) send(kind, id string, payload any) error {
	p.write.Lock()
	defer p.write.Unlock()
	p.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	return p.conn.WriteJSON(obj{"version": 1, "timestamp": time.Now().UnixMilli(), "type": kind, "payload": payload, "sessionId": p.id, "requestId": id})
}
func (b *bridge) tokens(token string, add bool) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	path := filepath.Join(b.dir, "pairing.json")
	var state struct {
		Tokens []string `json:"extensionTokens"`
	}
	data, err := os.ReadFile(path)
	if err == nil {
		if json.Unmarshal(data, &state) != nil {
			return false
		}
	} else if !os.IsNotExist(err) {
		return false
	}
	if token == "" {
		return false
	}
	if slices.Contains(state.Tokens, token) {
		return true
	}
	if !add {
		return false
	}
	state.Tokens = append(state.Tokens, token)
	data, _ = json.Marshal(state)
	return os.WriteFile(path+".tmp", data, 0600) == nil && os.Rename(path+".tmp", path) == nil
}
func (b *bridge) socket(w http.ResponseWriter, r *http.Request) {
	up := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool {
		o := r.Header.Get("Origin")
		return o == "" || strings.HasPrefix(o, "chrome-extension://")
	}}
	c, err := up.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	p := &peer{conn: c, done: make(chan struct{})}
	defer func() {
		close(p.done)
		c.Close()
		b.mu.Lock()
		defer b.mu.Unlock()
		b.peers = slices.DeleteFunc(b.peers, func(q *peer) bool { return q == p })
		for k, l := range b.leases {
			if l.owner == p {
				delete(b.leases, k)
			}
		}
	}()
	var challenge string
	authorized := false
	for {
		var m struct {
			Type, RequestId string
			Payload         json.RawMessage
		}
		if c.ReadJSON(&m) != nil {
			return
		}
		var data obj
		if json.Unmarshal(m.Payload, &data) != nil {
			return
		}
		switch m.Type {
		case "hello":
			if p.id != "" {
				return
			}
			p.id, _ = data["sessionId"].(string)
			if p.id == "" {
				return
			}
			token, _ := data["token"].(string)
			if !b.tokens(token, false) {
				challenge = rand.Text()
				if p.send("pair_challenge", "", obj{"challenge": challenge}) != nil {
					return
				}
				continue
			}
		case "pair_confirmed":
			token, _ := data["token"].(string)
			if authorized || challenge == "" || data["secret"] != challenge || !b.tokens(token, true) {
				return
			}
		case "event":
			if !authorized {
				return
			}
			details, _ := data["details"].(map[string]any)
			b.mu.Lock()
			if data["eventType"] == "config_changed" {
				if v, ok := details["value"].(bool); ok {
					switch details["key"] {
					case "paused":
						p.paused = v
					case "evaluate_enabled":
						p.evaluate = v
					}
				}
			}
			if data["eventType"] == "tab_closed" {
				if id, ok := details["tabId"].(float64); ok && b.leases[id].owner == p {
					delete(b.leases, id)
				}
			}
			b.mu.Unlock()
			continue
		case "command_result":
			if !authorized {
				return
			}
			if ch, ok := p.pending.LoadAndDelete(m.RequestId); ok {
				ch.(chan json.RawMessage) <- m.Payload
			}
			continue
		default:
			continue
		}
		authorized = true
		challenge = ""
		b.mu.Lock()
		for _, q := range b.peers {
			if q.id == p.id {
				q.conn.Close()
			}
		}
		b.peers = slices.DeleteFunc(b.peers, func(q *peer) bool { return q.id == p.id })
		b.peers = append(b.peers, p)
		b.mu.Unlock()
		if p.send("hello_ack", "", obj{"version": "0.1.0", "sessionId": p.id}) != nil {
			return
		}
	}
}
func failure(code, msg string) obj { return obj{"error": obj{"code": code, "message": msg}} }

type command struct {
	ToolName, SessionId string
	Args                obj
}

func (b *bridge) execute(ctx context.Context, q command) any {
	if _, ok := catalog[q.ToolName]; !ok {
		return failure("INVALID_PARAMS", "Unknown tool")
	}
	read := slices.Contains([]string{"browser_list_tabs", "browser_snapshot", "browser_screenshot", "browser_find_tab"}, q.ToolName)
	if !read {
		b.mutations.Lock()
		defer b.mutations.Unlock()
	}
	b.mu.Lock()
	var p *peer
	for _, candidate := range b.peers {
		if q.SessionId == "" || candidate.id == q.SessionId {
			p = candidate
			break
		}
	}
	if p == nil {
		b.mu.Unlock()
		return failure("NOT_PAIRED", "No connected extension")
	}
	if (b.paused || p.paused) && !read || q.ToolName == "browser_evaluate" && !p.evaluate {
		b.mu.Unlock()
		return failure("PERMISSION_DENIED", "Tool disabled or control paused")
	}
	now := time.Now()
	for k, l := range b.leases {
		if now.After(l.until) {
			delete(b.leases, k)
		} else if l.owner == p && !read {
			b.leases[k] = lease{p, now.Add(10 * time.Minute)}
		}
	}
	if id, ok := q.Args["tabId"].(float64); ok && q.ToolName == "browser_select_tab" {
		if l := b.leases[id]; l.owner != nil && l.owner != p {
			b.mu.Unlock()
			return failure("TAB_LEASED_BY_OTHER_SESSION", "Tab in use")
		}
		b.leases[id] = lease{p, now.Add(10 * time.Minute)}
	}
	b.mu.Unlock()
	if ctx.Err() != nil {
		return failure("INTERNAL_ERROR", "Request canceled")
	}
	id := rand.Text()
	ch := make(chan json.RawMessage, 1)
	p.pending.Store(id, ch)
	defer p.pending.Delete(id)
	if q.Args == nil {
		q.Args = obj{}
	}
	if err := p.send("command", id, obj{"name": q.ToolName, "args": q.Args}); err != nil {
		return failure("INTERNAL_ERROR", err.Error())
	}
	select {
	case data := <-ch:
		return data
	case <-p.done:
		return failure("INTERNAL_ERROR", "Extension disconnected")
	case <-ctx.Done():
		return failure("INTERNAL_ERROR", "Request canceled")
	case <-time.After(30 * time.Second):
		return failure("INTERNAL_ERROR", "Command timed out")
	}
}
func (b *bridge) api(port int) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		b.mu.Lock()
		defer b.mu.Unlock()
		ids := []string{}
		enabled := []string{}
		for _, p := range b.peers {
			ids = append(ids, p.id)
		}
		for tool := range catalog {
			if tool != "browser_evaluate" || len(b.peers) > 0 && b.peers[0].evaluate {
				enabled = append(enabled, tool)
			}
		}
		sort.Strings(enabled)
		json.NewEncoder(w).Encode(obj{"ok": true, "port": port, "connectedSessions": ids, "enabledTools": enabled, "paused": b.paused || len(b.peers) > 0 && b.peers[0].paused})
	})
	mux.HandleFunc("POST /command", func(w http.ResponseWriter, r *http.Request) {
		var q command
		if json.NewDecoder(r.Body).Decode(&q) != nil {
			http.Error(w, "Invalid command", 400)
			return
		}
		res := b.execute(r.Context(), q)
		raw, _ := json.Marshal(res)
		var check struct{ Error any }
		json.Unmarshal(raw, &check)
		if check.Error != nil {
			w.WriteHeader(400)
		}
		w.Write(raw)
	})
	mux.HandleFunc("POST /config", func(w http.ResponseWriter, r *http.Request) {
		var data struct{ Paused *bool }
		if json.NewDecoder(r.Body).Decode(&data) != nil {
			http.Error(w, "Invalid config", 400)
			return
		}
		b.mu.Lock()
		defer b.mu.Unlock()
		if data.Paused != nil {
			b.paused = *data.Paused
		}
		json.NewEncoder(w).Encode(obj{"ok": true, "paused": b.paused})
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") != "" || !strings.HasPrefix(r.Host, "127.0.0.1:") && !strings.HasPrefix(r.Host, "localhost:") {
			http.Error(w, "Forbidden", 403)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		mux.ServeHTTP(w, r)
	})
}
