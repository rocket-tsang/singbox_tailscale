# singbox-ts 技术选型与架构

SBTS 使用 Go 实现离线 CLI 和 Linux 部署程序，使用 Svelte、Vite 和 TypeScript 实现静态配置网页。两端通过 SBTS v1 用户配置交换数据。网页无需后端，VPS 可选运行独立的在线订阅服务。

## 技术选型

| 模块 | 实现 | 用途 |
| --- | --- | --- |
| Linux CLI | Go + Cobra | 编译为 amd64 和 arm64 单文件程序，组织子命令，管理文件、进程和 systemd |
| 配置加载 | Go 结构体、encoding/json、go.yaml.in/yaml/v3 | 统一解析两种格式，执行字段和跨字段校验 |
| 凭据和证书 | crypto/rand、crypto/x509、crypto/ecdh | Go 生成密码、UUID、自签名证书和 Reality X25519 密钥 |
| 配置网页 | Svelte + Vite + TypeScript | 管理动态表单、协议开关、预览和静态构建 |
| 浏览器校验与导出 | Zod、yaml、JSON.stringify | 同一份对象生成 YAML 和 JSON，避免手工拼接 |

目标机器无需预装 Node.js 或 Python。Vite 通过 vite-plugin-singlefile 将网页打包为可离线打开的单文件 HTML。

## 配置边界

```text
浏览器表单或导入文件
  → Zod 校验 → config.yaml 或 config.json
  → sbts install（Linux）
  → 校验并补全凭据、证书和默认值
  → 生成 sing-box.json
  → sing-box check → systemd 启动代理 → 检查进程状态
  → 可选启动订阅服务 → 回环鉴权及渲染检查
```

用户配置描述启用哪些协议、端口、认证、证书和默认出口。完整示例见[开发 Prompt](DEVELOPMENT-PROMPT.md#用户配置示例)。最终运行配置由 Go 统一生成，包含 inbounds、endpoints、outbounds 和 route。网页只展示预期映射，运行状态由 CLI 检查。

两端使用相同的 schema_version、字段名、默认值及测试样例。导出时省略禁用协议，CLI 将缺失的协议视为禁用。凭据留空时，CLI 优先复用已有值，首次部署再生成。用户可以将密钥直接保存在配置中。

## 网页功能

1. 基础设置包含内核版本、监听地址、IPv6、证书名称和输出格式。
2. Tailscale 表单突出 auth_key、hostname 和 exit_node。接口名、状态目录、MTU 及其他选项收在高级设置中。
3. 五个协议各用独立卡片。启用后展示端口、用户、凭据及专属字段，提供随机生成按钮。提示端口冲突和必填项缺失。
4. 路由摘要列出每个已启用协议到 direct-via-tailscale、tailscale-main 和所选出口节点的映射。
5. 支持导入、预览、复制、下载 YAML 或 JSON，以及恢复默认值。预览默认隐藏密钥，可切换显示。明确提示完整导出文件包含明文凭据。

解析和生成都在浏览器本地完成。页面不上传表单内容，不把凭据写入 localStorage。提供清空表单操作。

## 发布和部署边界

1. GitHub Actions 校验代码并交叉编译。正式标签触发发布，Release 中的安装脚本绑定对应 SBTS 版本，验证摘要后安装 CLI。详见[发布流程](RELEASE.md)。
2. `sbts install --dry-run` 读取环境和已有部署，检查接口、监听端口、文件归属与服务状态。正式安装持有部署锁，复查文件和服务状态，校验或安装固定版本的 sing-box。当前支持 Linux AMD64 和 ARM64 的 1.14.11，压缩包与程序各自使用预置 SHA256。
3. 部署程序基于旧运行 JSON 复用凭据，先对候选配置执行内核检查，再逐文件原子替换。配置未变且代理已运行时跳过重启。安装出错时尝试恢复本次替换的文件、开机启用状态与进程状态。已安装内核和生成的设备身份会保留。跨进程崩溃恢复、历史备份和手动回滚尚未实现。
4. systemd 分别管理 `sbts-sing-box.service` 和 `sbts-subscription.service`。订阅单元引用 `/usr/local/bin/sbts`，托管副本带管理标记。关闭订阅时停止并禁用该单元。服务运行期间每次请求重新读取配置，轮换 Token 不需要重启。

| 路径 | 职责 |
| --- | --- |
| `/opt/sbts/bin/sing-box` | 指向已校验的版本化内核 |
| `/etc/sbts/config.yaml` | 用户配置部署副本，含订阅 Token，权限 0600 |
| `/etc/sbts/sing-box.json` | 代理运行配置和订阅节点来源，权限 0600，订阅 Token 不写入此文件 |
| `/var/lib/sing-box/tailscale` | 默认设备状态目录，权限 0700，重复安装保留 |
| `/etc/systemd/system/` | 代理单元及可选的订阅单元 |

代理流量按配置绑定 Tailscale 接口。控制端域名使用本地 bootstrap 解析，避免启动时依赖尚未建立的隧道。进程状态和回环订阅检查均不能证明实际出口、断线行为或公网 HTTPS 可用。

## 订阅地址

订阅模式由 v1 配置中的监听地址和对外地址共同决定。回环监听可直接提供本机 HTTP，填写 domain 后对外生成 HTTPS 反向代理地址。公网直连显式指定 0.0.0.0 和 public_host，使用 tcp4 监听，客户端链接使用 public_host 和订阅端口。server 仍用于节点入口。安装健康检查只访问回环，避免将 Token 发往对外地址。

## 当前目录

```text
sing-box_ts/
├── .github/workflows/  # CI 与标签发布
├── scripts/            # 打包、CLI 安装与模拟安装测试
├── cmd/sbts/           # CLI 入口和子命令
├── docs/               # 使用手册、架构、需求与进度
├── deploy/             # 嵌入程序的订阅单元和反向代理示例
├── internal/
│   ├── config/          # 数据模型、加载、校验
│   ├── subscription/    # 节点解析、订阅渲染与 HTTP 服务
│   ├── core/            # 内核版本、下载、解包与校验
│   ├── deploy/          # 主机检查、候选配置、服务联动和失败恢复
│   └── systemd/         # 代理单元模板、状态检查、服务操作和日志
├── configs/example.yaml
├── config-web/         # 表单组件、Zod schema、导入导出和 CLI 联测
├── go.mod
└── README.md
```

## 待完成的工作

真实 VPS 安装和重启验收、出口与断线验证、历史备份及手动回滚见[开发进度](PROGRESS.md)。
