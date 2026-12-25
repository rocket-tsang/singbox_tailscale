package deploy

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.yaml.in/yaml/v3"

	"sbts/internal/config"
	"sbts/internal/subscription"
	"sbts/internal/systemd"
)

// 只模拟 systemd 生命周期，实际读取落盘文件并启动生产 HTTP 处理器。
type localSubscription struct {
	fakeService
	dir    string
	srv    *http.Server
	broken bool
}

// 用刚构建的 CLI 验证实际服务入口、默认同目录读取、链接生成与热轮换。
func TestDeployedCLI(t *testing.T) {
	bin := os.Getenv("SBTS_TEST_CLI")
	if bin == "" {
		t.Skip("set SBTS_TEST_CLI to a freshly built CLI")
	}
	proxy, l := setupOnline(t)
	d := onlinePlan(t, proxy, l, port(t))
	if err := d.apply(proxy); err != nil {
		t.Fatal(err)
	}
	if err := l.Action("stop"); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := func(op string) *exec.Cmd {
		return exec.CommandContext(ctx, bin, "subscription", op, "-c", d.source.path)
	}
	proc := cmd("serve")
	stdout, err := proc.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = proc.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { cancel(); proc.Wait() }()
	if _, err = bufio.NewReader(stdout).ReadString('\n'); err != nil {
		t.Fatal("CLI subscription startup failed")
	}
	urls := func(s config.Subscription) {
		out, err := cmd("urls").Output()
		lines := strings.Fields(string(out))
		if err != nil || len(lines) != 4 {
			t.Fatal("unexpected CLI URL count")
		}
		for i, suffix := range []string{"", "/base64", "/mihomo", "/singbox"} {
			if lines[i] != "http://"+s.Address()+"/sub/"+s.Token+suffix {
				t.Fatal("unexpected subscription URL")
			}
			request(t, s, suffix, 200)
		}
	}
	urls(d.desired)
	if err = cmd("token-reset").Run(); err != nil {
		t.Fatal(err)
	}
	request(t, d.desired, "", 404)
	current, err := subscription.Settings(d.source.path)
	if err != nil {
		t.Fatal(err)
	}
	urls(current)
}

func (l *localSubscription) Action(op string) error {
	if err := l.fakeService.Action(op); err != nil {
		return err
	}
	if op == "stop" && l.srv != nil {
		l.srv.Close()
		l.srv = nil
	}
	if op != "start" {
		return nil
	}
	source := filepath.Join(l.dir, "config.yaml")
	s, err := subscription.Settings(source)
	if err != nil {
		return err
	}
	handler, err := subscription.Handler(source, filepath.Join(l.dir, "sing-box.json"))
	if err != nil {
		return err
	}
	if l.broken {
		handler = http.NotFoundHandler()
		l.broken = false
	}
	ln, err := net.Listen("tcp", s.Address())
	if err != nil {
		return err
	}
	l.srv = &http.Server{Handler: handler, ReadHeaderTimeout: time.Second}
	go l.srv.Serve(ln)
	return nil
}

func port(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}

func setupOnline(t *testing.T) (*fakeService, *localSubscription) {
	t.Helper()
	l := &localSubscription{dir: t.TempDir()}
	t.Cleanup(func() {
		if l.srv != nil {
			l.srv.Close()
		}
	})
	return new(fakeService), l
}

func onlinePlan(t *testing.T, proxy *fakeService, l *localSubscription, p int) deployment {
	t.Helper()
	d := testDeployment(l.dir)
	d.online = l
	d.subUnit = fileChange{path: filepath.Join(l.dir, systemd.SubscriptionUnit), mode: 0644}
	if err := d.load(proxy); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile("../../configs/example.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if p != 0 {
		raw = append(raw, fmt.Sprintf("\nsubscription: {enabled: true, server: entry.example.org, listen: 127.0.0.1, port: %d}\n", p)...)
	}
	file := filepath.Join(t.TempDir(), "input.yaml")
	if err = os.WriteFile(file, raw, 0600); err != nil {
		t.Fatal(err)
	}
	c, raw, err := config.LoadSource(file)
	if err != nil {
		t.Fatal(err)
	}
	if err = d.prepare(c, raw); err != nil {
		t.Fatal(err)
	}
	return d
}

