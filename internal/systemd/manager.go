// Package systemd controls the separate SBTS proxy and subscription units.
package systemd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"
)

const (
	Unit             = "sbts-sing-box.service"
	UnitPath         = "/etc/systemd/system/" + Unit
	SubscriptionUnit = "sbts-subscription.service"
	SubscriptionPath = "/etc/systemd/system/" + SubscriptionUnit
	Binary           = "/opt/sbts/bin/sing-box"
	Config           = "/etc/sbts/sing-box.json"
	Source           = "/etc/sbts/config.yaml"
)

const Template = `[Unit]
Description=SBTS managed sing-box
Wants=network-online.target
After=network-online.target
StartLimitIntervalSec=60
StartLimitBurst=5

[Service]
Type=exec
WorkingDirectory=/var/lib/sbts
ExecStartPre=` + Binary + ` check -c ` + Config + `
ExecStart=` + Binary + ` run -c ` + Config + `
Restart=on-failure
RestartSec=5
LimitNOFILE=1048576
UMask=0077
NoNewPrivileges=yes
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
`

type Manager struct {
	Ctx          context.Context
	Subscription bool
}

func (m Manager) unit() string {
	if m.Subscription {
		return SubscriptionUnit
	}
	return Unit
}

func (m Manager) run(program string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(m.Ctx, 2*time.Minute)
	defer cancel()
	// 配置检查错误可能包含密钥，避免转发子进程输出。
	data, err := exec.CommandContext(ctx, program, args...).Output()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if err != nil {
		return string(data), fmt.Errorf("%s %s 失败：%w", program, args[0], err)
	}
	return string(data), nil
}

func (m Manager) Check(path string) error {
	_, err := m.run(Binary, "check", "-c", path)
	return err
}

func (m Manager) Action(op string) error {
	args := []string{op}
	if op != "daemon-reload" {
		args = append(args, m.unit())
	}
	_, err := m.run("systemctl", args...)
	if err == nil && (op == "start" || op == "restart") {
		// Type=exec 只确认 exec 成功，给进程留出初始化和快速失败的时间。
		select {
		case <-m.Ctx.Done():
			return m.Ctx.Err()
		case <-time.After(2 * time.Second):
		}
		_, err = m.run("systemctl", "is-active", "--quiet", m.unit())
	}
	return err
}

type State struct{ Active, Enabled bool }

func (m Manager) Inspect(installed bool) (State, error) {
	data, err := m.run("systemctl", "show", m.unit(), "--property=LoadState,FragmentPath,DropInPaths,ActiveState,UnitFileState")
	if err != nil {
		var exit *exec.ExitError
		if installed || !errors.As(err, &exit) || exit.ExitCode() != 4 {
			return State{}, err
		}
	}
	return parseUnitState(data, installed, m.unit())
}

func parseState(data string, installed bool) (State, error) {
	return parseUnitState(data, installed, Unit)
}
func parseUnitState(data string, installed bool, unit string) (State, error) {
	fields := map[string]string{}
	for _, line := range strings.Split(data, "\n") {
		k, v, _ := strings.Cut(line, "=")
		fields[k] = v
	}
	if !installed && fields["LoadState"] == "not-found" && fields["ActiveState"] == "inactive" && fields["DropInPaths"] == "" {
		return State{}, nil
	}
	if !installed || fields["LoadState"] != "loaded" || fields["FragmentPath"] != "/etc/systemd/system/"+unit || fields["DropInPaths"] != "" {
		return State{}, errors.New("存在同名服务、覆盖配置或单元未加载，拒绝接管")
	}
	active, enabled := fields["ActiveState"], fields["UnitFileState"]
	if (active != "active" && active != "inactive" && active != "failed") || (enabled != "enabled" && enabled != "disabled") {
		return State{}, errors.New("服务正在切换状态或启用方式异常，请检查 systemctl status " + unit)
	}
	return State{active == "active", enabled == "enabled"}, nil
}

func (m Manager) Command(out io.Writer, op string, follow bool, lines int) error {
	switch op {
	case "logs":
		args := []string{"--no-pager", "-u", m.unit(), "-n", fmt.Sprint(lines)}
		if follow {
			args = append(args, "-f")
		}
		proc := exec.CommandContext(m.Ctx, "journalctl", args...)
		proc.Stdout = out
		return proc.Run()
	case "status":
		data, err := m.run("systemctl", "show", m.unit(), "--property=LoadState,ActiveState,SubState,UnitFileState,MainPID,Result,NRestarts")
		if err == nil {
			fmt.Fprint(out, data)
		}
		return err
	case "check":
		if err := m.Check(Config); err != nil {
			return err
		}
		fmt.Fprintln(out, "运行配置通过 sing-box check，尚未验证实际出口")
		return nil
	case "start", "stop", "restart", "enable", "disable":
		return m.Action(op)
	default:
		return errors.New("不支持的服务操作")
	}
}
