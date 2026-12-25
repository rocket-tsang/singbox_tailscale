package deploy

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"

	"sbts/internal/config"
	"sbts/internal/core"
	"sbts/internal/systemd"
)

func checkHost(out io.Writer, c config.Config, d deployment) error {
	var failures []error
	check := func(name string, err error) {
		if err != nil {
			failures = append(failures, fmt.Errorf("%s：%w", name, err))
			return
		}
		fmt.Fprintln(out, "通过", name)
	}
	if os.Geteuid() != 0 {
		failures = append(failures, errors.New("请使用 sudo 或 root 执行"))
	}
	_, err := exec.LookPath("systemctl")
	if err == nil {
		_, err = os.Stat("/run/systemd/system")
	}
	check("systemd 环境", err)
	tun, err := os.OpenFile("/dev/net/tun", os.O_RDWR|syscall.O_NONBLOCK, 0)
	if err == nil {
		info, e := tun.Stat()
		tun.Close()
		err = e
		if e == nil && info.Mode()&os.ModeCharDevice == 0 {
			err = errors.New("不是字符设备")
		}
	}
	check("TUN 设备访问", err)
	check("CAP_NET_ADMIN", netAdmin())
	interfaces, err := net.Interfaces()
	name := c.Tailscale.Interface
	if name == "." || name == ".." {
		err = errors.New("接口名无效")
	}
	for _, i := range interfaces {
		if i.Name == name && !(d.state.Active && name == d.previous.Tailscale.Interface) {
			err = errors.New("接口已存在，拒绝接管")
		}
	}
	check("接口名 "+name, err)
	path := c.Tailscale.State
	if filepath.Clean(path) != path || !strings.HasPrefix(path, "/var/lib/") || path == "/var/lib/sbts" {
		failures = append(failures, fmt.Errorf("部署状态目录必须是 /var/lib 下的独立规范路径：%q", path))
	} else if d.previous.Tailscale.State != "" && d.previous.Tailscale.State != path {
		failures = append(failures, errors.New("拒绝更换已有 Tailscale 状态路径"))
	} else if info, e := os.Lstat(path); e == nil {
		if d.previous.Tailscale.State == "" || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
			failures = append(failures, fmt.Errorf("拒绝接管已有状态或权限异常：%q", path))
		}
	} else if !os.IsNotExist(e) {
		failures = append(failures, e)
	}
	for _, path := range []string{"/usr/bin/sing-box", "/usr/local/bin/sing-box", "/etc/sing-box/config.json", "/etc/systemd/system/sing-box.service", "/usr/lib/systemd/system/sing-box.service"} {
		if _, e := os.Lstat(path); e == nil {
			fmt.Fprintln(out, "发现已有安装，保持原样", path)
		}
	}
	return errors.Join(failures...)
}

func netAdmin() error {
	data, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return err
	}
	for _, line := range strings.Split(string(data), "\n") {
		if mask, ok := strings.CutPrefix(line, "CapEff:"); ok {
			value, err := strconv.ParseUint(strings.TrimSpace(mask), 16, 64)
			if err == nil && value&(1<<12) != 0 {
				return nil
			}
			break
		}
	}
	return errors.New("缺少管理网络接口的权限，请检查 VPS 或容器授权")
}

// 逐级检查，避免以 root 身份向软链接或可被普通用户替换的目录写入。
func trustedDir(path string, create bool) error {
	parent := filepath.Dir(path)
	if parent != path {
		if err := trustedDir(parent, create); err != nil {
			return err
		}
	}
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		if !create {
			return nil
		}
		if err = os.Mkdir(path, 0755); err != nil && !os.IsExist(err) {
			return err
		}
		info, err = os.Lstat(path)
	}
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode().Perm()&0022 != 0 || info.Sys().(*syscall.Stat_t).Uid != 0 {
		return fmt.Errorf("目录必须由 root 管理且不可由其他用户写入：%s", path)
	}
	return nil
}

