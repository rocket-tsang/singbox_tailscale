package main

import (
	"fmt"
	"github.com/spf13/cobra"
	"os"
	"sbts/internal/subscription"
)

func registerSubscriptions(root *cobra.Command) {
	registerShortcuts(root)
	group := &cobra.Command{Use: "subscription", Short: "本地与在线订阅管理"}
	registerOnline(group)
	root.AddCommand(group)
	for _, export := range []bool{false, true} {
		var server, prefix, dir string
		var qr bool
		cmd := &cobra.Command{Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
			file, _ := cmd.Flags().GetString("config")
			if file == "" {
				file = "sing-box.json"
			}
			data, e := os.ReadFile(file)
			if e != nil {
				return e
			}
			nodes, e := subscription.Parse(data, server, prefix)
			if e != nil {
				return e
			}
			if !export {
				return subscription.Print(cmd.OutOrStdout(), nodes, qr)
			}
			if e = subscription.Export(dir, nodes); e != nil {
				return e
			}
			fmt.Printf("已生成 %d 个节点到 %s（包含客户端凭据，请勿公开）\n", len(nodes), dir)
			return nil
		}}
		flags := cmd.Flags()
		flags.StringVar(&server, "server", "", "入口 VPS 域名或 IP（必填）")
		flags.StringVar(&prefix, "name", "", "节点名称前缀")
		cmd.MarkFlagRequired("server")
		if export {
			cmd.Use = "generate"
			cmd.Short = "生成节点、订阅文件、证书及 PNG 二维码"
			flags.StringVarP(&dir, "output", "o", "subscriptions", "新输出目录")
			group.AddCommand(cmd)
		} else {
			cmd.Use = "nodes"
			cmd.Short = "显示分享链接（含客户端凭据）"
			flags.BoolVar(&qr, "qr", false, "同时显示终端二维码")
			root.AddCommand(cmd)
		}
	}
}
