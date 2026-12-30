# SBTS 开发进度

## Mihomo 订阅策略组

- 离线导出和在线订阅均在 SBTS 下新增自动选择和负载均衡，保留原节点顺序及默认选择。
- 已覆盖单节点和多节点配置，`go test ./...` 和 Windows CLI 构建通过。尚未使用 Mihomo 内核实测策略切换。

## 中英文使用文档

- 重排[中文首页](../README.md)与[英文首页](../README.en.md)，增加快速部署、命令速查和目录说明。补齐 [CLI 中文手册](CLI.md)、[英文手册](CLI.en.md)和[英文图文指南](GUIDELINE.en.md)。
- 已检查本地链接、章节锚点和表格列数。对照 Windows CLI 帮助核对两版命令覆盖，使用虚构样例验证校验、生成服务端 JSON、输出链接和导出本地订阅。
- 本次仅修改文档，未执行 Linux 实机安装、卸载或真实 Tailscale 联网验收。

## Web 图文上手指南

- 新增[图文指南](GUIDELINE.md)及四张离线页面截图。前端 3 项测试和单文件构建通过。在 Chrome 中用虚构信息填写出口，仅保留 VLESS Reality，下载的 YAML 通过 Windows 版 `sbts validate`。未连接真实网络进行部署验收。

## 节点快捷查询

- Linux 交互安装成功后显示链接。新增 `node` 和 `qr`，支持固定编号和协议名。首次使用可确认网卡候选地址或手动指定，保存至独立的 server.conf。非交互安装不输出凭据。
- 已通过 `go test ./...`、Windows 和 Linux amd64 的 `go vet ./...`、Windows 构建及 Linux amd64、arm64 交叉构建。新增测试覆盖五协议输出、二维码、禁用和无效选择、地址输入及非交互安装输出。
- 待在 Linux VPS 验收 SSH 交互、入口文件保存与卸载清理、手机扫码导入。未连接真实 Tailscale 网络。

## Linux 卸载

- 增加 `uninstall`、`--dry-run` 和 `--purge`，按模式输入确认词。普通卸载记录配置摘要，重装时校验并复用凭据。彻底卸载逐项检查本地设备状态文件，不递归删除未知内容。
- Windows 全量 Go 测试、CLI 构建和帮助检查通过。测试覆盖确认取消、服务停止失败、双单元移除、重装凭据复用和配置变化拒绝。仍需在 Linux systemd 环境验证实际卸载、设备状态文件兼容性与重装。

## 订阅访问模式

- Web 可选择本机、直接公网 IPv4 或 HTTPS 域名反向代理。v1 新增可选 public_host。直接公网模式使用 tcp4，链接与本机健康检查分别使用对外 IPv4 和回环地址。保留旧回环配置及 Token 遮罩。
- 通过 pnpm 测试及构建、Windows Go 全量测试与构建、YAML / JSON 三模式 CLI 链接联测、回环 HTTP 与 Token 轮换、Linux AMD64 和 ARM64 交叉编译及 Linux go vet。Chrome 离线检查覆盖 390 和 1280 像素宽度、浅深主题切换、模式选择和字段清理。
- 未开放公网测试端口。真实 VPS 公网监听、同端口切换服务、外网访问、反向代理与客户端刷新仍待验收。

## 4.3.5 在线订阅联动与部署测试

