// Package wezterm controls a running WezTerm instance via its CLI.
package wezterm

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Client executes CLI commands against the current WezTerm instance.
type Client struct {
	Path string // Empty uses wezterm on PATH.
}

func (c *Client) run(ctx context.Context, stdin string, args ...string) ([]byte, error) {
	path := c.Path
	if path == "" {
		path = "wezterm"
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, append([]string{"cli", "--no-auto-start"}, args...)...)
	configureProcess(cmd)
	cmd.WaitDelay = 500 * time.Millisecond
	if stdin != "" {
		// Keep UTF-8 input, including control keys, out of process arguments.
		cmd.Stdin = strings.NewReader(stdin)
	}
	out, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return nil, fmt.Errorf("wezterm %s: %w: %.512s", args[0], err, strings.TrimSpace(string(exit.Stderr)))
		}
		return nil, fmt.Errorf("wezterm %s: %w", args[0], err)
	}
	return out, nil
}

// List returns all panes in all windows.
func (c *Client) List(ctx context.Context) ([]Pane, error) {
	out, err := c.run(ctx, "", "list", "--format", "json")
	if err != nil {
		return nil, err
	}
	return parsePanes(out)
}

// Screen returns a UTF-8 snapshot with ANSI styles and up to history extra lines.
func (c *Client) Screen(ctx context.Context, id int, history int) (string, error) {
	if id < 0 || history < 0 {
		return "", errors.New("invalid pane ID or history")
	}
	args := []string{"get-text", "--pane-id", strconv.Itoa(id), "--escapes"}
	if history > 0 {
		args = append(args, "--start-line=-"+strconv.Itoa(history))
	}
	out, err := c.run(ctx, "", args...)
	if err != nil {
		return "", err
	}
	s := string(out)
	// WezTerm can append a separate LF after the final rendered CRLF.
	// Keep the last row's own newline, including when that row is blank.
	if strings.HasSuffix(s, "\r\n\n") {
		s = s[:len(s)-1]
	}
	return strings.ReplaceAll(s, "\r\n", "\n"), nil
}

// Input sends literal keystrokes or a paste, as requested by the caller.
func (c *Client) Input(ctx context.Context, id int, text string, paste bool) error {
	if id < 0 || !utf8.ValidString(text) {
		return errors.New("invalid pane ID or text")
	}
	args := []string{"send-text", "--pane-id", strconv.Itoa(id)}
	if !paste {
		args = append(args, "--no-paste")
	}
	_, err := c.run(ctx, text, args...)
	return err
}
