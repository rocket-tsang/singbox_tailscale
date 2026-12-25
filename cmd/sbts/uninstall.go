package main

import (
	"errors"
	"github.com/spf13/cobra"
	"sbts/internal/deploy"
)

func registerUninstall(root *cobra.Command, file *string) {
	var dry, purge bool
	cmd := &cobra.Command{Use: "uninstall", Short: "预览并确认卸载 Linux 托管服务和程序", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		if *file != "" {
			return errors.New("uninstall 仅处理固定部署路径，不接受 -c")
		}
		return deploy.Uninstall(cmd.Context(), cmd.InOrStdin(), cmd.OutOrStdout(), dry, purge)
	}}
	cmd.Flags().BoolVar(&dry, "dry-run", false, "仅显示卸载计划")
	cmd.Flags().BoolVar(&purge, "purge", false, "同时删除托管配置、凭据和本地 Tailscale 设备状态")
	root.AddCommand(cmd)
}
