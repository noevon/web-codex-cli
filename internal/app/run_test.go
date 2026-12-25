package app

import "testing"

func TestListenAddress(t *testing.T) {
	for _, tc := range []struct {
		cfg  Config
		want string
	}{
		{Config{Port: 7681}, "127.0.0.1:7681"},
		{Config{Port: 9443, LAN: true}, "0.0.0.0:9443"},
		{Config{Port: 8443, CertFile: "cert.pem", KeyFile: "key.pem"}, "127.0.0.1:8443"},
		{Config{Port: 0}, ""},
		{Config{Port: 65536}, ""},
		{Config{Port: 7681, KeyFile: "key.pem"}, ""},
		{Config{Port: 7681, CertFile: "cert.pem"}, ""},
	} {
		got, err := tc.cfg.address()
		if got != tc.want || (err != nil) != (tc.want == "") {
			t.Errorf("address(%+v) = %q, %v; want %q", tc.cfg, got, err, tc.want)
		}
	}
}

func TestTLSMode(t *testing.T) {
	cfg, err := (Config{}).tlsConfig(nil)
	if cfg != nil || err != nil {
		t.Fatalf("expected loopback HTTP, got %v, %v", cfg, err)
	}
	bad := Config{LAN: true, CertFile: "missing.pem", KeyFile: "missing.key"}
	if _, err := bad.tlsConfig(nil); err == nil {
		t.Fatal("invalid explicit certificates must fail instead of falling back")
	}
}