func request(t *testing.T, s config.Subscription, suffix string, status int) {
	t.Helper()
	client := http.Client{Timeout: 3 * time.Second}
	res, err := client.Get("http://" + s.Address() + "/sub/" + s.Token + suffix)
	if err != nil {
		t.Fatal("loopback failed")
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil || len(body) == 0 || res.StatusCode != status {
		t.Fatal(suffix, res.StatusCode, err)
	}
}

func TestOnlineLifecycle(t *testing.T) {
	proxy, l := setupOnline(t)
	p := port(t)
	d := onlinePlan(t, proxy, l, p)
	if err := d.apply(proxy); err != nil {
		t.Fatal(err)
	}
	if d.desired.Token == "" || bytes.Contains(d.run.after, []byte(d.desired.Token)) {
		t.Fatal("invalid token handling")
	}
	for _, suffix := range []string{"", "/base64", "/mihomo", "/singbox"} {
		request(t, d.desired, suffix, 200)
	}
	if err := config.SetToken(d.source.path); err != nil {
		t.Fatal(err)
	}
	request(t, d.desired, "", 404)
	current, err := subscription.Settings(d.source.path)
	if err != nil {
		t.Fatal(err)
	}
	proxy.ops = nil
	l.ops = nil
	next := onlinePlan(t, proxy, l, p)
	if err = next.apply(proxy); err != nil {
		t.Fatal(err)
	}
	if next.desired.Token != current.Token || len(proxy.ops)+len(l.ops) != 0 {
		t.Fatal("unexpected restart or token change", proxy.ops, l.ops)
	}
	if !existingBinding(binding{"subscription", "tcp", current.Address()}, next.previous) {
		t.Fatal("self conflict")
	}
	// 变更端口后模拟订阅健康检查失败，应恢复原监听和凭据。
	changed := onlinePlan(t, proxy, l, port(t))
	l.broken = true
	if err = changed.apply(proxy); err == nil || strings.Contains(err.Error(), current.Token) {
		t.Fatal("expected sanitized error")
	}
	request(t, current, "/singbox", 200)
	if err = changed.apply(proxy); err != nil {
		t.Fatal(err)
	}
	request(t, changed.desired, "/mihomo", 200)
	off := onlinePlan(t, proxy, l, 0)
	if err = off.apply(proxy); err != nil {
		t.Fatal(err)
	}
	if l.srv != nil || l.state.Active || l.state.Enabled || len(proxy.ops) != 0 {
		t.Fatal("disable affected proxy or left subscription running")
	}
	on := onlinePlan(t, proxy, l, p)
	if err = on.apply(proxy); err != nil {
		t.Fatal(err)
	}
	if on.desired.Token == current.Token {
		t.Fatal("old link unexpectedly reactivated")
	}
	request(t, current, "", 404)
}

func TestOnlineInstallRollback(t *testing.T) {
	for _, fail := range []string{"enable", "start", "health"} {
		t.Run(fail, func(t *testing.T) {
			proxy, l := setupOnline(t)
			l.fail = fail
			l.broken = fail == "health"
			d := onlinePlan(t, proxy, l, port(t))
			if d.apply(proxy) == nil {
				t.Fatal("expected failure")
			}
			files, err := os.ReadDir(l.dir)
			if err != nil || len(files) != 0 || proxy.state != (systemd.State{}) || l.state != (systemd.State{}) || l.srv != nil {
				t.Fatal(files, proxy.state, l.state, err)
			}
		})
	}
}

func TestOnlineJSONAndConflicts(t *testing.T) {
	proxy, l := setupOnline(t)
	d := onlinePlan(t, proxy, l, port(t))
	var v map[string]any
	if err := yaml.Unmarshal(d.source.after, &v); err != nil {
		t.Fatal(err)
	}
	delete(v["subscription"].(map[string]any), "token")
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	c, err := config.ParseSource(raw)
	if err != nil {
		t.Fatal(err)
	}
	if err = d.prepare(c, raw); err != nil || !json.Valid(d.source.after) {
		t.Fatal("JSON", err)
	}
	if err = d.apply(proxy); err != nil {
		t.Fatal(err)
	}
	request(t, d.desired, "/base64", 200)
	next := onlinePlan(t, proxy, l, c.Subscription.Port)
	c.Subscription.Token = strings.Repeat("a", 40)
	if err = next.prepare(c, raw); err == nil {
		t.Fatal("accepted stale token")
	}
	if err = os.WriteFile(d.subUnit.path, []byte("manual unit"), 0644); err != nil {
		t.Fatal(err)
	}
	if err = next.load(proxy); err == nil {
		t.Fatal("accepted foreign service")
	}
}

func TestAddSubscriptionToRunningProxy(t *testing.T) {
	proxy, l := setupOnline(t)
	off := onlinePlan(t, proxy, l, 0)
	if err := off.apply(proxy); err != nil {
		t.Fatal(err)
	}
	proxy.ops = nil
	on := onlinePlan(t, proxy, l, port(t))
	l.fail = "start"
	if on.apply(proxy) == nil {
		t.Fatal("expected failure")
	}
	if !proxy.state.Active || !proxy.state.Enabled || strings.Join(proxy.ops, ",") != "daemon-reload,daemon-reload" {
		t.Fatal(proxy.ops)
	}
	if _, err := os.Stat(on.subUnit.path); !os.IsNotExist(err) {
		t.Fatal("unit not rolled back")
	}
	l.fail = ""
	if err := on.apply(proxy); err != nil {
		t.Fatal(err)
	}
	request(t, on.desired, "/singbox", 200)
}
