package main

import (
	"context"
	"encoding/json"
	"github.com/gorilla/websocket"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPairedExtension(t *testing.T) {
	b := &bridge{dir: t.TempDir(), leases: map[float64]lease{}}
	srv := httptest.NewServer(http.HandlerFunc(b.socket))
	defer srv.Close()
	dial := func() *websocket.Conn {
		c, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	c := dial()
	send := func(kind string, p obj) {
		t.Helper()
		if e := c.WriteJSON(obj{"type": kind, "payload": p, "timestamp": time.Now().UnixMilli()}); e != nil {
			t.Fatal(e)
		}
	}
	read := func(kind string) obj {
		t.Helper()
		c.SetReadDeadline(time.Now().Add(2 * time.Second))
		var m obj
		if e := c.ReadJSON(&m); e != nil || m["type"] != kind {
			t.Fatalf("expected %s: %v %v", kind, e, m)
		}
		return m
	}
	send("hello", obj{"sessionId": "test"})
	challenge := read("pair_challenge")["payload"].(map[string]any)["challenge"]
	if got := b.execute(context.Background(), command{ToolName: "browser_list_tabs"}); got.(obj)["error"] == nil {
		t.Fatal("unpaired session visible")
	}
	send("pair_confirmed", obj{"secret": challenge, "token": "test-token"})
	read("hello_ack")
	c.Close()
	c = dial()
	defer c.Close()
	send("hello", obj{"sessionId": "test", "token": "test-token"})
	read("hello_ack")
	if got := b.execute(context.Background(), command{ToolName: "browser_evaluate"}); got.(obj)["error"] == nil {
		t.Fatal("evaluate enabled by default")
	}
	answer := make(chan any, 1)
	go func() { answer <- b.execute(context.Background(), command{ToolName: "browser_list_tabs"}) }()
	m := read("command")
	c.WriteJSON(obj{"type": "command_result", "requestId": m["requestId"], "payload": obj{"data": "ok"}})
	raw := (<-answer).(json.RawMessage)
	if string(raw) != `{"data":"ok"}` {
		t.Fatal(string(raw))
	}
}
