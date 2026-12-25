package main

import (
	"errors"
	"runtime"
	"sbts/internal/systemd"

	"github.com/spf13/cobra"
)

func registerService(root *cobra.Command) {
	for _, item := range []struct{ name, desc string }{
		{"start", "启动代理服务"}, {"stop", "停止代理服务"}, {"restart", "重启代理服务"},
		{"enable", "启用代理服务开机启动"}, {"disable", "关闭代理服务开机启动"},
		{"status", "查看 systemd 服务状态和主进程"}, {"logs", "查看代理服务日志"}, {"check", "检查已部署的运行配置"},
	} {
		var follow bool
		var lines int
		cmd := &cobra.Command{Use: item.name, Short: item.desc, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
			if runtime.GOOS != "linux" {
				return errors.New("代理服务管理仅支持 Linux")
			}
			if cmd.Flags().Changed("config") {
				return errors.New("服务管理使用已部署配置，请勿传 -c")
			}
			if lines < 0 {
				return errors.New("日志行数不能为负")
			}
			return (systemd.Manager{Ctx: cmd.Context()}).Command(cmd.OutOrStdout(), item.name, follow, lines)
		}}
		if item.name == "logs" {
			cmd.Flags().BoolVarP(&follow, "follow", "f", false, "持续显示新日志")
			cmd.Flags().IntVarP(&lines, "lines", "n", 100, "最近日志行数")
		}
		root.AddCommand(cmd)
	}
}