func Run(ctx context.Context, out io.Writer, c config.Config, raw []byte, dry bool) error {
	release, err := core.Resolve(c.Version, runtime.GOARCH)
	if err != nil {
		return err
	}
	if dry {
		fmt.Fprintln(out, "部署预演，不下载、不写入、不启动服务")
	}
	fmt.Fprintln(out, "Linux", runtime.GOARCH, "sing-box", core.Version)
	if data, e := os.ReadFile("/etc/os-release"); e == nil {
		for _, line := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(line, "PRETTY_NAME=") {
				fmt.Fprintln(out, strings.TrimPrefix(line, "PRETTY_NAME="))
				break
			}
		}
	}
	fmt.Fprintf(out, "预期出口 %q，尚未联网验证\n", c.Tailscale.Exit)
	mgr := systemd.Manager{Ctx: ctx}
	d := deployment{source: fileChange{path: systemd.Source, mode: 0600}, run: fileChange{path: systemd.Config, mode: 0600}, unit: fileChange{path: systemd.UnitPath, mode: 0644}}
	d.subUnit = fileChange{path: systemd.SubscriptionPath, mode: 0644}
	d.online = systemd.Manager{Ctx: ctx, Subscription: true}
	dirs := []string{core.Directory, "/etc/sbts", "/etc/systemd/system", "/var/lib/sbts", c.Tailscale.State}
	var loadErr error
	for _, dir := range dirs {
		if e := trustedDir(dir, false); e != nil {
			loadErr = e
			break
		}
	}
	if loadErr == nil {
		for _, path := range []string{systemd.Config, systemd.Source, systemd.UnitPath, systemd.SubscriptionPath} {
			if info, e := os.Lstat(path); e == nil && info.Sys().(*syscall.Stat_t).Uid != 0 {
				loadErr = fmt.Errorf("文件必须属于 root：%s", path)
				break
			}
		}
	}
	if loadErr == nil {
		loadErr = d.load(mgr)
	}
	hostErr := checkHost(out, c, d)
	var running config.Config
	if d.state.Active {
		running = d.previous
	}
	running.Subscription = d.previous.Subscription
	running.Subscription.Enabled = d.subState.Active
	portsErr := probe(out, c, running)
	if c.Subscription.Enabled {
		fmt.Fprintf(out, "订阅监听 %s，访问地址 %s，回环检查 %s\n", c.Subscription.Address(), c.Subscription.BaseURL(), c.Subscription.LocalAddress())
		if c.Subscription.PublicIPv4() {
			fmt.Fprintln(out, "警告：所有 IPv4 接口均可接收连接，公网 HTTP 会明文传输 Token 和节点凭据。")
		}
		if e := trustedDir("/usr/local/bin", false); e != nil {
			return e
		}
		info, e := os.Lstat("/usr/local/bin/sbts")
		if e != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0122 != 0100 || info.Sys().(*syscall.Stat_t).Uid != 0 {
			return errors.New("订阅服务需要 root 管理的可执行文件 /usr/local/bin/sbts，请先安装 SBTS")
		}
	} else if d.subUnit.before != nil {
		fmt.Fprintln(out, "计划：停止并禁用托管订阅服务")
	}
	if loadErr != nil {
		return errors.Join(hostErr, portsErr, loadErr)
	}
	reuse, err := release.Inspect(core.Directory)
	if err != nil {
		return errors.Join(hostErr, portsErr, err)
	}
	action := "下载官方内核并校验"
	if reuse {
		action = "复用已校验的内核"
	}
	fmt.Fprintf(out, "计划：%s，执行版本自检，确保 %s/sing-box 指向 %s\n", action, core.Directory, core.Name)
	fmt.Fprintln(out, "计划：生成并检查 /etc/sbts/sing-box.json，启用并启动", systemd.Unit)
	if err = errors.Join(hostErr, portsErr); err != nil {
		return err
	}
	if err = d.prepare(c, raw); err != nil || dry {
		return err
	}
	if err = trustedDir(core.Directory, true); err != nil {
		return err
	}
	lock, err := os.Open(core.Directory)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return fmt.Errorf("无法获取部署锁：%w", err)
	}
	// 锁前的预检可能已过期，禁止覆盖并发安装结果。
	if err = d.unchanged(mgr); err != nil {
		return err
	}
	if err = release.Install(ctx, core.Directory); err != nil {
		return err
	}
	for _, dir := range dirs[1 : len(dirs)-1] {
		if err = trustedDir(dir, true); err != nil {
			return err
		}
	}
	if err = trustedDir(filepath.Dir(c.Tailscale.State), true); err != nil {
		return err
	}
	if err = os.Mkdir(c.Tailscale.State, 0700); err == nil {
		defer func() {
			if err != nil {
				os.Remove(c.Tailscale.State)
			}
		}()
	} else if !os.IsExist(err) || d.previous.Tailscale.State == "" {
		return err
	}
	if err = trustedDir(c.Tailscale.State, false); err != nil {
		return err
	}
	retained := d.retained()
	if err = d.apply(mgr); err != nil {
		return err
	}
	if retained {
		if err := os.Remove(d.receipt()); err != nil && !os.IsNotExist(err) {
			fmt.Fprintln(out, "未能清理卸载记录", err)
		}
	}
	fmt.Fprintln(out, "运行配置已校验，代理服务已启用且当前运行中。Tailscale 连接和实际出口尚未验证。")
	if c.Subscription.Enabled {
		fmt.Fprintln(out, "订阅服务已启用，本机鉴权与渲染通过。运行 sudo sbts subscription urls 查看含 Token 的链接。公网可达性尚未验证。")
	}
	return nil
}

const serverPath = "/etc/sbts/server.conf"
const serverHeader = "# SBTS node entry v1\n"

func SavedServer() (string, error) {
	if err := trustedDir("/etc/sbts", false); err != nil {
		return "", err
	}
	if ok, err := ownedFile(serverPath); err != nil || !ok {
		return "", err
	}
	data, err := os.ReadFile(serverPath)
	if err != nil {
		return "", err
	}
	host, ok := strings.CutPrefix(string(data), serverHeader)
	if !ok {
		return "", errors.New("无法识别已有 server.conf，拒绝接管")
	}
	return strings.TrimSpace(host), nil
}

func SaveServer(host string) error {
	if _, err := SavedServer(); err != nil {
		return err
	}
	f := fileChange{path: serverPath, mode: 0600}
	tmp, err := f.stage([]byte(serverHeader + host + "\n"))
	if err != nil {
		return err
	}
	defer os.Remove(tmp)
	return os.Rename(tmp, serverPath)
}
