package main

import (
	"sbts/internal/config"
	"sbts/internal/deploy"

	"github.com/spf13/cobra"
)

func registerInstall(root *cobra.Command, file *string) {
	var dry bool
	cmd := &cobra.Command{Use: "install", Short: "Linux 部署配置并启用、启动 sing-box 服务", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		path := *file
		if path == "" {
			path = "config.yaml"
		}
		c, raw, err := config.LoadSource(path)
		if err != nil {
			return err
		}
		return deploy.Run(cmd.Context(), cmd.OutOrStdout(), c, raw, dry)
	}}
	cmd.Flags().BoolVar(&dry, "dry-run", false, "仅预演和探测端口，不下载或写入文件")
	root.AddCommand(cmd)
}
