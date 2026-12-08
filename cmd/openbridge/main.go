package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"github.com/gofrs/flock"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"
)

//go:embed tools.json
var definitions []byte
var catalog = map[string]*mcp.Tool{}

func init() {
	var tools []*mcp.Tool
	if err := json.Unmarshal(definitions, &tools); err != nil {
		panic(err)
	}
	for _, t := range tools {
		catalog[t.Name] = t
	}
}
func request(ctx context.Context, url string, payload any) ([]byte, error) {
	var body io.Reader
	method := "GET"
	if payload != nil {
		data, e := json.Marshal(payload)
		if e != nil {
			return nil, e
		}
		body = bytes.NewReader(data)
		method = "POST"
	}
	req, e := http.NewRequestWithContext(ctx, method, url, body)
	if e != nil {
		return nil, e
	}
	req.Header.Set("Content-Type", "application/json")
	client := http.Client{Timeout: 40 * time.Second}
	res, e := client.Do(req)
	if e != nil {
		return nil, e
	}
	defer res.Body.Close()
	data, e := io.ReadAll(res.Body)
	if e == nil && res.StatusCode >= 400 {
		e = fmt.Errorf("HTTP %s: %s", res.Status, data)
	}
	return data, e
}
func serveMCP(ctx context.Context, url string) error {
	server := mcp.NewServer(&mcp.Implementation{Name: "openbridge", Version: "1.0"}, nil)
	for name, tool := range catalog {
		server.AddTool(tool, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			raw, err := request(ctx, url+"/command", obj{"toolName": name, "args": req.Params.Arguments})
			if err != nil {
				return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}}}, nil
			}
			var result struct{ Data json.RawMessage }
			if err = json.Unmarshal(raw, &result); err != nil {
				return nil, err
			}
			if name == "browser_screenshot" {
				var screenshot struct{ Base64 string }
				if json.Unmarshal(result.Data, &screenshot) == nil && screenshot.Base64 != "" {
					data, e := base64.StdEncoding.DecodeString(screenshot.Base64)
					if e != nil {
						return nil, e
					}
					return &mcp.CallToolResult{Content: []mcp.Content{&mcp.ImageContent{MIMEType: "image/png", Data: data}}}, nil
				}
			}
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(result.Data)}}}, nil
		})
	}
	return server.Run(ctx, &mcp.StdioTransport{})
}
func serve(ctx context.Context, dir string, ws, api int) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	lock := flock.New(filepath.Join(dir, "daemon.lock"))
	locked, err := lock.TryLock()
	if err != nil {
		return err
	}
	if !locked {
		return errors.New("OpenBridge is already running for this user")
	}
	defer lock.Unlock()
	listeners := []net.Listener{}
	for _, port := range []int{ws, api} {
		var listener net.Listener
		for offset := 0; offset <= 10 && port+offset <= 65535; offset++ {
			listener, err = net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", port+offset))
			if err == nil {
				break
			}
		}
		if err != nil {
			return err
		}
		defer listener.Close()
		listeners = append(listeners, listener)
	}
	ws = listeners[0].Addr().(*net.TCPAddr).Port
	api = listeners[1].Addr().(*net.TCPAddr).Port
	b := &bridge{dir: dir, leases: map[float64]lease{}}
	mux := http.NewServeMux()
	mux.HandleFunc("/bridge", b.socket)
	errs := make(chan error, 2)
	for i, h := range []http.Handler{mux, b.api(api)} {
		s := &http.Server{Handler: h, ReadHeaderTimeout: 5 * time.Second}
		defer s.Close()
		go func() { errs <- s.Serve(listeners[i]) }()
	}
	file := filepath.Join(dir, "runtime.json")
	raw, _ := json.Marshal(obj{"pid": os.Getpid(), "apiPort": api, "wsPort": ws, "host": "127.0.0.1", "startedAt": time.Now().UTC(), "rootDir": dir})
	if e := os.WriteFile(file+".tmp", raw, 0600); e != nil {
		return e
	}
	if e := os.Rename(file+".tmp", file); e != nil {
		return e
	}
	defer os.Remove(file)
	select {
	case <-ctx.Done():
		return nil
	case e := <-errs:
		return e
	}
}
func envPort(name string, fallback int) int {
	v := os.Getenv(name)
	if v == "" {
		return fallback
	}
	i, e := strconv.Atoi(v)
	if e != nil {
		return -1
	}
	return i
}
func run() error {
	home, e := os.UserHomeDir()
	if e != nil {
		return e
	}
	dir := os.Getenv("OPENBRIDGE_DATA_DIR")
	if dir == "" {
		dir = filepath.Join(home, ".openbridge", "data")
	}
	args := os.Args[1:]
	cmd := "serve"
	if len(args) > 0 {
		cmd = args[0]
		args = args[1:]
	}
	if cmd == "service" || cmd == "start" || cmd == "stop" || cmd == "restart" || cmd == "logs" {
		return manage(cmd, args)
	}
	flags := flag.NewFlagSet(cmd, flag.ContinueOnError)
	ws := flags.Int("port", envPort("OPENBRIDGE_WS_PORT", 10087), "extension port")
	api := flags.Int("api-port", envPort("OPENBRIDGE_API_PORT", 10088), "HTTP port")
	if cmd != "serve" && os.Getenv("OPENBRIDGE_API_PORT") == "" {
		var state struct{ ApiPort int }
		raw, _ := os.ReadFile(filepath.Join(dir, "runtime.json"))
		if json.Unmarshal(raw, &state) == nil && state.ApiPort > 0 {
			*api = state.ApiPort
		}
	}
	if e = flags.Parse(args); e != nil {
		return e
	}
	if *ws <= 0 || *ws > 65535 || *api <= 0 || *api > 65535 {
		return errors.New("invalid port")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	url := fmt.Sprintf("http://127.0.0.1:%d", *api)
	switch cmd {
	case "serve":
		return serve(ctx, dir, *ws, *api)
	case "reset-pairing":
		err := os.Remove(filepath.Join(dir, "pairing.json"))
		if os.IsNotExist(err) {
			return nil
		}
		return err
	case "mcp":
		return serveMCP(ctx, url)
	case "api-port":
		fmt.Println(*api)
		return nil
	case "status", "doctor":
		raw, e := request(ctx, url+"/health", nil)
		if e != nil {
			return fmt.Errorf("daemon unavailable: %w", e)
		}
		fmt.Print(string(raw))
		if cmd == "doctor" {
			var state struct {
				ConnectedSessions []string
				Paused            bool
			}
			if e = json.Unmarshal(raw, &state); e != nil {
				return e
			}
			if len(state.ConnectedSessions) == 0 {
				return errors.New("open Chrome and check the OpenBridge extension pairing")
			}
			if state.Paused {
				return errors.New("AI control paused in extension")
			}
		}
		return nil
	}
	return fmt.Errorf("unknown command %q", cmd)
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
