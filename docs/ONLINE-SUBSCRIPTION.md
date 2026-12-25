# 在线订阅部署与使用手册

SBTS 从服务端配置生成客户端订阅。订阅服务独立于 sing-box，成功下载订阅只能证明配置可读取和转换。

## 订阅访问模式

网页根据 `listen`、`public_host` 和 `domain` 识别模式。旧 v1 文件无需迁移，省略监听地址时默认使用 `127.0.0.1`。本机和 HTTPS 仍支持旧配置中的回环地址，例如 `::1`。新增加的 `public_host` 仅在公网 IPv4 模式填写，使用该字段时请同步更新 CLI。

| 模式 | listen | public_host | domain | 访问方式 |
| --- | --- | --- | --- | --- |
| 本机 | 127.0.0.1 | 留空 | 留空 | VPS 本机 HTTP |
| 公网 IPv4 | 0.0.0.0 | VPS 对外 IPv4 | 留空 | 直接 HTTP，使用订阅端口 |
| HTTPS 域名 | 127.0.0.1 | 留空 | 订阅域名 | HTTPS 反向代理 |

公网 IPv4 示例使用文档示例地址。请将 `server` 替换为代理客户端连接的节点地址，将 `public_host` 替换为客户端下载订阅使用的公网 IPv4。这两个地址可以不同。

```yaml
subscription:
  enabled: true
  server: 203.0.113.10
  listen: 0.0.0.0
  port: 18080
  public_host: 203.0.113.10
  domain: ""
  token: ""
```

此时服务监听所有 IPv4 接口，`sbts subscription urls` 输出形如 `http://203.0.113.10:18080/sub/<Token>` 的链接。不要把协议、端口、路径或私网 IP 填进 `public_host`。配置校验不检查 IP 归属或外部连通性。

