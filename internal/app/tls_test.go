package app

import (
	"crypto/tls"
	"crypto/x509"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"wezremote/internal/server"
)

func TestHTTPS(t *testing.T) {
	cfg, err := (Config{LAN: true}).tlsConfig([]net.IP{net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewUnstartedServer(server.New(nil, "test", 0, false))
	ts.TLS = cfg
	ts.StartTLS()
	defer ts.Close()
	trust := x509.NewCertPool()
	trust.AddCert(ts.Certificate())
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: trust}}}
	for _, path := range []string{"/", "/js/app.mjs", "/assets/night.svg", "/api/login"} {
		req, _ := http.NewRequest("GET", ts.URL+path, nil)
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		if path == "/api/login" {
			req, _ = http.NewRequest("POST", ts.URL+path, strings.NewReader(`{"token":"test"}`))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Origin", ts.URL)
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil || resp.StatusCode != 200 || len(data) == 0 {
			t.Fatalf("fetch %s: %v, status %d", path, err, resp.StatusCode)
		}
		if path == "/js/app.mjs" && !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/javascript") {
			t.Fatal("JS module MIME type is invalid")
		}
	}
}
