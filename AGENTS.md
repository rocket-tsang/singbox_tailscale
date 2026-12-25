# SBTS 仓库协作指南

本文件适用于整个仓库。默认使用中文撰写界面文案和项目文档，代码中的配置键沿用既有英文命名。

## 开始工作

1. 阅读 [README](README.md) 和 [PROGRESS](docs/PROGRESS.md)，再检查 `git status --short`。保留与当前任务无关的本地修改。
2. Web 位于 config-web，Go CLI 入口位于 cmd/sbts，配置模型与生成逻辑位于 internal/config。架构和开发需求文档包含未来规划。
3. CLI 支持离线生成与可选在线订阅。动态渲染位于 internal/subscription，管理命令位于 cmd/sbts/online.go。测试使用虚构凭据和临时回环端口，不连接真实 Tailscale 网络。

## 文件职责

| 文件 | 维护范围 |
| --- | --- |
| config-web/main.ts | 恢复主题偏好并挂载应用 |
| config-web/App.svelte | 表单、预览、导入导出、确认框和错误定位 |
| config-web/Toast.svelte | 通知类型、动画、计时、焦点和关闭行为 |
| config-web/model.ts | 默认值、协议字段、Zod 结构、业务校验、解析与序列化 |
| config-web/style.css | Tailwind 4 入口、组件样式、主题及响应式布局 |
| config-web/vite.config.js | Svelte、Tailwind 和单文件打包插件 |
| config-web/test.mjs | Node 内置测试运行器执行的配置模型用例 |

## 修改约定

- YAML 和 JSON 使用同一配置模型。新增字段时同步检查默认值、严格导入 schema、校验、表单、预览、导出和测试。改变 v1 兼容性时说明迁移方式。
- 协议名称、配置键、扩展字段及默认端口按索引对应。改动协议列表时逐项核对。保持禁用协议不导出、缺失协议导入后禁用的行为。
- 维持单一 Tailscale 出口。界面只展示预期路由，不把表单校验通过描述成已联网或出口可用。
- 保持静态离线运行。避免外部 CDN、远程字体及上传配置。仅保存主题偏好。示例与测试使用虚构凭据，检查新增敏感字段能否正确遮罩。
- 新增 Svelte 组件时检查 Tailwind 的 `@source` 扫描范围。通用输入框样式需排除隐藏控件。保留键盘操作、浅深主题及窄屏支持。
- 修改源文件后重新构建，勿直接编辑 dist。统一使用 pnpm 管理依赖，只维护 pnpm-lock.yaml。

## 验证与交付

Go 改动在仓库根目录执行 `go test ./...` 和 `go build -o dist/sbts ./cmd/sbts`。修改 v1 模型时同步检查前后端字段，并在安装前端依赖后运行 `node config-web/cli.test.mjs ./dist/sbts`。Windows 使用 .exe 后缀。可追加 sing-box 可执行文件路径做离线检查。

在 `config-web/` 下运行。首次安装依赖使用 `pnpm install --frozen-lockfile`，开发预览使用 `pnpm run dev`。

```sh
pnpm test
pnpm run build
```

模型变更补充正常、边界和失败用例。界面变更按 [PROGRESS 中的网页验收清单](docs/PROGRESS.md#下一轮网页验收) 检查相关操作。确认构建产物仍能离线打开。无法完成的验证在交付说明中标明。

功能或使用方式变化时更新 README。里程碑、测试结果和遗留问题更新到 PROGRESS。长远设计调整记录在 ARCHITECTURE。
