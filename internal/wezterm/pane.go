package wezterm

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// Pane is the browser-facing view of a WezTerm pane.
type Pane struct {
	ID            int    `json:"id"`
	TabID         int    `json:"tabId"`
	WindowID      int    `json:"windowId"`
	Rows          int    `json:"rows"`
	Cols          int    `json:"cols"`
	CursorX       int    `json:"cursorX"`
	CursorY       int    `json:"cursorY"`
	CursorVisible bool   `json:"cursorVisible"`
	Title         string `json:"title"`
	Cwd           string `json:"cwd"`
	Workspace     string `json:"workspace"`
	TabTitle      string `json:"tabTitle"`
	Active        bool   `json:"active"` // Active within this tab.
	Zoomed        bool   `json:"zoomed"`
}

// paneRow matches the JSON emitted by "wezterm cli list --format json".
type paneRow struct {
	ID               *int   `json:"pane_id"`
	TabID            int    `json:"tab_id"`
	WindowID         int    `json:"window_id"`
	CursorX          int    `json:"cursor_x"`
	CursorY          int    `json:"cursor_y"`
	CursorVisibility string `json:"cursor_visibility"`
	Title            string `json:"title"`
	Cwd              string `json:"cwd"`
	Workspace        string `json:"workspace"`
	TabTitle         string `json:"tab_title"`
	Active           bool   `json:"is_active"`
	Zoomed           bool   `json:"is_zoomed"`
	Size             struct {
		Rows int `json:"rows"`
		Cols int `json:"cols"`
	} `json:"size"`
}

func parsePanes(out []byte) ([]Pane, error) {
	var rows []paneRow
	if err := json.Unmarshal(out, &rows); err != nil {
		return nil, fmt.Errorf("decode wezterm list: %w", err)
	}
	panes := make([]Pane, 0, len(rows))
	for _, row := range rows {
		// Pane 0 is valid. Never silently substitute it for a missing ID.
		if row.ID == nil || *row.ID < 0 {
			return nil, errors.New("invalid pane ID in wezterm list")
		}
		panes = append(panes, Pane{
			ID:            *row.ID,
			TabID:         row.TabID,
			WindowID:      row.WindowID,
			Rows:          row.Size.Rows,
			Cols:          row.Size.Cols,
			CursorX:       row.CursorX,
			CursorY:       row.CursorY,
			CursorVisible: row.CursorVisibility == "Visible",
			Title:         row.Title,
			Cwd:           filePath(row.Cwd),
			Workspace:     row.Workspace,
			TabTitle:      row.TabTitle,
			Active:        row.Active,
			Zoomed:        row.Zoomed,
		})
	}
	return panes, nil
}

func filePath(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "file" {
		return raw
	}
	p := u.Path
	if len(p) >= 3 && p[0] == '/' && p[2] == ':' {
		return strings.ReplaceAll(p[1:], "/", `\`)
	}
	if u.Host != "" && u.Host != "localhost" {
		return "//" + u.Host + p
	}
	return p
}
