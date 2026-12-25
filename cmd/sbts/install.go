package main

import (
	"fmt"
	"sbts/internal/config"
	"sbts/internal/deploy"
	"sbts/internal/subscription"

	"github.com/spf13/cobra"
)

func registerInstall(root *cobra.Command, file *string) {
	var dry bool
	var server string
	cmd := &cobra.Command{Use: "install", Short: "Linux 部署配置并启用、启动 sing-box 服务", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		path := *file
		if path == "" {
			path = "config.yaml"
		}
		c, raw, err := config.LoadSource(path)
		if err != nil {
			return err
		}
		if server != "" {
			if err := subscription.ValidateServer(server); err != nil {
				return err
			}
		}
		if err := deploy.Run(cmd.Context(), cmd.OutOrStdout(), c, raw, dry); err != nil || dry {
			return err
		}
		if err := afterInstall(cmd, server); err != nil {
			fmt.Fprintln(cmd.ErrOrStderr(), "部署已完成，节点入口保存或展示未完成，请运行 sudo sbts node 查看。", err)
		}
		return nil
	}}
	cmd.Flags().StringVar(&server, "server", "", "安装成功后保存节点入口 IP 或域名")
	cmd.Flags().BoolVar(&dry, "dry-run", false, "仅预演和探测端口，不下载或写入文件")
	root.AddCommand(cmd)
}
