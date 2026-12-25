// Package server serves the embedded UI and authenticated terminal API.
package server

import (
	"context"
	"encoding/json"
	"io"
	"mime"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"

	"wezremote/internal/wezterm"
	"wezremote/web"
)

const (
	maxRequestBytes       = 64 << 10
	maxConcurrentRequests = 6
)

// Terminal is the subset of WezTerm operations exposed to the web application.
type Terminal interface {
	List(context.Context) ([]wezterm.Pane, error)
	Screen(context.Context, int, int) (string, error)
	Input(context.Context, int, string, bool) error
	Action(context.Context, int, string) (int, error)
}

// Server manages access to one WezTerm instance and serves its web interface.
type Server struct {
	cli       Terminal
	web       http.Handler
	auth      *auth
	host      string
	preferred int
	launcher  int
	slots     chan struct{}
	writeMu   sync.Mutex
}

// New hides the foreground service pane when running interactively inside WezTerm.
func New(cli Terminal, token string, preferred int, interactive bool) *Server {
	name, _ := os.Hostname()
	s := &Server{
		cli:       cli,
		web:       web.Handler(),
		auth:      newAuth(token),
		host:      name,
		preferred: preferred,
		launcher:  -1,
		slots:     make(chan struct{}, maxConcurrentRequests),
	}
	if interactive {
		s.launcher = preferred
	}
	return s
}

func sameOrigin(r *http.Request) bool {
	scheme := "https"
	if r.TLS == nil {
		scheme = "http"
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			host = r.Host
		}
		if host != "localhost" && !net.ParseIP(host).IsLoopback() {
			return false
		}
	}
	if !strings.HasPrefix(r.URL.Path, "/api/") {
		return true
	}
	origin := r.Header.Get("Origin")
	return (origin == "" || origin == scheme+"://"+r.Host) && r.Header.Get("Sec-Fetch-Site") != "cross-site"
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Security-Policy", "default-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'; style-src 'self' 'unsafe-inline'")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Frame-Options", "DENY")
	if !sameOrigin(r) {
		fail(w, http.StatusForbidden, "仅支持同源访问")
		return
	}
	if !strings.HasPrefix(r.URL.Path, "/api/") {
		s.web.ServeHTTP(w, r)
		return
	}
	s.serveAPI(w, r)
}

type request struct {
	ID      *int   `json:"id"`
	History int    `json:"history"`
	Version string `json:"version"`
	Token   string `json:"token"`
	Text    string `json:"text"`
	Mode    string `json:"mode"`
	Action  string `json:"action"`
}

func (s *Server) serveAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		fail(w, http.StatusMethodNotAllowed, "需要 POST 请求")
		return
	}
	if typ, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); typ != "application/json" {
		fail(w, http.StatusUnsupportedMediaType, "需要 JSON 请求")
		return
	}
	var q request
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRequestBytes))
	dec.DisallowUnknownFields()
	if dec.Decode(&q) != nil || dec.Decode(&struct{}{}) != io.EOF {
		fail(w, http.StatusBadRequest, "请求无效或超过 64 KiB")
		return
	}
	if r.URL.Path == "/api/login" {
		s.auth.login(w, r, q.Token)
		return
	}
	logout := r.URL.Path == "/api/logout"
	if !s.auth.authorize(r.Header.Get("Authorization"), logout) {
		fail(w, http.StatusUnauthorized, "连接已过期，请重新输入密钥")
		return
	}
	if logout {
		reply(w, http.StatusOK, struct{}{})
		return
	}

	s.serveTerminal(w, r, q)
}

func reply(w http.ResponseWriter, code int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(value)
}

func fail(w http.ResponseWriter, code int, message string) {
	reply(w, code, map[string]string{"error": message})
}
