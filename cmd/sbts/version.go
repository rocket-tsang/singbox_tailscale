package main

import (
	"runtime"

	"github.com/spf13/cobra"
)

var (
	version   = "dev"
	commit    = "unknown"
	buildTime = "unknown"
)

func registerVersion(root *cobra.Command) {
	root.Version = version
	root.SetVersionTemplate("{{.Version}}\n")
	root.AddCommand(&cobra.Command{
		Use: "version", Short: "显示版本及构建信息", Args: cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Printf("SBTS %s\n提交 %s\n构建时间 %s\n%s %s/%s\n",
				version, commit, buildTime, runtime.Version(), runtime.GOOS, runtime.GOARCH)
		},
	})
}