**HTTP 会明文传输 Token 和整个订阅内容，包括节点凭据。** 建议在公网使用[HTTPS 域名模式](#配置公网-https)。若选择直接 HTTP，请在 VPS 防火墙和云安全组中限制订阅 TCP 端口的访问来源。安装程序不会自动修改防火墙或 NAT 映射。切换回本机或 HTTPS 后请撤销不再需要的端口放行规则。

## 准备配置

以下命令从仓库根目录执行。准备 Linux VPS、Go 1.24 或更新版本和网页导出的完整 `config.yaml`。已备好对应 Linux 架构的 `sbts` 时可跳过编译。网页构建和配置导出见 [README](../README.md#快速使用)。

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

将上面的片段合并到配置顶层。已有 `subscription` 时编辑原字段。将 `server` 换成入口域名或 IP，省略协议和端口。`name` 是节点名前缀。首次部署可执行以下命令。

```sh
umask 077
go build -o sbts ./cmd/sbts
./sbts validate -c config.yaml
./sbts generate -c config.yaml -o sing-box.json
```

已有运行中的节点时，直接使用实际的服务端 JSON，跳过生成步骤，避免新路径生成不同凭据。请勿使用本地订阅导出目录里的同名客户端文件。两份配置均含密钥，请限制读取权限。

## 前台运行

请使用自己的入口和域名。本机测试时将 domain 留空。服务读取用户配置同目录的服务端 sing-box.json，可用 --source 指定其他路径。

```sh
./sbts subscription serve -c config.yaml
# 在第二个终端运行
./sbts subscription urls -c config.yaml
```

Token 留空时首次启动自动生成 32 字节随机值并写回用户配置。轮换会原子替换同一文件，可能改变格式，目录须可写。重置立即撤销旧地址，请重新执行 urls 并更新客户端。替换用户配置时保留最新 Token，避免意外恢复旧地址。不要公开订阅链接或将路径记入访问日志。

在 VPS 本机使用下方[验证方法](#验证订阅)检查链接。前台测试结束后按 Ctrl+C 释放端口。准备公网部署时，将 `domain` 改为实际订阅域名，保留刚写入的 Token。

## 与代理一起部署

在使用 systemd 的 Linux VPS 上，按 [README 部署步骤](../README.md#linux-部署预演与服务安装) 将 CLI 安装到 `/usr/local/bin/sbts`。准备启用了订阅的完整用户配置。若使用此方式，无需先生成服务端 JSON，也无需手动复制单元文件。

```sh
sudo sbts install -c /root/config.yaml --dry-run
sudo sbts install -c /root/config.yaml
sudo sbts status
sudo sbts subscription status
sudo sbts subscription urls
```

正式安装会启动代理并可能注册 Tailscale 设备。安装程序始终向本机发送带鉴权的 HEAD 请求，检查 sing-box 格式响应。公网 IPv4 模式也只访问 127.0.0.1，不向 public_host 发送 Token。默认不会在安装输出中展示完整链接。

- 自动生成的 Token 写入 `/etc/sbts/config.yaml`，原始上传文件保持不变。更新时可留空，自动沿用已部署的最新值。不同的显式 Token 会阻止覆盖，请通过 token-reset 轮换。
- 修改监听地址或端口时重新启动订阅服务。仅修改名称或入口地址时，服务会在下一次请求读取部署文件。变更访问模式、域名或公网地址后请重新获取链接并更新客户端。订阅与代理独立运行，单独启停订阅不会停止代理。
- 关闭订阅并重新部署后，订阅服务停止且取消开机启动。若配置中省略订阅段，再次启用并留空 Token 会生成新链接。若曾手工安装同名单元，请先检查服务归属并备份配置，自动流程不会覆盖手工单元。
- 初次启动或更新失败时，用 `sudo journalctl -u sbts-subscription.service -n 50 --no-pager` 检查日志。请勿公开原始日志或链接。

## Linux systemd

以下为单独安装订阅服务的方式。已由 `sbts install` 托管的实例请跳过本节。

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

[服务单元](../deploy/sbts-subscription.service) 默认读取 `/etc/sbts/config.yaml` 和 `/etc/sbts/sing-box.json`。管理命令不接受 `-c`。`status` 输出 `active` 后再验证下载。

## 配置公网 HTTPS

1. 为订阅域名添加指向 VPS 公网 IPv4 的 A 记录。仅在 IPv6 可达时添加 AAAA。用 `getent ahosts sub.example.com` 核对解析结果。允许公网访问 TCP 80 和 443，保持 18080 仅本机可达。
2. 在提供 Caddy 2 软件包的 Debian 或 Ubuntu 上，以 root 执行 `apt update && apt install caddy`。其他环境参考 [Caddy 官方安装指南](https://caddyserver.com/docs/install)。若已有 Web 服务器占用端口，先协调站点配置。
3. 把 [Caddy 示例](../deploy/Caddyfile.example) 的站点块合并到 `/etc/caddy/Caddyfile`，保留其他站点。替换域名和上游地址，保留完整的 `/sub/*` 请求路径。避免在代理或监控日志中记录含 Token 的 URL。
4. 验证配置，成功后加载。Caddy 会为满足条件的域名[自动申请和续期证书](https://caddyserver.com/docs/automatic-https)。SBTS 的 `domain` 只决定链接输出。

```sh
caddy validate --config /etc/caddy/Caddyfile &&
  systemctl enable --now caddy &&
  systemctl reload caddy
sbts subscription urls
```

## 验证订阅

在 Bash 中运行，按提示粘贴 `urls` 输出的链接。前台测试用本机 HTTP 地址，公网测试在另一台设备用 HTTPS 地址。以下命令只请求响应头，链接不会写入命令历史。

```bash
read -rsp '粘贴订阅链接 ' url
echo
printf 'url = "%s"\n' "$url" | curl -sSI --config -
unset url
```

成功时应返回 200 和 `Cache-Control: no-store`。固定格式的 Content-Type 分别为 `text/plain`、`application/yaml`、`application/json`。再用客户端实际导入，核对节点名称和数量。

## 导入客户端

| 请求路径 | 响应 |
| --- | --- |
| /sub/令牌 | 按 User-Agent 识别 Clash、Mihomo、sing-box，其他返回 Base64 |
| /sub/令牌/base64 | 聚合分享链接 |
| /sub/令牌/mihomo | Mihomo YAML |
| /sub/令牌/singbox | sing-box 客户端 JSON |

建议优先使用固定格式链接。每次请求读取最新服务端 JSON，更新节点后请确保订阅服务读取的文件与实际运行配置一致。无需执行本地 subscription generate。订阅服务不会重启 sing-box。

1. 在客户端的配置管理中新增远程配置或订阅。Mihomo 内核客户端选 `/mihomo`，支持远程配置的 sing-box 客户端选 `/singbox`，仅接受聚合分享链接的客户端选 `/base64`。
2. 粘贴完整链接，保存并手动更新一次。选择新配置和目标节点。两份完整配置默认使用本地混合代理端口 7890，避免同时启动。
3. 在支持定时更新的客户端中设置刷新间隔。SBTS 在客户端请求时返回最新内容，不主动推送。客户端不支持远程配置时，可使用[本地订阅](../README.md#从服务端-json-生成本地订阅)。

## 更新节点与轮换 Token

- **更新节点**。先备份用户配置和服务端 JSON。使用原输出路径生成并用 `sing-box check -c /etc/sbts/sing-box.json` 检查，确认实际运行的 sing-box 也已加载新配置，再手动刷新客户端。如果运行配置位于别处，记得同步订阅服务读取的副本。
- **轮换链接**。以下命令适用于默认 systemd 路径。前台运行时给两条命令都加上 `-c config.yaml`。

```sh
sbts subscription token-reset
sbts subscription urls
```

无需重启。用上面的验证方法确认旧链接返回 404、新链接返回 200，再替换各客户端中的链接。旧链接失效后，已下载的节点凭据仍可使用。如果怀疑凭据也已泄露，请同时更换相关入站凭据并更新服务端。

## 故障排查

| 现象 | 优先检查 |
| --- | --- |
| 服务启动失败 | 查看 `journalctl -u sbts-subscription -n 50`，检查订阅开关、文件权限、端口占用和服务端 JSON |
| 返回 404 | 重新查询链接，确认 Token、格式后缀和路径。只支持 GET 和 HEAD。修改监听地址后需重启 |
| 返回 503 | 检查服务端 JSON 是否可读、完整，是否误用了客户端配置 |
| 公网返回 502 | 先检查本机服务状态，再核对 Caddy 上游地址和端口 |
| HTTPS 证书错误 | 检查域名解析、80 和 443 可达性及 `journalctl -u caddy -n 50`，不要跳过证书验证 |
| 下载成功但导入失败 | 使用固定格式链接，检查客户端支持的协议及证书参数 |

