package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"wezremote/internal/wezterm"
)

const testOrigin = "http://127.0.0.1:7681"

type operation struct {
	name    string
	id      int
	text    string
	paste   bool
	history int
}

type fakeTerminal struct {
	calls []operation
	fault string
	body  string
}

func (f *fakeTerminal) record(op operation) error {
	f.calls = append(f.calls, op)
	if f.fault == op.name {
		return errors.New("private CLI diagnostic")
	}
	return nil
}

func (f *fakeTerminal) List(context.Context) ([]wezterm.Pane, error) {
	return []wezterm.Pane{{ID: 9}, {ID: 0}}, f.record(operation{name: "list"})
}

func (f *fakeTerminal) Screen(_ context.Context, id, history int) (string, error) {
	return f.body, f.record(operation{name: "screen", id: id, history: history})
}

func (f *fakeTerminal) Input(_ context.Context, id int, text string, paste bool) error {
	return f.record(operation{name: "input", id: id, text: text, paste: paste})
}

func (f *fakeTerminal) Action(_ context.Context, id int, action string) (int, error) {
	return 42, f.record(operation{name: "action", id: id, text: action})
}

type testClient struct {
	app     *Server
	cli     *fakeTerminal
	session string
}

func (c *testClient) post(t *testing.T, endpoint, body string, want int) map[string]any {
	t.Helper()
	r := httptest.NewRequest("POST", testOrigin+"/api/"+endpoint, strings.NewReader(body))
	r.Header.Set("Origin", testOrigin)
	r.Header.Set("Content-Type", "application/json; charset=utf-8")
	if c.session != "" {
		r.Header.Set("Authorization", "Bearer "+c.session)
	}
	w := httptest.NewRecorder()
	c.app.ServeHTTP(w, r)
	if w.Code != want || strings.Contains(w.Body.String(), "private CLI diagnostic") {
		t.Fatalf("%s: expected %d and safe response, got %d %s", endpoint, want, w.Code, w.Body)
	}
	var result map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func newTestClient(t *testing.T) *testClient {
	t.Helper()
	return loginClient(t, 9, false)
}

func loginClient(t *testing.T, preferred int, interactive bool) *testClient {
	t.Helper()
	cli := &fakeTerminal{body: "屏幕内容\n"}
	c := &testClient{app: New(cli, "test-key", preferred, interactive), cli: cli}
	res := c.post(t, "login", `{"token":"test-key"}`, 200)
	c.session, _ = res["session"].(string)
	if c.session == "" || c.session == "test-key" {
		t.Fatal("expected a separate session token")
	}
	return c
}

func TestSession(t *testing.T) {
	c := newTestClient(t)
	valid := c.session
	for _, token := range []string{"", "test-key", "unknown"} {
		c.session = token
		c.post(t, "state", "{}", 401)
	}
	c.session = valid
	c.post(t, "logout", "{}", 200)
	c.post(t, "state", "{}", 401)
	for i := 0; i < 10; i++ {
		c.post(t, "login", `{"token":"wrong"}`, 401)
	}
	c.post(t, "login", `{"token":"test-key"}`, 429)
	if len(c.cli.calls) != 0 {
		t.Fatal("unauthorized calls reached the CLI")
	}
	c = newTestClient(t)
	c.app.auth.sessions[c.session] = time.Now().Add(-time.Minute)
	c.post(t, "state", "{}", 401)
}

func TestRequestBoundary(t *testing.T) {
	app := New(&fakeTerminal{}, "test-key", 0, false)
	const lan = "https://192.168.1.10:7681"
	for _, tc := range []struct {
		base, origin, site, method, media string
		want                              int
	}{
		{testOrigin, "https://other.example", "", "POST", "application/json", 403},
		{testOrigin, "", "cross-site", "POST", "application/json", 403},
		{"http://other.example", "http://other.example", "", "POST", "application/json", 403},
		{lan, "http://192.168.1.10:7681", "", "POST", "application/json", 403},
		{lan, lan, "same-origin", "POST", "application/json", 200},
		{testOrigin, "", "", "GET", "application/json", 405},
		{testOrigin, "", "", "POST", "text/plain", 415},
	} {
		r := httptest.NewRequest(tc.method, tc.base+"/api/login", strings.NewReader(`{"token":"test-key"}`))
		r.Header.Set("Origin", tc.origin)
		r.Header.Set("Sec-Fetch-Site", tc.site)
		r.Header.Set("Content-Type", tc.media)
		w := httptest.NewRecorder()
		app.ServeHTTP(w, r)
		if w.Code != tc.want || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%+v: got %d %v", tc, w.Code, w.Header())
		}
	}
}

