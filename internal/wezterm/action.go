package wezterm

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
)

// Only these fixed CLI arguments may be selected by remote clients.
var actions = map[string]struct {
	args        []string
	createsPane bool
}{
	"activate": {args: []string{"activate-pane"}},
	"zoom":     {args: []string{"zoom-pane", "--toggle"}},
	"tab":      {args: []string{"spawn"}, createsPane: true},
	"right":    {args: []string{"split-pane", "--right"}, createsPane: true},
	"bottom":   {args: []string{"split-pane", "--bottom"}, createsPane: true},
}

// ValidAction reports whether the CLI supports the requested remote action.
func ValidAction(action string) bool {
	_, ok := actions[action]
	return ok
}

// Action returns the new pane's ID for tab and split, or the existing ID.
func (c *Client) Action(ctx context.Context, id int, action string) (int, error) {
	if id < 0 {
		return 0, errors.New("invalid pane ID")
	}
	spec, ok := actions[action]
	if !ok {
		return 0, errors.New("unknown pane action")
	}
	args := slices.Concat(spec.args, []string{"--pane-id", strconv.Itoa(id)})
	out, err := c.run(ctx, "", args...)
	if err != nil {
		return 0, err
	}
	if !spec.createsPane {
		return id, nil
	}
	created, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil || created < 0 {
		return 0, errors.New("invalid new pane ID from wezterm")
	}
	return created, nil
}
