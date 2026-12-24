# singbox-ts 开发 Prompt

你是一名熟悉 Linux、sing-box、Tailscale、systemd 和网络路由的高级软件工程师。请设计并分阶段实现一个可重复执行的 Linux VPS 部署工具。参考 [argosbx](https://github.com/yonggekkk/argosbx) 的部署体验和用户提供的 sing-box-s2.json 的结构。不要复制参考文件中的凭据、出口地址或未使用的路由。

## 第一阶段目标

支持 Ubuntu 22.04、24.04 和 Debian 12，覆盖 amd64 和 arm64，使用 systemd 和 root 或 sudo 权限。检测系统、架构、权限、TUN 设备和端口占用。安装 sing-box 官方二进制，选定并固定经过验证、支持 Tailscale system_interface 的稳定版本，允许显式升级。无需 Xray、Cloudflared、WARP 或 Docker。

使用 Go 实现 Linux CLI，使用静态网页生成 YAML 或 JSON 用户配置。由 CLI 生成最终的 sing-box JSON。具体分工见[技术选型与架构](ARCHITECTURE.md)。

## 入站协议

每个协议可独立启停，支持自定义监听地址、端口和用户列表。只为启用的协议生成入站。以下端口来自参考配置，可修改。

| 协议 | 示例端口 | 专有配置 |
| --- | --- | --- |
| VLESS Reality | 33447 | UUID、Vision、server_name、握手目标、Reality 密钥、short ID |
| VMess WebSocket | 2082 | UUID、WS 路径、TLS 开关 |
| Hysteria2 | 14992 | 密码、TLS、ALPN |
| TUIC | 50046 | UUID、密码、拥塞控制、TLS、ALPN |
| AnyTLS | 63067 | 密码、TLS |

首次部署自动生成缺失的 UUID、密码、Reality 密钥和 short ID。保存并复用生成结果，重复配置时保持客户端凭据有效。

## 单一 Tailscale 出口

1. 创建一个原生 Tailscale endpoint。用户填写 auth_key、hostname 和 exit_node。首次注册需要认证，已有有效状态时复用独立的 state_directory。要求明确指定可用的出口节点。
2. 支持设置 tag、exit_node_allow_lan_access、accept_routes、advertise_routes、ephemeral 和系统接口参数。默认创建 tailscale-main，MTU 设为 1280。
3. 按参考方案创建 direct-via-tailscale 出站，使用 bind_interface 绑定该接口。所有启用的入站统一指向此出站，覆盖 TCP 和 UDP。禁止代理流量回落到 VPS 普通直连。
4. 区分代理请求的 DNS 和建立 Tailscale 连接所需的控制流量。说明 DNS 路径、路由规则顺序和未匹配流量的处理方式。保持宿主机 SSH 和管理网络可用。
5. 在目标 Linux 环境实测系统接口绑定与出口节点的行为。逐协议检查实际公网出口、DNS 路径及断开出口后的行为。若绑定方案无法保证指定出口，先报告原因和替代方案。接口存在或配置检查通过均不足以证明流量走对了出口。

## 用户配置示例

以下 YAML 用于说明字段，安装前需替换占位符。JSON 使用相同的数据结构。

```yaml
schema_version: 1
sing_box_version: "<经测试的固定版本>"
server:
  listen: "::"
  enable_ipv6: true
tls:
  mode: self_signed
  server_name: example.com
tailscale:
  tag: tailscale-main
  auth_key: "<首次注册时填写>"
  state_directory: /var/lib/sing-box/tailscale
  hostname: singbox-node
  exit_node: "<出口节点名称或 Tailscale IP>"
  exit_node_allow_lan_access: false
  accept_routes: false
  advertise_routes: []
  ephemeral: false
  system_interface: true
  system_interface_name: tailscale-main
  system_interface_mtu: 1280
protocols:
  vless_reality: { enabled: true, listen_port: 33447 }
  vmess_ws: { enabled: true, listen_port: 2082 }
  hysteria2: { enabled: true, listen_port: 14992 }
  tuic: { enabled: true, listen_port: 50046 }
  anytls: { enabled: true, listen_port: 63067 }
```

## 密钥与证书

- auth_key、UUID、密码、Reality 私钥、short ID 和 TLS 私钥统一允许写入配置文件。无需额外的 secrets 服务、环境变量或密钥管理流程。
- 默认配置目录权限 700，配置及私钥文件权限 600。确保服务用户能读取所需文件。备份同样保护，日志和默认配置摘要隐藏敏感值。真实配置不提交 Git。
- 自动生成自签名证书，支持自定义服务器名称，输出有效期和 SHA-256 指纹，提供客户端信任证书的说明。可按需将证书和私钥导出为 PEM 文件，未经确认不覆盖已有证书。Reality 单独生成密钥。ACME 留待后续。

## CLI 与可靠性

| 命令 | 要求 |
| --- | --- |
| install、update | 安装或升级内核，管理服务用户、目录和 systemd 单元 |
| configure、validate | 加载配置、检查字段与路由覆盖、生成候选 JSON，执行 sing-box check |
| start、stop、restart、status | 管理服务，分别报告进程、接口和出口验证状态 |
| show-config | 默认输出脱敏配置、协议端口和路由摘要 |
| backup、rollback | 备份配置和证书，恢复上一个可用版本 |
| uninstall | 明确列出将移除的项目，确认后只删除本工具管理的内容 |

修改前备份。校验失败保留现有配置，切换后启动失败自动回滚。重复执行不重复创建服务或注册节点。部署完成后提供客户端连接参数的获取方式、配置位置、证书指纹与排错命令。

## 测试与交付

覆盖单个、部分及全部协议，首次注册缺少认证、端口冲突、证书生成、无效 JSON、接口缺失、出口离线、服务启动失败、重复配置、回滚、文件权限和日志脱敏。区分自动化测试与需要真实出口节点的集成测试。

第一步先提交架构、目录、配置 schema、单出口路由、参考 JSON 的修正点、MVP 范围与实现顺序。之后分阶段交付 CLI、网页、配置生成器、部署与运维功能、测试和 README。
