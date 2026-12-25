# SBTS 开发进度

记录日期为 2026-12-25。当前里程碑为 SBTS 自动发布与 Linux CLI 安装。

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
- [ ] 尚未进行浏览器交互和视觉验收。自动化覆盖范围限于配置模型。

## 下一轮网页验收

1. 离线打开构建文件，在桌面和手机宽度检查顶栏、双栏滚动、主题切换和刷新后的偏好。
2. 留空出口节点并尝试下载，检查顶部错误消息、焦点和红框。再输入重复端口，确认两处均标红，修正后提示解除。
3. 用虚构凭据测试悬停暂停、手动关闭、连续触发和复制权限被拒绝时的提示。
4. 分别导出两种格式并重新导入，检查禁用协议、敏感字段遮罩、覆盖与重置时的取消行为。

## 后续 Linux 部署阶段

- 固定并验证 sing-box 版本，约定 CLI 如何处理空凭据、首次注册与已有 Tailscale 状态。当前网页始终要求 Auth Key。
- 验证单出口方案。分别检查 TCP、UDP、DNS 的实际路径和出口离线时是否发生直连回落，确认宿主机管理网络不受影响。
- 实现安装、自动调用 sing-box check、systemd 服务管理、备份和回滚。

以上部署任务尚未实现。具体范围见[开发需求](DEVELOPMENT-PROMPT.md)，使用方法见 [README](../README.md)。
