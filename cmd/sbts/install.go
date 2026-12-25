package main

import (
	"sbts/internal/config"
	"sbts/internal/deploy"

	"github.com/spf13/cobra"
)

func registerInstall(root *cobra.Command, file *string) {
	var dry bool
	cmd := &cobra.Command{Use: "install", Short: "Linux 部署检查并安装 sing-box 内核（暂不启动服务）", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		path := *file
		if path == "" {
			path = "config.yaml"
		}
		c, err := config.Load(path)
		if err != nil {
			return err
		}
		return deploy.Run(cmd.Context(), cmd.OutOrStdout(), c, dry)
	}}
	cmd.Flags().BoolVar(&dry, "dry-run", false, "仅预演和探测端口，不下载或写入文件")
	root.AddCommand(cmd)
}
