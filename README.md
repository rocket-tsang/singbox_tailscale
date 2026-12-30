# SBTS · sing-box × Tailscale

**简体中文** · [English](README.en.md)

用离线网页选择入站协议和一个 Tailscale 出口，再用 SBTS 命令行生成 sing-box 配置或部署到 Linux 入口服务器。

`SBTS v1` · `sing-box 1.14.11` · `Linux AMD64 / ARM64` · `离线 Web`

[✨ 功能特性](#功能特性) · [🏗️ 工作原理](#工作原理) · [🚀 快速开始](#快速开始) · [🛠️ 命令速查](#命令速查) · [📡 订阅管理](#订阅管理) · [💻 从源码运行](#从源码运行) · [📚 完整手册](docs/CLI.md)

<a name="功能特性"></a>

## ✨ 功能特性

- **离线配置**　浏览器本地编辑、校验并导入导出 SBTS v1 YAML 或 JSON，仅保存主题偏好。
- **Linux 部署**　预演安装，使用 systemd 管理代理和可选的在线订阅服务。
- **客户端导入**　生成链接、二维码、Mihomo 和 sing-box 客户端配置。

<a name="工作原理"></a>

## 🏗️ 工作原理

![请求经本地代理、入口 VPS、Tailscale 出口到达网站，响应沿原路返回](docs/images/request-response.svg)

客户端连接**入口 VPS**，sing-box 经 Tailscale 隧道把流量交给**出口节点**。按预期路由时，网站看到出口的公网 IP。网页只生成配置，实际登录、出口 IP 及断线行为需要单独验证。

<a name="协议与出口"></a>

## 📦 协议与出口

| 编号 | 查询名 | 入站协议 | 默认端口 | 可选参数 |
| --- | --- | --- | --- | --- |
| 1 | `vless` | VLESS Reality | 33447/TCP | UUID、服务名、握手目标、私钥、Short ID |
| 2 | `vmess` | VMess WebSocket | 2082/TCP | UUID、WS 路径 |
| 3 | `hysteria2` | Hysteria2 | 14992/UDP | 密码 |
| 4 | `tuic` | TUIC | 50046/UDP | UUID、密码 |
| 5 | `anytls` | AnyTLS | 63067/TCP | 密码 |

默认全开。至少保留一种，端口不能重复。禁用的协议不导出，导入时缺失的协议保持关闭，编号固定。

<a name="快速开始"></a>

## 🚀 快速开始

### 1. 导出配置

从 [Releases](https://github.com/rocket-tsang/singbox_tailscale/releases) 下载 `config-web.html` 并用浏览器打开。没有附件时可[从源码构建](#从源码运行)。只体验网页可按[图文指南](docs/GUIDELINE.md)使用虚构值。

填写入口主机名、已获准的出口节点名称或 Tailscale IP，以及供入口注册的 Auth Key。选择客户端支持的协议，核对监听地址并下载 `config.yaml`。**预览会遮罩密钥，复制和下载包含明文凭据。**

### 2. 安装 CLI

准备 Linux AMD64 或 ARM64 VPS，需要 root、systemd、TUN、`CAP_NET_ADMIN` 和 HTTPS 下载权限。发布脚本需要 Bash、curl、awk 和 GNU coreutils。下载后先检查脚本，再执行安装。此步仅安装 CLI。

```bash
curl -fsSL --proto '=https' https://github.com/rocket-tsang/singbox_tailscale/releases/latest/download/install.sh -o install.sh
```

```bash
sudo bash install.sh
sbts version
```

### 3. 上传并预演

通过私密通道把真实配置传到 VPS 的 `/root/config.yaml`，在服务器执行以下命令。预演短暂探测端口，不下载或写文件。

```bash
sudo chmod 600 /root/config.yaml
sudo sbts validate -c /root/config.yaml
sudo sbts install -c /root/config.yaml --dry-run
```

### 4. 部署并检查

确认预演通过，将 `entry.example.org` 换成客户端可达的入口域名或 IP。**正式安装会安装 sing-box 1.14.11、启用开机启动并立即启动服务，可能注册 Tailscale 设备。**

```bash
sudo sbts install -c /root/config.yaml --server entry.example.org
sudo sbts check
sudo sbts status
```

### 5. 导入客户端

运行 `sudo sbts node` 复制链接，或用支持对应协议的客户端扫描 `sudo sbts qr` 显示的二维码。只看 VLESS Reality 可用 `sudo sbts qr 1`。请勿分享终端截图。连接后核对实际出口 IP。

<a name="界面预览"></a>

## 📸 界面预览

[![离线配置器与实时预览](docs/images/web-overview.png)](docs/GUIDELINE.md)

<a name="命令速查"></a>

## 🛠️ 命令速查

[完整命令和参数表](docs/CLI.md) · Windows 当前目录下将 `sbts` 换成 `.\sbts.exe`。带 `sudo` 的命令用于 Linux 部署。

| 命令 | 用途 |
| --- | --- |
| `sbts validate -c config.yaml` | 校验用户配置 |
| `sbts generate -c config.yaml -o sing-box.json` | 离线生成服务端 JSON |
| `sudo sbts status` | 查看运行和自启状态 |
| `sudo sbts logs -n 50` | 查看最近 50 行日志 |
| `sudo sbts restart` | 重启代理 |
| `sudo sbts qr anytls` | 查看 AnyTLS 链接和二维码 |
| `sudo sbts uninstall --dry-run` | 预览卸载范围 |

<a name="订阅管理"></a>

## 📡 订阅管理

导入 `mihomo.yaml` 或刷新 `/mihomo` 后，在 `SBTS` 组里可手动选择节点（默认首个），也可选「自动选择」按延迟切换（容差 50 毫秒），或选「负载均衡」按目标分配连接（一致性哈希）。两组的健康检查间隔均为 300 秒，客户端通过节点访问 `https://www.gstatic.com/generate_204`。

**本地导出**　在服务端 `sing-box.json` 所在目录执行，替换入口地址并指定新目录。导出的客户端 JSON 与服务端文件同名，请分开保存。

```sh
sbts subscription generate --server entry.example.org -o subscriptions
```

**在线刷新**　在网页启用在线订阅，填写入口地址并重新部署。用 `sudo sbts subscription status` 检查服务，用 `sudo sbts subscription urls` 获取链接。客户端按需导入 `/mihomo`、`/singbox` 或 `/base64`。

默认仅监听 `127.0.0.1:18080`。公网 IPv4 模式使用明文 HTTP，会暴露 Token 和节点凭据。公网使用建议选择 HTTPS 域名并配置反向代理。

<a name="文件与目录"></a>

## 📂 文件与目录

| Linux 默认路径 | 内容 |
| --- | --- |
| `/usr/local/bin/sbts` | CLI |
| `/opt/sbts/bin/sing-box` | 内核软链接 |
| `/etc/sbts/config.yaml` | 用户配置 |
| `/etc/sbts/sing-box.json` | 服务端运行配置 |
| `/etc/sbts/server.conf` | 已保存的入口地址 |
| `/var/lib/sing-box/tailscale` | 设备身份和状态 |
| `/etc/systemd/system/` | `sbts-sing-box.service`、可选的 `sbts-subscription.service` |

<a name="常见问题"></a>

## ❓ 常见问题

| 问题 | 建议 |
| --- | --- |
| 如何更新配置？ | 编辑部署目录外的副本，重新预演并安装。 |
| 服务正常却无法连接？ | 检查入口地址、对应 TCP 或 UDP 端口、Tailscale 登录和出口授权。用 `sudo sbts logs -f` 查看日志。 |
| 普通卸载后如何恢复？ | 重装 CLI，保持保留文件不变，运行 `sudo sbts install -c /etc/sbts/config.yaml`。`--purge` 会删除本地身份。 |

<a name="从源码运行"></a>

## 💻 从源码运行

在仓库根目录使用 Go 1.24+ 构建 CLI，用 Node.js 24 和 pnpm 构建离线网页。Windows 将输出名改为 `sbts.exe`。

```sh
go test ./...
go build -o sbts ./cmd/sbts
cd config-web
pnpm install --frozen-lockfile
pnpm test
pnpm run build
```

打开 `config-web/dist/index.html`。开发预览在 `config-web/` 下运行 `pnpm run dev`。

<a name="相关文档"></a>

## 📚 相关文档

- [Web 图文指南](docs/GUIDELINE.md) · [CLI 手册](docs/CLI.md) · [虚构样例，仅供练习](configs/example.yaml)
- [在线订阅](docs/ONLINE-SUBSCRIPTION.md) · [进度](docs/PROGRESS.md) · [架构](docs/ARCHITECTURE.md) · [发布](docs/RELEASE.md)
- [需求](docs/DEVELOPMENT-PROMPT.md) · [协作约定](AGENTS.md)

<a name="鸣谢"></a>

## 🙏 鸣谢

感谢 [sing-box](https://github.com/SagerNet/sing-box) 和 [Tailscale](https://github.com/tailscale/tailscale) 的维护者。文档结构参考 [sing-box-windows](https://github.com/xinggaoya/sing-box-windows#quick-start)。
