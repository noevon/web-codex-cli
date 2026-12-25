package server

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"net/http"

	"wezremote/internal/wezterm"
)

const (
	maxHistory    = 1000
	maxInputBytes = 16 << 10
)

func (s *Server) serveTerminal(w http.ResponseWriter, r *http.Request, q request) {
	path := r.URL.Path
	if (q.ID == nil && path != "/api/state") || (q.ID != nil && *q.ID < 0) || q.History < 0 || q.History > maxHistory {
		fail(w, http.StatusBadRequest, "窗格或历史行数无效")
		return
	}
	// The launcher can anchor a new tab when it is the only existing pane.
	if q.ID != nil && *q.ID == s.launcher && !(path == "/api/action" && q.Action == "tab") {
		fail(w, http.StatusForbidden, "运行服务的窗格不接受远程操作")
		return
	}
	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	default:
		fail(w, http.StatusTooManyRequests, "主机繁忙，请稍后再试")
		return
	}
	switch path {
	case "/api/state":
		s.state(w, r.Context(), q)
	case "/api/input":
		s.input(w, r.Context(), q)
	case "/api/action":
		s.action(w, r.Context(), q)
	default:
		fail(w, http.StatusNotFound, "未知请求")
	}
}

type stateResponse struct {
	Host      string         `json:"host"`
	Preferred int            `json:"preferred"`
	Launcher  *int           `json:"launcher,omitempty"`
	Panes     []wezterm.Pane `json:"panes"`
	Version   string         `json:"version,omitempty"`
	// nil means unchanged. A pointer to "" tells the client to clear the screen.
	Text *string `json:"text,omitempty"`
}

func (s *Server) state(w http.ResponseWriter, ctx context.Context, q request) {
	panes, err := s.cli.List(ctx)
	if err != nil {
		fail(w, http.StatusServiceUnavailable, "连接不到 WezTerm，请在主机上打开 WezTerm")
		return
	}
	result := stateResponse{
		Host:      s.host,
		Preferred: s.preferred,
		Panes:     make([]wezterm.Pane, 0, len(panes)),
	}
	for _, p := range panes {
		if p.ID == s.launcher {
			result.Launcher = &s.launcher
			continue
		}
		result.Panes = append(result.Panes, p)
		if q.ID == nil || p.ID != *q.ID {
			continue
		}
		body, err := s.cli.Screen(ctx, p.ID, q.History)
		if err != nil {
			fail(w, http.StatusBadGateway, "无法读取窗格，正在重新连接")
			return
		}
		sum := sha256.Sum256([]byte(body))
		result.Version = base64.RawURLEncoding.EncodeToString(sum[:16])
		if result.Version != q.Version {
			result.Text = &body
		}
	}
	reply(w, http.StatusOK, result)
}

func (s *Server) input(w http.ResponseWriter, ctx context.Context, q request) {
	if len(q.Text) == 0 || len(q.Text) > maxInputBytes || (q.Mode != "raw" && q.Mode != "paste" && q.Mode != "run") {
		fail(w, http.StatusBadRequest, "输入模式无效或内容超过 16 KiB")
		return
	}
	// Keep a paste and its Enter adjacent across clients and pane actions.
	s.writeMu.Lock()
	err := s.cli.Input(ctx, *q.ID, q.Text, q.Mode != "raw")
	if err == nil && q.Mode == "run" {
		err = s.cli.Input(ctx, *q.ID, "\r", false)
	}
	s.writeMu.Unlock()
	if err != nil {
		fail(w, http.StatusBadGateway, "发送未确认，请先检查终端内容")
		return
	}
	reply(w, http.StatusOK, struct{}{})
}

func (s *Server) action(w http.ResponseWriter, ctx context.Context, q request) {
	if !wezterm.ValidAction(q.Action) {
		fail(w, http.StatusBadRequest, "不支持此操作")
		return
	}
	s.writeMu.Lock()
	id, err := s.cli.Action(ctx, *q.ID, q.Action)
	s.writeMu.Unlock()
	if err != nil {
		fail(w, http.StatusBadGateway, "窗格操作失败，请检查 WezTerm 状态和可用空间")
		return
	}
	reply(w, http.StatusOK, map[string]int{"id": id})
}
