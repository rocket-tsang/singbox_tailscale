package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"sbts/internal/deploy"
	"sbts/internal/subscription"
	"sbts/internal/systemd"
)

var protocols = [...]string{"vless", "vmess", "hysteria2", "tuic", "anytls"}

func registerShortcuts(root *cobra.Command) {
	for _, name := range []string{"node", "qr"} {
		var server string
		desc := "显示节点链接"
		if name == "qr" {
			desc += "和终端二维码"
		}
		cmd := &cobra.Command{
			Use:   name + " [编号或协议名]",
			Short: desc + "（含凭据）",
			Long:  desc + "。固定编号为 1 vless、2 vmess、3 hysteria2、4 tuic、5 anytls。默认读取 " + systemd.Config,
			Args:  cobra.MaximumNArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				file, _ := cmd.Flags().GetString("config")
				if file == "" {
					file = systemd.Config
				}
				return showNodes(cmd, file, server, args, name == "qr")
			},
		}
		cmd.Flags().StringVar(&server, "server", "", "临时指定入口 IP 或域名")
		root.AddCommand(cmd)
	}
}

func interactive(cmd *cobra.Command) bool {
	return terminal(cmd.InOrStdin()) && terminal(cmd.OutOrStdout()) && terminal(cmd.ErrOrStderr())
}

func afterInstall(cmd *cobra.Command, server string) error {
	if server != "" {
		if err := deploy.SaveServer(server); err != nil {
			return err
		}
	}
	if !interactive(cmd) {
		return nil
	}
	if err := showNodes(cmd, systemd.Config, server, nil, false); err != nil {
		return err
	}
	_, err := fmt.Fprintln(cmd.OutOrStdout(), "\n查看链接  sudo sbts node    全部二维码  sudo sbts qr    单个二维码  sudo sbts qr 1")
	return err
}

func suggestAddress(addrs []net.Addr) string {
	var v4, v6 []string
	for _, a := range addrs {
		p, e := netip.ParsePrefix(a.String())
		if e != nil {
			continue
		}
		ip := p.Addr().Unmap()
		if !ip.IsGlobalUnicast() || ip.IsPrivate() || netip.MustParsePrefix("100.64.0.0/10").Contains(ip) {
			continue
		}
		if ip.Is4() {
			v4 = append(v4, ip.String())
		} else {
			v6 = append(v6, ip.String())
		}
	}
	if len(v4) == 1 {
		return v4[0]
	}
	if len(v4) == 0 && len(v6) == 1 {
		return v6[0]
	}
	return ""
}

func askServer(in io.Reader, out io.Writer, suggestion string) (string, error) {
	reader := bufio.NewReader(in)
	for {
		fmt.Fprint(out, "请输入节点入口 IP 或域名")
		if suggestion != "" {
			fmt.Fprintf(out, "（回车确认本机地址 %s）", suggestion)
		}
		fmt.Fprint(out, "，输入 - 跳过：")
		line, err := reader.ReadString('\n')
		if err != nil {
			return "", err
		}
		host := strings.TrimSpace(line)
		if host == "-" {
			return "", nil
		}
		if host == "" {
			host = suggestion
		}
		if err := subscription.ValidateServer(host); err != nil {
			fmt.Fprintln(out, err)
			continue
		}
		return host, nil
	}
}

func showNodes(cmd *cobra.Command, file, host string, args []string, qr bool) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	if host == "" {
		host, err = deploy.SavedServer()
		if err != nil {
			return err
		}
	}
	save := host == ""
	if save {
		if file != systemd.Config || !interactive(cmd) {
			return errors.New("尚未保存节点入口，请用 --server 指定 IP 或域名")
		}
		addrs, _ := net.InterfaceAddrs()
		host, err = askServer(cmd.InOrStdin(), cmd.ErrOrStderr(), suggestAddress(addrs))
		if err != nil || host == "" {
			return err
		}
	}
	nodes, err := subscription.Parse(data, host, "")
	if err != nil {
		return err
	}
	if save {
		if err := deploy.SaveServer(host); err != nil {
			fmt.Fprintln(cmd.ErrOrStderr(), "未保存入口地址：", err)
		}
	}
	return printNodes(cmd.OutOrStdout(), nodes, host, args, qr, terminal(cmd.OutOrStdout()))
}

func printNodes(out io.Writer, nodes []subscription.Node, host string, args []string, qr, pretty bool) error {
	if pretty {
		fmt.Fprintf(out, "\n节点入口 %s · 已启用 %d 个协议 · 含连接凭据，请勿公开\n", host, len(nodes))
	}
	selected := ""
	if len(args) > 0 {
		selected = strings.ToLower(args[0])
	}
	for i, proto := range protocols {
		if len(args) > 0 && selected != proto && selected != strconv.Itoa(i+1) {
			continue
		}
		for _, node := range nodes {
			if node.Protocol() != proto {
				continue
			}
			if pretty {
				title := fmt.Sprintf("[%d] %s · 端口 %d", i+1, node.Name, node.Port())
				if os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb" {
					title = "\x1b[1;36m" + title + "\x1b[0m"
				}
				fmt.Fprintln(out, "\n"+title)
			}
			if err := subscription.Print(out, []subscription.Node{node}, qr); err != nil {
				return err
			}
			if len(args) > 0 {
				return nil
			}
		}
		if len(args) > 0 {
			return fmt.Errorf("协议 %s 未启用", proto)
		}
	}
	if len(args) > 0 {
		return errors.New("请输入 1–5 或 vless、vmess、hysteria2、tuic、anytls")
	}
	return nil
}
