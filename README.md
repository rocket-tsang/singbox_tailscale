# SBTS · sing-box × Tailscale

SBTS 是一个在浏览器本地运行的配置生成器。填写一个 Tailscale 出口节点，选择入站协议，即可预览、复制或下载 YAML 和 JSON 用户配置。

**当前版本只提供 Web 配置器。** 导出的文件使用 SBTS v1 格式，不能直接交给 sing-box 运行。将用户配置转换为运行配置、生成证书和部署 Linux 服务的 Go CLI 尚未实现。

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
