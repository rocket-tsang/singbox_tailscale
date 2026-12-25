package main

import (
	"errors"
	"fmt"
	"github.com/spf13/cobra"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sbts/internal/config"
	"sbts/internal/subscription"
	"time"
)

func registerOnline(group *cobra.Command) {
	for _, action := range []string{"start", "stop", "restart", "status", "serve", "urls", "token-reset"} {
		var source string
		cmd := &cobra.Command{Use: action, Args: cobra.NoArgs, Short: map[string]string{"start": "启动 systemd 订阅服务", "stop": "停止订阅服务", "restart": "重启订阅服务", "status": "查看服务状态", "serve": "按配置监听 HTTP 订阅请求", "urls": "显示订阅链接（含 Token）", "token-reset": "轮换 Token，立即撤销旧链接"}[action],
			RunE: func(cmd *cobra.Command, args []string) error {
				file, _ := cmd.Flags().GetString("config")
				switch action {
				case "start", "stop", "restart", "status":
					if file != "" {
						return errors.New("systemd 管理命令使用服务单元指定的配置，请勿传 -c")
					}
					op := action
					if action == "status" {
						op = "is-active"
					}
					proc := exec.Command("systemctl", op, "sbts-subscription.service")
					proc.Stdout = os.Stdout
					proc.Stderr = os.Stderr
					return proc.Run()
				}
				if file == "" {
					file = "/etc/sbts/config.yaml"
				}
				s, e := subscription.Settings(file)
				if e != nil {
					return e
				}
				switch action {
				case "token-reset":
					if e = config.SetToken(file); e != nil {
						return e
					}
					fmt.Println("Token 已更新，请用 urls 查看新链接")
					return nil
				case "urls":
					if s.Token == "" {
						return errors.New("请先启动订阅服务或执行 token-reset")
					}
					base := s.BaseURL()
					for _, suffix := range []string{"", "/base64", "/mihomo", "/singbox"} {
						fmt.Println(base + "/sub/" + s.Token + suffix)
					}
					return nil
				}
				if source == "" {
					source = filepath.Join(filepath.Dir(file), "sing-box.json")
				}
				handler, e := subscription.Handler(file, source)
				if e != nil {
					return e
				}
				if s.PublicIPv4() {
					fmt.Fprintln(cmd.ErrOrStderr(), "警告：公网 HTTP 会明文传输订阅 Token 和节点凭据，建议使用 HTTPS 域名。")
				}
				ln, e := net.Listen(s.Network(), s.Address())
				if e != nil {
					return e
				}
				fmt.Println("订阅服务监听", s.Address())
				srv := http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384}
				return srv.Serve(ln)
			}}
		if action == "serve" {
			cmd.Flags().StringVar(&source, "source", "", "服务端 JSON，默认与用户配置同目录")
		}
		group.AddCommand(cmd)
	}
}
