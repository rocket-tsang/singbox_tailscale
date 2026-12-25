# SBTS · sing-box × Tailscale

SBTS 是一个在浏览器本地运行的配置生成器。填写一个 Tailscale 出口节点，选择入站协议，即可预览、复制或下载 YAML 和 JSON 用户配置。

**目前提供 Web 配置器和 Go 离线 CLI。** 网页导出 SBTS v1 文件，由 CLI 转换为 sing-box JSON。安装内核、管理 systemd 和联网检测留待后续阶段。

## 使用 CLI

在仓库根目录用 Go 1.24 或更新版本构建。以下命令以 Linux 为例，使用网页下载的 config.yaml，也支持 config.json。可用 [虚构样例](configs/example.yaml) 试跑，请勿直接部署样例。

```sh
go build -o sbts ./cmd/sbts
./sbts validate -c config.yaml
./sbts generate -c config.yaml -o sing-box.json
sing-box check -c sing-box.json
```

前三条命令无需安装 sing-box。最后一条需要单独安装内核，本项目以 1.14.11 做过静态检查。输入的 sing_box_version 仅作部署元数据，当前不会自动下载或切换版本。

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

在网页「在线订阅」中打开开关，或向 v1 用户配置添加以下字段。旧文件默认关闭。入口地址是客户端连接的 VPS，域名是提供订阅下载的 HTTPS 地址，两者可不同。

```yaml
subscription:
  enabled: true
  name: USA
  server: entry.example.com
  listen: 127.0.0.1
  port: 18080
  domain: sub.example.com
  token: ""
```

### 前台运行

请使用自己的入口和域名。本机测试时将 domain 留空。服务读取用户配置同目录的服务端 sing-box.json，可用 --source 指定其他路径。

```sh
./sbts subscription serve -c config.yaml
# 在第二个终端运行
./sbts subscription urls -c config.yaml
./sbts subscription token-reset -c config.yaml
```

Token 留空时首次启动自动生成 32 字节随机值并写回用户配置。轮换会原子替换同一文件，可能改变格式，目录须可写。重置立即撤销旧地址，请重新执行 urls 并更新客户端。替换用户配置时保留最新 Token，避免意外恢复旧地址。不要公开订阅链接或将路径记入访问日志。

### Linux systemd

以下以首次安装为例，使用 root，在含有对应架构 sbts、已启用订阅的 config.yaml、服务端 sing-box.json 和 deploy 目录的位置执行。已有安装请先备份，勿覆盖现有凭据。

```sh
install -m 755 sbts /usr/local/bin/sbts
install -d -m 700 /etc/sbts
install -m 600 config.yaml sing-box.json /etc/sbts/
install -m 644 deploy/sbts-subscription.service /etc/systemd/system/
systemctl daemon-reload
systemctl enable sbts-subscription.service
sbts subscription start
sbts subscription status
sbts subscription urls
```

管理命令 start、stop、restart、status 控制 sbts-subscription.service。urls 和 token-reset 默认使用 /etc/sbts/config.yaml。启动失败可查看 `journalctl -u sbts-subscription -n 50`。修改监听地址或端口后需要 restart。前台服务使用 Ctrl+C 停止。

服务只监听回环地址。公网访问时将 [Caddy 示例](deploy/Caddyfile.example) 中的域名和上游地址替换为实际值，配置好 DNS 和 HTTPS 反向代理后再使用域名链接。domain 仅影响 urls 输出，不自动安装 Caddy 或签发证书。

| 请求路径 | 响应 |
| --- | --- |
| /sub/令牌 | 按 User-Agent 识别 Clash、Mihomo、sing-box，其他返回 Base64 |
| /sub/令牌/base64 | 聚合分享链接 |
| /sub/令牌/mihomo | Mihomo YAML |
| /sub/令牌/singbox | sing-box 客户端 JSON |

建议优先使用固定格式链接。每次请求读取最新服务端 JSON，更新节点后请确保订阅服务读取的文件与实际运行配置一致。无需执行本地 subscription generate。订阅服务不会重启 sing-box。

## 快速使用

已有构建产物时，直接用浏览器打开 `config-web/dist/index.html`。所有脚本和样式均内嵌在这个文件中。源码仓库忽略了 `dist/`，首次从源码使用时，请先按下文构建。

1. 填写节点主机名、出口节点名称或 Tailscale IP，以及 Auth Key。当前网页要求填写 Auth Key 才能复制或下载。
2. 选择入站协议，按需调整端口。展开协议行可填写专属参数，部分凭据支持随机生成。
3. 在「高级与服务设置」中检查接口、MTU、监听地址和自签证书名称。网页仅保存证书参数。
4. 在实时预览中切换 YAML 或 JSON，点击下载得到 `config.yaml` 或 `config.json`。也可以复制完整配置。
5. 再次编辑时，通过顶部「导入配置」选择以前导出的文件。导入支持不超过 500,000 字节的 SBTS v1 文件，未知字段会被拒绝。

页面默认使用深色主题，可在顶部切换浅色。浏览器仅保存主题偏好。**预览默认隐藏密钥，复制和下载始终包含明文凭据。** 请妥善保管导出文件，不要提交到仓库。

## 协议与出口

| 入站协议 | 默认端口 | 可选参数 |
| --- | ---: | --- |
| VLESS Reality | 33447 | UUID、服务名、握手目标、私钥、Short ID |
| VMess WebSocket | 2082 | UUID、WebSocket 路径 |
| Hysteria2 | 14992 | 密码 |
| TUIC | 50046 | UUID、密码 |
| AnyTLS | 63067 | 密码 |

五种协议默认启用。至少保留一种，已启用的端口不能重复。导出时省略禁用协议，重新导入时缺失的协议保持禁用。

所有入站共用一个 Tailscale endpoint。路由摘要展示计划使用的接口和出口，网页不会连接 Tailscale 或检测公网 IP。

## 从源码运行

建议使用 Node.js 24 和 pnpm。在项目根目录执行以下命令启动开发服务器。

```sh
cd config-web
pnpm install --frozen-lockfile
pnpm run dev
```

打开终端打印的本地地址。以下命令在 `config-web/` 中执行，分别运行模型测试和生成离线单页。

```sh
pnpm test
pnpm run build
```

前端使用 Svelte 5、TypeScript、Tailwind CSS 4 和 Vite。配置校验使用 Zod，YAML 读写使用 yaml。

## 项目文档

- [当前进度与验收记录](PROGRESS.md)
- [技术选型与规划目录](ARCHITECTURE.md)
- [完整开发需求](DEVELOPMENT-PROMPT.md)
- [开发协作约定](AGENTS.md)
