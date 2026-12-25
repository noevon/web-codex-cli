// Package app wires together the WezTerm client, HTTP handler and listener.
package app

import (
	"crypto/sha256"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	"wezremote/internal/server"
	"wezremote/internal/wezterm"
)

// Config contains the command-line settings for a single instance.
type Config struct {
	Port     int
	LAN      bool
	CertFile string
	KeyFile  string
	WezTerm  string
}

func (c Config) address() (string, error) {
	if (c.CertFile == "") != (c.KeyFile == "") || c.Port < 1 || c.Port > 65535 {
		return "", errors.New("端口范围 1–65535，-cert 和 -key 需要同时提供。")
	}
	ip := "127.0.0.1"
	if c.LAN {
		ip = "0.0.0.0"
	}
	return net.JoinHostPort(ip, strconv.Itoa(c.Port)), nil
}

func handler(binary, token string) (http.Handler, error) {
	path, err := exec.LookPath(binary)
	if err != nil {
		return nil, errors.New("未找到 WezTerm CLI，请检查 PATH 或用 -wezterm 指定路径。")
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	preferred, err := strconv.Atoi(os.Getenv("WEZTERM_PANE"))
	if err != nil {
		preferred = -1
	}
	// An interactive launch may print the access key in the preferred pane.
	info, err := os.Stdout.Stat()
	interactive := err == nil && info.Mode()&os.ModeCharDevice != 0
	return server.New(&wezterm.Client{Path: path}, token, preferred, interactive), nil
}

// Run serves the web client until the listener closes or startup fails.
func Run(cfg Config) error {
	addr, err := cfg.address()
	if err != nil {
		return err
	}
	token := os.Getenv("WEZREMOTE_TOKEN")
	// Don't pass the access key to CLI subprocesses.
	if err := os.Unsetenv("WEZREMOTE_TOKEN"); err != nil {
		return err
	}
	var generatedToken string
	if token == "" {
		generatedToken = server.NewAccessKey()
		token = generatedToken
	} else if len(token) < 20 || len(token) > 256 {
		return errors.New("WEZREMOTE_TOKEN 需要 20–256 字节，请使用随机生成的密钥。")
	}
	h, err := handler(cfg.WezTerm, token)
	if err != nil {
		return err
	}
	ips := []net.IP{net.IPv4(127, 0, 0, 1)}
	if cfg.LAN {
		ips = append(ips, privateIPs()...)
	}
	secure, err := cfg.tlsConfig(ips)
	if err != nil {
		return err
	}
	ln, err := net.Listen("tcp4", addr)
	if err != nil {
		return err
	}
	defer ln.Close()

	srv := &http.Server{
		Handler:           h,
		TLSConfig:         secure,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
	cfg.printStartup(ips, secure, generatedToken)
	if secure != nil {
		return srv.ServeTLS(ln, "", "")
	}
	return srv.Serve(ln)
}

func (c Config) printStartup(ips []net.IP, secure *tls.Config, generatedToken string) {
	scheme := "http"
	if secure != nil {
		scheme = "https"
		if c.CertFile == "" {
			der := secure.Certificates[0].Certificate[0]
			fmt.Printf("临时自签证书，请先核对浏览器中的 SHA-256 指纹再输入密钥\n%X\n\n", sha256.Sum256(der))
		}
	}
	fmt.Println("WezTerm Remote")
	for _, ip := range ips {
		fmt.Printf("  %s://%s:%d/\n", scheme, ip, c.Port)
	}
	if generatedToken != "" {
		fmt.Printf("\n访问密钥  %s\n", generatedToken)
	} else {
		fmt.Println("\n访问密钥已从 WEZREMOTE_TOKEN 读取。")
	}
	fmt.Println("持有密钥的人可以操作全部终端。按 Ctrl+C 停止服务。")
	if c.LAN {
		fmt.Println("正在监听所有 IPv4 网卡。仅在可信网络使用，切勿将端口直接映射到公网。")
	}
}
