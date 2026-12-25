# SBTS 发布流程

在 GitHub 启用 Actions。分支推送与 PR 运行 CI，包含 Go、前端、联测、ShellCheck、模拟安装和三平台试打包。分支使用内部测试版本 v0.0.0，不发布文件。

## 本地检查

在 Linux 的仓库根目录使用 Go 1.24 或更高版本、Node.js 24 和 package.json 指定的 pnpm。

```bash
go test ./...
go build -o dist/sbts ./cmd/sbts
SBTS_TEST_CLI="$PWD/dist/sbts" go test -count=1 ./internal/deploy -run '^TestDeployedCLI$'
(cd config-web && pnpm install --frozen-lockfile && pnpm test && pnpm run build)
node config-web/cli.test.mjs ./dist/sbts
shellcheck scripts/*.sh
bash scripts/install_test.sh
bash scripts/package.sh v0.0.0
dist/release/sbts-linux-amd64 version
```

最后一行适用于 AMD64。安装测试使用临时目录和模拟下载，不访问 GitHub 或 Tailscale。

构建后的 CLI 联测会读取临时部署文件，启动实际订阅进程，通过回环端口检查自动识别、Base64、Mihomo 和 sing-box 链接，再轮换 Token 并确认旧链接失效。Linux 上存在 `systemd-analyze` 时，Go 测试还会替换临时单元中的可执行路径并检查单元语法，不注册系统服务。

本地已有测试资源时，可将 `SBTS_TEST_CORE` 设为本机 sing-box 可执行文件的绝对路径，对候选 JSON 执行离线检查。将 `SBTS_TEST_ARCHIVES` 设为两个 Linux 官方压缩包所在目录可验证真实解包和摘要。设置变量后重新执行 `go test -count=1 ./...`。这些检查不覆盖真实 VPS 的开机启动、设备注册、实际出口和公网 HTTPS。

## 正式发布

确认目标提交已推送、CI 通过且没有敏感文件。标签决定发布的提交，任意分支都可触发。以下示例需换成尚未使用的正式版本号。

```bash
git tag v1.0.0
git push origin v1.0.0
```

推送以 v 开头的标签会启动 Release，仅接受 v主版本.次版本.修订号。构建任务只读，测试通过后由独立发布任务使用临时 GITHUB_TOKEN 写入 Release。仓库策略需要允许发布任务写入 contents。建议限制正式标签的创建权限。

检查 [Actions](https://github.com/rocket-tsang/singbox_tailscale/actions) 和 [Releases](https://github.com/rocket-tsang/singbox_tailscale/releases)，确认包含以下六个附件。

- sbts-linux-amd64、sbts-linux-arm64、sbts-windows-amd64.exe
- config-web.html、install.sh、checksums.txt

从 Release 下载全部附件到空目录后运行 `sha256sum -c checksums.txt`。按 README 在 Linux 验证安装、重复安装和版本信息。默认下载地址要求附件可匿名访问。源码中的脚本没有绑定版本，直接运行时需传入 --version。
