package main

import (
	"errors"
	"fmt"
	"github.com/spf13/cobra"
	"os"
	"path/filepath"
	"sbts/internal/config"
)

func write(file string, c config.Config) error {
	old, e := os.ReadFile(file)
	if e != nil && !os.IsNotExist(e) {
		return e
	}
	data, e := config.Generate(c, old)
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(file), ".sbts-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(append(data, '\n'))
	closeErr := f.Close()
	if e != nil || closeErr != nil {
		return errors.New("写入候选配置失败")
	}
	return os.Rename(f.Name(), file)
}
func run() error {
	var file, out string
	root := &cobra.Command{Use: "sbts", Short: "SBTS 配置、部署与服务管理工具", SilenceUsage: true, SilenceErrors: true}
	root.PersistentFlags().StringVarP(&file, "config", "c", "", "输入文件（配置生成默认 config.yaml，订阅默认 sing-box.json）")
	registerVersion(root)
	registerInstall(root, &file)
	registerUninstall(root, &file)
	registerService(root)
	registerSubscriptions(root)
	for _, name := range []string{"validate", "generate"} {
		cmd := &cobra.Command{Use: name, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
			if file == "" {
				file = "config.yaml"
			}
			c, e := config.Load(file)
			if e != nil {
				return e
			}
			if name == "validate" {
				fmt.Println("SBTS v1 校验通过")
				return nil
			}
			if e = write(out, c); e != nil {
				return e
			}
			fmt.Println("已生成", out, "（含私钥，请妥善保管）")
			return nil
		}}
		cmd.Short = "检查 SBTS v1 用户配置"
		if name == "generate" {
			cmd.Short = "生成 sing-box 运行配置"
			cmd.Flags().StringVarP(&out, "output", "o", "sing-box.json", "目标 JSON，复用已有 SBTS 凭据")
		}
		root.AddCommand(cmd)
	}
	return root.Execute()
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
