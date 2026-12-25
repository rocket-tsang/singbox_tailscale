# singbox-ts 技术选型与架构

建议用 Go 开发 Linux 部署程序，用 Svelte、Vite 和 TypeScript 开发静态配置网页。两端通过带版本号的用户配置文件交换数据。第一阶段无需 Web 后端。

## 技术选型

| 模块 | 建议 | 用途 |
| --- | --- | --- |
| Linux CLI | Go + Cobra | 编译为 amd64 和 arm64 单文件程序，组织子命令，管理文件、进程和 systemd |
| 配置加载 | Go 结构体、encoding/json、YAML 解析库 | 统一解析两种格式，执行字段和跨字段校验。按需引入 Viper |
| 凭据和证书 | crypto/rand、crypto/x509、google/uuid | 生成密码、证书和 UUID，Reality 密钥由匹配版本的 sing-box 生成 |
| 配置网页 | Svelte + Vite + TypeScript | 管理动态表单、协议开关、预览和静态构建 |
| 浏览器校验与导出 | Zod、yaml、JSON.stringify | 同一份对象生成 YAML 和 JSON，避免手工拼接 |

Go CLI 在服务器上运行，目标机器无需预装 Node.js 或 Python。Node.js 仅用于前端开发和构建。网页可部署到 GitHub Pages，也可在本地通过静态服务器打开。若希望双击 HTML 离线运行，需额外配置单文件打包并测试。

## 配置边界

```text
浏览器表单或导入文件
  → Zod 校验 → config.yaml 或 config.json
  → Linux 上的 singbox-ts CLI
  → 校验并补全凭据、证书和默认值
  → 生成 sing-box.json
  → sing-box check → systemd 启动 → 实测出口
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

## 建议目录

```text
sing-box_ts/
├── cmd/sbts/main.go
├── docs/               # 使用手册、架构、需求与进度
├── deploy/             # 订阅服务与反向代理示例
├── internal/
│   ├── config/          # 数据模型、加载、校验
│   ├── subscription/    # 节点解析、订阅渲染与 HTTP 服务
│   ├── deploy/          # 安装、证书、文件权限和 systemd
│   └── backup/          # 备份与回滚
├── configs/example.yaml
├── tests/fixtures/      # 前后端共享的脱敏样例
├── config-web/             # 表单组件、Zod schema 和导入导出
├── go.mod
└── README.md
```

## 建议实现顺序

1. 确定配置 schema 和脱敏样例，用最小配置验证单个 Tailscale 出口的 TCP、UDP、DNS 和断线行为。
2. 实现 Go 配置加载、凭据复用、自签名证书、五种协议和最终 JSON 生成，接入 sing-box check。
3. 实现网页表单与导入导出。用共享样例验证 YAML 和 JSON 经 CLI 解析后结果一致。
4. 完成 Linux 安装、systemd 管理、备份回滚、客户端参数输出和端到端测试。