func TestInvalidRequests(t *testing.T) {
	c := newTestClient(t)
	for _, tc := range []struct{ path, body string }{
		{"input", `{"text":"x","mode":"run"}`},
		{"input", `{"id":0,"text":"","mode":"run"}`},
		{"input", `{"id":0,"text":"x","mode":"invalid"}`},
		{"input", `{"id":0,"text":"` + strings.Repeat("x", 16385) + `","mode":"run"}`},
		{"action", `{"id":null,"action":"tab"}`},
		{"action", `{"id":0,"action":"kill-pane"}`},
		{"state", `{"id":-1}`}, {"state", `{"id":0,"history":1001}`},
		{"state", `{"unexpected":0}`}, {"state", `{}{}`},
		{"state", `{"version":"` + strings.Repeat("x", 65536) + `"}`},
	} {
		c.post(t, tc.path, tc.body, 400)
	}
	if len(c.cli.calls) != 0 {
		t.Fatalf("invalid calls reached the CLI: %+v", c.cli.calls)
	}
}

func TestInputAndActions(t *testing.T) {
	c := newTestClient(t)
	c.post(t, "input", `{"id":0,"mode":"raw","text":"\u0003"}`, 200)
	c.post(t, "input", `{"id":9,"mode":"paste","text":"文本"}`, 200)
	c.post(t, "input", `{"id":0,"mode":"run","text":"ls"}`, 200)
	want := []operation{
		{name: "input", id: 0, text: "\x03"},
		{name: "input", id: 9, text: "文本", paste: true},
		{name: "input", id: 0, text: "ls", paste: true},
		{name: "input", id: 0, text: "\r"},
	}
	for _, name := range []string{"activate", "tab", "right", "bottom", "zoom"} {
		res := c.post(t, "action", fmt.Sprintf(`{"id":9,"action":%q}`, name), 200)
		if res["id"] != float64(42) {
			t.Fatalf("lost pane ID: %v", res)
		}
		want = append(want, operation{name: "action", id: 9, text: name})
	}
	if !slices.Equal(c.cli.calls, want) {
		t.Fatalf("CLI received %+v, want %+v", c.cli.calls, want)
	}
}

func TestState(t *testing.T) {
	c := newTestClient(t)
	for _, body := range []string{`{}`, `{"id":77}`} {
		res := c.post(t, "state", body, 200)
		if res["text"] != nil || res["version"] != nil || res["preferred"] != float64(9) {
			t.Fatalf("invalid metadata-only response: %v", res)
		}
	}
	first := c.post(t, "state", `{"id":0,"history":25}`, 200)
	version, _ := first["version"].(string)
	if first["text"] != c.cli.body || version == "" || !slices.Equal(c.cli.calls, []operation{
		{name: "list"}, {name: "list"}, {name: "list"}, {name: "screen", id: 0, history: 25},
	}) {
		t.Fatalf("unexpected response %v, CLI calls %+v", first, c.cli.calls)
	}
	query := fmt.Sprintf(`{"id":0,"history":25,"version":%q}`, version)
	if res := c.post(t, "state", query, 200); res["text"] != nil || res["version"] != version {
		t.Fatalf("unchanged screen: %v", res)
	}
	c.cli.body = ""
	if res := c.post(t, "state", query, 200); res["text"] != "" || res["version"] == version {
		t.Fatalf("screen cleared: %v", res)
	}
}

func TestCLIFailures(t *testing.T) {
	c := newTestClient(t)
	c.cli.fault = "input"
	c.post(t, "input", `{"id":0,"mode":"run","text":"ls"}`, 502)
	if len(c.cli.calls) != 1 || !c.cli.calls[0].paste {
		t.Fatal("a failed paste must not send Enter")
	}
	c.cli.fault = "action"
	c.post(t, "action", `{"id":0,"action":"tab"}`, 502)
	c.cli.fault = "list"
	c.post(t, "state", `{"id":0}`, 503)
	c.cli.fault = "screen"
	c.post(t, "state", `{"id":0}`, 502)
}

func TestLauncherPane(t *testing.T) {
	c := loginClient(t, 0, true)
	state := c.post(t, "state", "{}", 200)
	if state["launcher"] != float64(0) || len(state["panes"].([]any)) != 1 {
		t.Fatal("launcher should be withheld from the list")
	}
	c.post(t, "state", `{"id":0}`, 403)
	c.post(t, "input", `{"id":0,"mode":"run","text":"x"}`, 403)
	c.post(t, "action", `{"id":0,"action":"zoom"}`, 403)
	c.post(t, "action", `{"id":0,"action":"tab"}`, 200)
	if len(c.cli.calls) != 2 || c.cli.calls[1].text != "tab" {
		t.Fatal("launcher should only be used to open new tabs")
	}
}