- `sbts install` 根据 subscription.enabled 管理独立订阅单元，启用时验证本机鉴权和渲染，关闭时停止并取消开机启动。重复安装可复用最新 Token，拒绝手动单元和过期 Token 覆盖。失败时尝试恢复两个服务原有状态及部署文件。
- Windows 本地通过 Go 全量测试、CLI 构建和前后端联测。使用 sing-box 1.14.11 离线检查候选 JSON，并校验两个 Linux 官方压缩包。Linux AMD64、ARM64 构建、测试交叉编译与 Linux 目标 go vet 通过。
- 测试使用临时目录、虚构配置、模拟 systemd 和真实回环 HTTP，覆盖 YAML / JSON、端口切换、启停、轮换、重复部署及启动和健康检查失败恢复。另用实际构建的 CLI 启动订阅，验证四种 URL、轮换和旧链接失效。CI 新增构建后的 CLI 联测，Linux 测试在存在 systemd-analyze 时对临时单元做离线语法检查。
- 本机没有运行中的 Linux 测试环境。Linux 单元检查、真实 VPS 预演与正式安装、开机启动、Tailscale 网络、域名 HTTPS 和客户端定时刷新尚待验收。联动部署操作见[订阅手册](ONLINE-SUBSCRIPTION.md#与代理一起部署)。

## 4.3.3 运行配置与 4.3.4 systemd

- 正式安装扩展到候选配置生成、凭据复用、内核检查、逐文件原子写入、启用并启动专用代理服务。预演保留只读行为。已有托管服务配置不变时跳过重启，失败时尝试恢复本次替换的文件和服务状态。
- 新增 check、status、start、stop、restart、enable、disable 和 logs。订阅服务联动在 4.3.5 中加入。
- Windows 本地通过 Go 测试与构建，使用 sing-box 1.14.11 离线检查候选配置和前后端联测。模拟服务覆盖首次安装、重复部署、配置变更、拒绝并发覆盖、校验失败与重启恢复。Linux AMD64、ARM64 构建及 Linux 目标 go vet 通过。
- 本机未执行 Linux 专属测试、真实 systemd 启停或 Tailscale 注册。真实 VPS 仍需验证首次部署、服务快速退出、重启恢复、日志、开机启动和设备身份保持。服务状态不代表网络验收通过。

## 4.3.1 部署预演与 4.3.2 内核安装

- 新增 `sbts install -c config.yaml --dry-run`。检查平台、权限、systemd 环境、TUN、接口、已有部署、TCP 和 UDP 监听。预演不下载、不写入。
- 4.3.2 实现固定版本 1.14.11 的内核安装。支持 AMD64 和 ARM64，使用官方压缩包和可执行文件双重摘要、部署锁、临时目录、版本与构建标签自检以及版本化文件和软链接。后续版本的正式安装还会启动服务。
- Windows 本地通过 `go test ./...`、CLI 构建、样例校验、YAML / JSON 及订阅联测。通过模拟 HTTP、回环端口测试，并将 `SBTS_TEST_ARCHIVES` 指向包含两个官方压缩包的目录，验证了实际解包和摘要。Linux AMD64、ARM64 交叉编译、AMD64 测试编译及 Linux 目标 go vet 通过。
- Linux 专属的模拟安装、复用、失败清理和预演测试已加入 Go 测试集，本机未运行。真实 VPS 的权限、设备、下载、内核自检及重复安装待验收。

## 4.1 自动构建与 4.2 Linux 安装

- 新增分支与 PR 检查、正式标签发布工作流、三平台打包、离线网页和 SHA256 清单。新增 `sbts version` 和 `sbts --version`。详见[发布说明](RELEASE.md)。
- 安装脚本支持 Linux AMD64、ARM64、指定版本与自定义目录。发布脚本固定下载版本，安装前检查摘要与程序版本。
- Windows 本地通过 Go 测试和构建、前端 3 项测试与单文件构建、CLI 联测。Git Bash 试打包 v0.0.0，五份附件通过 SHA256 校验，Windows 程序正确显示构建信息。模拟安装覆盖重复执行、升级、错误架构、无效版本参数、版本不符、文件损坏和清单缺失条目。
- 工作流 YAML 已解析。ShellCheck、GitHub 托管运行、公开附件下载及真实 Linux 安装仍待验证。后续部署任务针对 sing-box 内核与服务。

## 在线订阅第二阶段

- Web 新增可选 subscription 面板，默认关闭，导出时支持 Token 遮罩预览。Go 校验兼容旧 v1 配置。
- 已接入本机 HTTP 动态订阅、格式自动识别、Token 生成与轮换、链接查询和 systemd 管理命令。部署示例位于 [deploy](../deploy/)，详见[在线订阅手册](ONLINE-SUBSCRIPTION.md)。
- Go 测试覆盖拒绝无效 Token、格式选择、服务端配置更新和损坏文件处理。Windows 环境尚未验证 Linux systemd、实际域名 HTTPS 和客户端定时刷新。

## 本地订阅第一阶段

- 已实现 nodes、nodes --qr 和 subscription generate。入口地址由 --server 提供，可用 --name 添加前缀。支持五协议链接、PNG、Base64、Mihomo、sing-box 和公开证书导出。
- 虚构五节点客户端配置通过 sing-box 1.14.11 check。Mihomo 和 sing-box Windows 已使用完整客户端配置完成五协议联网测试，单独扫码导入仍待验证。

## CLI 第一阶段

- 已实现 validate、generate、五协议入站、单 Tailscale endpoint、接口绑定、DNS、随机凭据、Reality 密钥、自签证书和同路径凭据复用。
- Go 测试通过。Windows amd64 和 Linux amd64、arm64 编译成功。通过网页模型导出的两种格式在 Windows 上完成 CLI 转换，均通过 sing-box 1.14.11 check。
- Linux 实测发现控制端 DNS 依赖未就绪隧道。服务器给 Tailscale 单独指定本地 bootstrap 后成功登录。恢复可用中继后，两种客户端的五种协议共 20 次 HTTPS 请求全部通过，出口一致。Go 生成器已同步该 DNS 方案。独立 UDP 转发、DNS 抓包和断线回落测试仍待完成。

## 已实现

| 范围 | 当前行为 |
| --- | --- |
| 页面布局 | 桌面全宽双栏，表单和预览独立滚动，窄屏单栏。顶部提供导入和主题切换，隐藏原生文件选择框 |
| 主题 | 默认深色，可切换浅色。仅持久化主题偏好 |
| 配置 | SBTS v1、单个 Tailscale endpoint、五种入站协议、端口和协议参数、部分凭据随机生成 |
| 输入输出 | YAML / JSON 导入、实时预览、显示或隐藏密钥、复制、下载、重置 |
| 校验反馈 | 必填项、监听 IP、接口名、MTU、协议选择和端口检查。提交失败定位首个错误并标红相关字段 |
| 消息交互 | 自定义顶部 Toast，成功 2 秒、警告 3 秒、错误 5 秒。悬停或聚焦暂停，可关闭，新消息替换旧消息 |
| 确认操作 | 重置前确认，导入覆盖非默认配置前确认。取消时保留原值 |
| 交付 | Vite 生成可离线打开的单文件 HTML，默认输出至 config-web/dist/index.html |

## 本次验证

- [x] `pnpm test` 通过 3 项测试，包括字段定位与端口冲突、YAML 往返和 JSON 往返。往返用例也检查了 Auth Key 遮罩和非法输入拒绝。
- [x] `pnpm run build` 生产构建通过，生成约 279 KB 的单文件 HTML。本次使用独立输出目录，保留原有 dist 文件。
- [ ] 已检查桌面深色页面和单协议 YAML 下载。窄屏、主题切换、错误反馈及导入交互仍待完整验收。

## 下一轮网页验收

1. 离线打开构建文件，在桌面和手机宽度检查顶栏、双栏滚动、主题切换和刷新后的偏好。
2. 留空出口节点并尝试下载，检查顶部错误消息、焦点和红框。再输入重复端口，确认两处均标红，修正后提示解除。
3. 用虚构凭据测试悬停暂停、手动关闭、连续触发和复制权限被拒绝时的提示。
4. 分别导出两种格式并重新导入，检查禁用协议、敏感字段遮罩、覆盖与重置时的取消行为。

## 后续 Linux 部署阶段

- 约定 CLI 如何处理空凭据、首次注册与已有 Tailscale 状态。当前网页始终要求 Auth Key。
- 验证单出口方案。分别检查 TCP、UDP、DNS 的实际路径和出口离线时是否发生直连回落，确认宿主机管理网络不受影响。
- 完成历史备份和手动回滚。

以上部署任务尚未实现。具体范围见[开发需求](DEVELOPMENT-PROMPT.md)，使用方法见 [README](../README.md)。
