package main

import (
	"flag"
	"log"

	"wezremote/internal/app"
)

func main() {
	var cfg app.Config
	flag.IntVar(&cfg.Port, "port", 7681, "监听端口")
	flag.BoolVar(&cfg.LAN, "lan", false, "通过 HTTPS 监听所有 IPv4 网卡（默认仅本机）")
	flag.StringVar(&cfg.CertFile, "cert", "", "HTTPS 证书链 PEM 文件")
	flag.StringVar(&cfg.KeyFile, "key", "", "HTTPS 私钥 PEM 文件")
	flag.StringVar(&cfg.WezTerm, "wezterm", "wezterm", "wezterm CLI 路径")
	flag.Parse()

	log.SetFlags(0)
	if err := app.Run(cfg); err != nil {
		log.Fatal(err)
	}
}
