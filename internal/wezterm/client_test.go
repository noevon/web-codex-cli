package wezterm

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"testing"
)

// Run the test binary in place of wezterm. No user panes are touched.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == "cli" {
		args := strings.Fields("cli --no-auto-start " + os.Getenv("FAKE_CLI_ARGS"))
		input, err := io.ReadAll(os.Stdin)
		if err != nil || !slices.Equal(args, os.Args[1:]) || string(input) != os.Getenv("FAKE_CLI_IN") {
			fmt.Fprintf(os.Stderr, "unexpected argv %q or stdin %q: %v", os.Args[1:], input, err)
			os.Exit(1)
		}
		fmt.Print(os.Getenv("FAKE_CLI_OUT"))
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func fake(t *testing.T, args, input, output string) *Client {
	t.Helper()
	t.Setenv("FAKE_CLI_ARGS", args)
	t.Setenv("FAKE_CLI_IN", input)
	t.Setenv("FAKE_CLI_OUT", output)
	path, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return &Client{Path: path}
}

func TestList(t *testing.T) {
	cli := fake(t, "list --format json", "", `[{
		"pane_id":0,"window_id":6,"tab_id":9,"title":"终端","tab_title":"项目",
		"workspace":"default","size":{"rows":24,"cols":80},"cursor_visibility":"Visible",
		"cursor_x":4,"cursor_y":1,"is_active":true,"is_zoomed":true,
		"cwd":"file:///C:/My%20Projects/%E6%B5%8B%E8%AF%95"
	}]`)
	panes, err := cli.List(context.Background())
	want := Pane{
		ID: 0, WindowID: 6, TabID: 9, Title: "终端", TabTitle: "项目",
		Workspace: "default", Rows: 24, Cols: 80, CursorVisible: true,
		CursorX: 4, CursorY: 1, Active: true, Zoomed: true, Cwd: `C:\My Projects\测试`,
	}
	if err != nil || len(panes) != 1 || panes[0] != want {
		t.Fatalf("List = %+v, %v", panes, err)
	}
	t.Setenv("FAKE_CLI_OUT", "[{}]")
	if _, err := cli.List(context.Background()); err == nil {
		t.Fatal("accepted a missing ID as pane 0")
	}
}

func TestScreen(t *testing.T) {
	for _, history := range []int{0, 100} {
		args := "get-text --pane-id 0 --escapes"
		output := "\x1b[31m中文\x1b[0m\r\n \r\n"
		if history > 0 {
			args += " --start-line=-100"
			output += "\n"
		}
		cli := fake(t, args, "", output)
		got, err := cli.Screen(context.Background(), 0, history)
		if err != nil || got != "\x1b[31m中文\x1b[0m\n \n" {
			t.Fatalf("Screen = %q, %v", got, err)
		}
	}
}

func TestInput(t *testing.T) {
	for _, paste := range []bool{true, false} {
		args := "send-text --pane-id 7"
		if !paste {
			args += " --no-paste"
		}
		text := "--help 汉字🟢\n$()\r\x03\x1b[A"
		cli := fake(t, args, text, "")
		if err := cli.Input(context.Background(), 7, text, paste); err != nil {
			t.Fatal(err)
		}
	}
}

func TestAction(t *testing.T) {
	for _, tc := range []struct {
		action, args, output string
		id                   int
	}{
		{"activate", "activate-pane", "", 2},
		{"zoom", "zoom-pane --toggle", "", 2},
		{"tab", "spawn", "3\r\n", 3},
		{"right", "split-pane --right", "4\n", 4},
		{"bottom", "split-pane --bottom", "5\n", 5},
	} {
		if !ValidAction(tc.action) {
			t.Fatalf("rejected supported action %q", tc.action)
		}
		cli := fake(t, tc.args+" --pane-id 2", "", tc.output)
		got, err := cli.Action(context.Background(), 2, tc.action)
		if err != nil || got != tc.id {
			t.Fatalf("Action %s = %d, %v", tc.action, got, err)
		}
	}
}

func TestInvalidCalls(t *testing.T) {
	for _, action := range []string{"", "kill-pane", "right --top-level", "TAB"} {
		if ValidAction(action) {
			t.Errorf("accepted unsupported action %q", action)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cli := fake(t, "list --format json", "", "[]")
	if _, err := cli.List(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("context cancellation = %v", err)
	}
	for _, test := range []struct {
		id     int
		action string
	}{{-1, "tab"}, {0, "kill-pane"}, {0, "tab"}} {
		// An unexpected CLI output must not redirect input to a fallback pane.
		t.Setenv("FAKE_CLI_ARGS", "spawn --pane-id 0")
		if _, err := cli.Action(context.Background(), test.id, test.action); err == nil {
			t.Errorf("accepted invalid action or result for %+v", test)
		}
	}
}
