# SBTS 命令参考

[中文](CLI.md) · [English](CLI.en.md) · [快速开始](../README.md#快速开始)

以下假设 `sbts` 在 PATH 中。Windows 当前目录使用 `.\sbts.exe`。带 `sudo` 的示例用于 Linux 托管部署。将 `entry.example.org` 换成客户端可达的入口。链接、二维码及导出文件含凭据，请勿公开。

## 帮助与离线生成

| 命令示例 | 用途与说明 |
| --- | --- |
| `sbts help install` / `sbts install -h` | 查看子命令用法，也可用 --help |
| `sbts version` | 显示版本、提交和构建信息。简版用 sbts -v 或 sbts --version |
| `sbts completion bash` | 输出补全脚本。也支持 zsh、fish、powershell，--no-descriptions 省略说明 |
| `sbts validate -c config.yaml` | 检查 SBTS v1 YAML 或 JSON，成功时输出「SBTS v1 校验通过」 |
| `sbts generate -c config.yaml -o sing-box.json` | 生成含凭据的服务端 JSON，输出目录须已存在 |

## Linux 部署与代理服务

| 命令示例 | 用途与说明 |
| --- | --- |
| `sudo sbts install -c /root/config.yaml --dry-run` | 预演，短暂绑定端口，不下载或写文件 |
| `sudo sbts install -c /root/config.yaml --server entry.example.org` | 部署或更新，保存入口，启用自启并立即运行 |
| `sudo sbts check` | 用内核离线检查已部署的 JSON |
| `sudo sbts status` | 查看主进程、运行状态、开机启动和重启次数 |
| `sudo sbts start` | 立即启动代理 |
| `sudo sbts stop` | 停止代理，现有连接会中断 |
| `sudo sbts restart` | 重启代理以重新加载运行配置 |
| `sudo sbts enable` | 启用开机启动，不改变当前进程 |
| `sudo sbts disable` | 取消自启，不停止当前进程 |
| `sudo sbts logs -n 50` | 查看最近 50 行，分享前脱敏 |
| `sudo sbts logs -f` | 持续跟踪日志，Ctrl+C 退出 |

## 节点与本地订阅

| 命令示例 | 用途与说明 |
| --- | --- |
| `sudo sbts node` | 列出全部已启用链接，重定向时每行一条 |
| `sudo sbts node 1` | 只显示 VLESS Reality 链接 |
| `sudo sbts qr` | 显示全部链接和终端二维码 |
| `sudo sbts qr 4` | 按固定编号显示 TUIC |
| `sudo sbts qr anytls` | 按名称显示 AnyTLS |
| `sbts nodes --server entry.example.org --qr` | 从当前目录的服务端 JSON 生成链接，去掉 --qr 只输出链接 |
| `sbts subscription generate --server entry.example.org --name HK -o subscriptions` | 创建新目录导出客户端文件，已有目录会报错 |

## 在线订阅

| 命令示例 | 用途与说明 |
| --- | --- |
| `sbts subscription serve -c config.yaml --source sing-box.json` | 前台运行 HTTP 服务，首次可写回自动生成的 Token |
| `sbts subscription urls -c config.yaml` | 在另一终端读取本地试用链接 |
| `sudo sbts subscription urls` | 显示部署后的四种含 Token 链接 |
| `sudo sbts subscription token-reset` | 改写 Token，立即撤销旧链接，再执行 urls 更新客户端 |
| `sudo sbts subscription start` | 启动订阅服务 |
| `sudo sbts subscription stop` | 停止订阅服务，客户端无法刷新 |
| `sudo sbts subscription restart` | 重启订阅服务 |
| `sudo sbts subscription status` | 查询订阅单元是否活跃 |

## Linux 卸载

| 命令示例 | 用途与说明 |
| --- | --- |
| `sudo sbts uninstall --dry-run` | 预览普通卸载 |
| `sudo sbts uninstall --purge --dry-run` | 预览彻底卸载 |
| `sudo sbts uninstall` | 输入 uninstall 确认，保留配置和身份 |
| `sudo sbts uninstall --purge` | 输入 purge 确认，永久删除托管配置和本地设备身份 |

## 参数与默认值

| 参数 | 适用命令 | 默认值与行为 |
| --- | --- | --- |
| `-c, --config` | `validate`, `generate`, `install` | `config.yaml`，SBTS v1 用户配置 |
| `-c, --config` | `nodes`, `subscription generate` | `sing-box.json`，服务端配置 |
| `-c, --config` | `node`, `qr` | `/etc/sbts/sing-box.json` |
| `-c, --config` | `subscription serve / urls / token-reset` | `/etc/sbts/config.yaml` |
| `-o, --output` | `generate` / `subscription generate` | `sing-box.json` / `subscriptions` |
| `--server` | `nodes`, `subscription generate` | 必填，入口域名或 IP，不带端口 |
| `--server` | `install` / `node` / `qr` | 可选，安装保存，查询临时覆盖 |
| `--name` | `nodes`, `subscription generate` | 节点名前缀，默认空 |
| `--source` | `subscription serve` | 用户配置同目录的 `sing-box.json` |
| `-n, --lines` / `-f, --follow` | `logs` | 默认 100 行，不跟踪 |
| `--qr` / `--dry-run` / `--purge` | `nodes` / `install, uninstall` / `uninstall` | 均默认关闭 |

代理和订阅的 systemd 控制命令使用固定单元，不传 `-c`。`node` 与 `qr` 可选一个[协议编号或名称](../README.md#协议与出口)，关闭协议后编号不变。

## Linux 安装 SBTS

首个公开版本发布后，Linux AMD64 和 ARM64 用户可在自己的工作目录下载脚本，检查后运行。需要 Bash、curl、awk 和 GNU coreutils。

```bash
curl -fsSL --proto '=https' https://github.com/rocket-tsang/singbox_tailscale/releases/latest/download/install.sh -o install.sh &&
  sudo bash install.sh
sbts version
```

脚本默认安装到 `/usr/local/bin/sbts`。无 sudo 权限时运行 `bash install.sh --bin-dir "$HOME/.local/bin"`，再用 `"$HOME/.local/bin/sbts" version` 查看版本。更新时重新下载最新脚本。安装指定版本可使用 `sudo bash install.sh --version v1.0.0`，请替换为已发布的标签。

每份发布脚本绑定对应版本。脚本检查 SHA256，内容相同则跳过下载，否则在目标目录验证新程序的版本后原子替换。校验清单与程序来自同一仓库，请确认信任下载来源。安装只涉及 SBTS 可执行文件，不会安装 sing-box、写入配置或重启服务。

Windows 程序和离线网页可从 [Releases](https://github.com/rocket-tsang/singbox_tailscale/releases) 下载。维护者请参阅[发布说明](RELEASE.md)。

## Linux 部署预演与服务安装

安装好 SBTS 后，将网页导出的配置私下传到目标 Linux VPS，并限制为仅管理员可读。以下命令要求 root 权限、AMD64 或 ARM64、systemd、可访问的 TUN 字符设备和 CAP_NET_ADMIN。首次安装需能通过 HTTPS 下载 [sing-box 1.14.11 官方发布包](https://github.com/SagerNet/sing-box/releases/tag/v1.14.11)。

**正式安装会启用开机启动并立即运行代理，可能使用 Auth Key 注册 Tailscale 设备。** 请先核对出口、凭据和监听地址，使用真实配置进行部署。只想检查环境时仅执行第一条。

```bash
sudo sbts install -c /root/config.yaml --dry-run
sudo sbts install -c /root/config.yaml
sudo sbts check
sudo sbts status
```

- 预演只读取环境、检查配置和短暂绑定监听端口，不下载、不写文件。VLESS、VMess、AnyTLS 和启用的订阅服务检查 TCP，Hysteria2 和 TUIC 检查 UDP。端口检查只反映当时的占用情况。
- 两个命令都会检查接口名、已有 SBTS 服务文件、运行配置和 Tailscale 状态路径。发现冲突时返回非零状态。请先确认已有部署的归属，不要为通过检查而删除设备状态。
- `sing_box_version` 留空或省略时使用 1.14.11，目前仅接受这一固定版本。安装时持有目录锁，核对预置的压缩包和程序 SHA256，仅提取指定的普通文件，执行版本与编译标签检查。安装到 `/opt/sbts/bin/sing-box-1.14.11` 并创建同目录的 `sing-box` 软链接。重复执行会校验并复用已有程序，拒绝覆盖异常文件或其他版本链接。
- 安装程序保存校验过的输入到 `/etc/sbts/config.yaml`，生成 `/etc/sbts/sing-box.json`。两者权限均为 0600。先对候选 JSON 执行内核检查，成功后才逐个原子替换文件。生成节点时可指定 `sudo sbts nodes -c /etc/sbts/sing-box.json --server entry.example.org`，请替换示例域名。
- 专用单元位于 `/etc/systemd/system/sbts-sing-box.service`，以 root 运行。每次启动前校验配置，异常退出后由 systemd 限速重试。安装检查开机启用和进程状态，**Tailscale 是否登录、出口和断线行为仍需独立验证**。
- 部署状态目录须为 `/var/lib/` 下的独立规范路径，默认 `/var/lib/sing-box/tailscale`，权限 0700。首次安装拒绝接管已有状态或不完整部署。重复安装保留同一路径的设备身份，复用未显式修改的协议凭据和有效证书。运行中的服务跳过原有接口和相同监听端口探测。运行配置未变时不重启，已停用的服务会重新启动并启用。
- 更新时使用部署目录外的配置副本。启动、启用或订阅回环检查失败时会尝试恢复本次替换的文件和原服务状态，已安装的内核及产生的设备身份会保留。首次启动失败若留下状态，请检查日志并确认归属，避免误删设备身份。

### 查看节点链接和二维码

在 Linux 交互终端中，`sudo sbts install` 成功后会列出已启用协议的完整链接。已有安装更新 CLI 后，直接运行以下命令即可，无需重新部署。

```sh
sudo sbts node          # 全部链接
sudo sbts qr            # 全部链接及终端二维码
sudo sbts node 1        # 仅 VLESS Reality 链接
sudo sbts qr 4          # TUIC 链接和二维码
sudo sbts qr anytls     # 按协议名称选择
```

固定编号为 1 vless、2 vmess、3 hysteria2、4 tuic、5 anytls。禁用协议不占用输出行，其余编号不变。链接和二维码含连接凭据，请勿公开。终端太窄时请先加宽窗口再扫码。

快捷命令默认读取 `/etc/sbts/sing-box.json`。第一次未保存入口时，程序从本机网卡尝试推荐地址，优先 IPv4，不调用外部查询服务。确认后回车，或输入客户端可访问的 IP 或域名，输入 `-` 跳过。若服务器位于 NAT 后，请手动填写实际入口。地址保存到 `/etc/sbts/server.conf`（0600），普通卸载保留，清除配置时一并删除。

安装时可用 `sudo sbts install -c /root/config.yaml --server entry.example.org` 保存或更新入口。预演不会保存，非交互安装不会提示或展示链接。快捷命令的 `--server` 仅临时覆盖地址，`-c` 可指定其他服务端 JSON。重定向 `sbts node` 时每行仅输出一条链接。原有 `sbts nodes` 用法不变。

### 联动部署在线订阅

在网页打开「在线订阅」，填写节点入口地址并选择订阅访问模式。使用默认路径 `/usr/local/bin/sbts` 安装 CLI，再执行上面的预演与正式安装命令。启用 `subscription.enabled` 时会自动注册、启用并启动独立的 `sbts-subscription.service`，通过本机回环请求检查鉴权和 sing-box 订阅渲染。

| 访问模式 | 默认监听 | 订阅链接示例 |
| --- | --- | --- |
| 本机模式（默认） | `127.0.0.1` | `http://127.0.0.1:18080/sub/<Token>` |
| 公网 IPv4 | `0.0.0.0` | `http://203.0.113.10:18080/sub/<Token>` |
| HTTPS 域名 | `127.0.0.1` | `https://sub.example.com/sub/<Token>` |

**公网 IPv4 模式直接提供 HTTP，Token 和节点凭据会明文传输。** 对公网长期使用建议选择 HTTPS 域名并配置反向代理。详见[模式选择与公网配置](ONLINE-SUBSCRIPTION.md#订阅访问模式)。

```bash
sudo sbts subscription status
sudo sbts subscription urls
```

链接含 Token，请勿公开。留空 Token 时首次自动生成，重复部署沿用服务器当前值。仅在需要撤销旧链接时运行 `sudo sbts subscription token-reset`，然后重新获取链接。关闭订阅后重新安装会停止托管订阅服务并取消开机启动，保留单元文件。手工安装的同名单元不会被自动接管。

## 卸载与恢复

两种卸载方式任选其一。命令停止并禁用托管订阅服务和主服务，删除对应单元、校验通过的专用 sing-box 内核及其链接。仅当当前运行的程序就是 `/usr/local/bin/sbts` 时才删除该 CLI。自定义安装路径和独立安装的 sing-box 保持原样。

普通卸载保留 `/etc/sbts/config.yaml`、`/etc/sbts/sing-box.json`、配置摘要 `/etc/sbts/.sbts-retained` 和 Tailscale 状态目录。重装 CLI 后运行 `sudo sbts install -c /etc/sbts/config.yaml` 可复用原配置。重装前请勿修改保留文件，需要调整时可用另一份配置作为输入。

`--purge` 还会删除上述托管配置、摘要和本地设备状态，不会注销远端设备。遇到未知状态文件、非托管单元或配置不一致时会拒绝清理。卸载前请备份所需数据，并确保有独立于该服务的管理连接。

## 使用 CLI

在仓库根目录用 Go 1.24 或更新版本构建。以下命令以 Linux 为例，使用网页下载的 config.yaml，也支持 config.json。可用 [虚构样例](../configs/example.yaml) 试跑，请勿直接部署样例。

```sh
go build -o sbts ./cmd/sbts
./sbts validate -c config.yaml
./sbts generate -c config.yaml -o sing-box.json
sing-box check -c sing-box.json
```

前三条命令无需安装 sing-box。最后一条需要已安装的内核，使用上述安装方式时可将命令中的 `sing-box` 换成 `/opt/sbts/bin/sing-box`。离线生成不会下载内核。

- 默认启用日志，级别为 `info`，每条日志带时间戳。
- 输出目录须已存在。使用独立的输出路径，勿将输出文件提交到仓库。JSON 包含明文密钥和内嵌 PEM，Linux 新文件权限为 0600。
- 显式指定的协议凭据优先。同一路径再次生成会复用仍在输出中的凭据和匹配名称的未过期证书。移除协议后再添加可能生成新凭据，请事先备份。换新输出路径会生成新的缺省凭据。
- Reality 使用独立 X25519 密钥，默认以证书名称作为握手域名，请按实际目标设置。VMess 使用 WS，默认路径 /vmess，未启用 TLS。其余三种协议共用一年期自签证书。
- Tailscale endpoint 使用本地 `bootstrap` 解析控制端域名，避免启动时依赖尚未建立的隧道。旧配置需要用新版 CLI 重新生成，已有 v1 YAML / JSON 无需添加字段。
- 所有入站及最终路由指向绑定 Tailscale 接口的 direct-via-tailscale。`dns.final` 和 `route.default_domain_resolver` 均指定 `via-ts`，代理域名解析经该出站访问 1.1.1.1。关闭 IPv6 时通配监听切换为 0.0.0.0，域名仅解析 IPv4。静态检查无法证明 Linux 实际出口或断线行为。

## 从服务端 JSON 生成本地订阅

在服务端 sing-box.json 所在目录运行。将 proxy.example.com 换成客户端能访问的入口域名或公网 IP，不带端口。Windows 使用 .\sbts.exe。可通过 -c 指定其他服务端 JSON，支持 SBTS 生成的单用户、每种协议一个入站的配置。

```sh
./sbts nodes --server proxy.example.com
./sbts nodes --server proxy.example.com --qr
./sbts subscription generate --server proxy.example.com --name 香港 -o subscriptions
```

第一条输出逐行分享链接，第二条同时在终端显示二维码。第三条创建新目录，已有目录不会被覆盖。再次导出时换用新目录。需要在线刷新时使用下方订阅服务。

| 产物 | 用法 |
| --- | --- |
| nodes.txt、base64.txt | 逐条复制分享链接或导入 Base64 聚合内容 |
| qrcode/*.png | 用支持对应协议的客户端扫码 |
| mihomo.yaml | 作为 Mihomo 本地配置导入，使用证书 SHA-256 指纹 |
| sing-box.json | 客户端配置，内嵌公开证书。不要覆盖同名服务端文件 |
| *.crt | 各自签 TLS 协议的公开证书，供支持指定证书的客户端使用 |

两份完整客户端配置均使用本地混合代理端口 7890，选择组 SBTS 默认使用第一个节点。桌面端可将应用的 HTTP 或 SOCKS 代理设为 127.0.0.1:7890。不要同时占用同一端口。

Reality 只输出公钥。Hysteria2 链接附带 pinSHA256。客户端对自签证书和链接参数的支持有差异，尤其是 TUIC 和 AnyTLS，若扫码后证书验证失败，请用支持指定证书的客户端加载对应 .crt，或导入完整 sing-box 客户端配置。分享链接、二维码和订阅文件均含客户端凭据，请勿公开。自定义输出目录请放在版本库外。

## 在线订阅

在网页启用「在线订阅」，填写客户端可达的入口地址。本机试用时将订阅域名留空。按[使用 CLI](#使用-cli) 生成同目录的服务端配置后，运行以下命令。

```sh
./sbts subscription serve -c config.yaml
# 在第二个终端查看含密钥的链接
./sbts subscription urls -c config.yaml
```

首次启动会将自动生成的 Token 写回配置。请妥善保管链接。公网部署、客户端导入、Token 轮换和排障见[在线订阅部署与使用手册](ONLINE-SUBSCRIPTION.md)。
