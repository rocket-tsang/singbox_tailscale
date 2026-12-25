# 第一次使用 SBTS 配置器

**简体中文** · [English](GUIDELINE.en.md) · [命令参考](CLI.md)

跟着下面的例子，你会得到一份只启用 VLESS Reality 的 `config.yaml`。完成第 4 步就可以关闭网页。需要部署时，再把这份文件交给 SBTS 命令行工具。

先分清两台设备各自做什么。假设你希望手机通过一台云服务器连接家里的出口设备，预期路径如下。

**手机 → 入口服务器（运行 sing-box）→ Tailscale 出口设备 → 互联网**

- **入口**是手机连接的服务器。它的公网 IP 或域名在生成客户端节点链接时使用。
- **出口**是已经在你的 Tailscale 网络中获准提供出口服务的设备。网页的「出口节点」填这台设备的名称或 Tailscale IP。

只想熟悉操作，可以照抄下文的虚构值。实际部署前，请确认出口已获准使用，并准备好供入口服务器加入同一 Tailscale 网络的 Auth Key。

## 1. 打开离线网页

从 [Releases](https://github.com/rocket-tsang/singbox_tailscale/releases) 的发布附件下载 `config-web.html`，双击用浏览器打开。如果还没有发布附件，按[源码构建说明](../README.md#从源码运行)执行 `pnpm run build`，打开 `config-web/dist/index.html`。

桌面上左边填表，右边看结果。手机窄屏下向下滚动查看预览。已有 SBTS v1 文件时，直接点右上角「导入配置」即可继续编辑。

![首次打开的配置器，顶部有导入和下载按钮，默认五种协议全部开启](images/web-overview.png)

## 2. 填写 Tailscale 出口

| 网页字段 | 练习值 | 实际使用时怎么填 |
| --- | --- | --- |
| 节点主机名 | `singbox-node` | 入口服务器加入 Tailscale 后显示的名称，可保留默认值 |
| 出口节点 | `home-exit` | 已获准使用的出口设备名称或 Tailscale IP |
| Auth Key | `tskey-auth-demo-only` | 供入口服务器注册的密钥，练习值无法登录 |

![填写后的出口面板，主机名为 singbox-node，出口为 home-exit，Auth Key 已遮罩](images/web-exit.png)

练习时保持「高级与服务设置」折叠即可。正式部署前展开检查监听地址、接口名和端口是否适合目标服务器。

## 3. 只保留一个入站协议

入站协议决定客户端怎样连接入口服务器。本例假设客户端支持 VLESS Reality。

1. 保留第一行 **VLESS Reality**，端口保持 `33447`。
2. 点击其余四行左侧的开关，直到右上角显示 **已启用 1 / 5**。
3. 点击端口右侧的箭头查看参数。首次练习可全部留空，生成服务端配置时由 CLI 补齐所需凭据。
4. 保持「在线订阅」关闭。需要客户端定时更新节点时，再看[在线订阅手册](ONLINE-SUBSCRIPTION.md)。

<img src="images/web-protocol.png" width="620" alt="仅启用 VLESS Reality，展开可选参数，其余四个协议关闭">

如果客户端只支持其他协议，按[协议与端口表](../README.md#协议与出口)改选。至少启用一种，各启用协议的端口不能重复。

## 4. 核对预览并下载

在「实时预览」选 **YAML**。检查 `exit_node` 是否为 `home-exit`，并确认 `protocols` 下只有 `vless_reality`，端口为 `33447`。下方「路由摘要」应显示 1 个入站，出口指向 `home-exit`。这里只展示预期路径，网页不会登录 Tailscale 或测试连通性。

<img src="images/web-preview.png" width="480" alt="YAML 预览中 Auth Key 已遮罩，底部路由摘要指向 home-exit">

回到页面顶部，点 **下载 YAML**，在浏览器下载目录找到 `config.yaml`。如果选择 JSON，得到的是同一份 SBTS 用户配置 `config.json`。

**预览中的圆点只用于遮罩。下载文件和「复制完整配置」都含明文密钥。** 请私下保存，避免提交到仓库或发到群聊。网页仅记住主题，刷新前先下载保存。

## 5. 选择下一步

**只想检查文件**时，在装有 SBTS 的电脑上打开下载目录的终端，运行以下命令。看到 `SBTS v1 校验通过` 即完成练习。Windows 下如果程序也在当前目录，把 `sbts` 换成 `.\sbts.exe`。

```sh
sbts validate -c config.yaml
```

**要生成服务端文件**时，先换成真实配置，再按 [CLI 使用说明](CLI.md#使用-cli) 生成 `sing-box.json`。网页导出的 YAML 和 JSON 都由 SBTS 读取，不能直接当作 sing-box 运行配置或手机订阅。

**要在 Linux 上运行**时，先[安装 SBTS](CLI.md#linux-安装-sbts)，再按[部署说明](CLI.md#linux-部署预演与服务安装)用真实配置执行预演。正式安装会启动服务。安装成功后，在服务器终端运行 `sudo sbts qr 1` 获取本例的二维码。提示输入地址时，填写手机可访问的入口服务器 IP 或域名。二维码包含凭据，请勿公开。

## 常见问题

| 遇到的情况 | 处理方法 |
| --- | --- |
| 点击下载没有文件 | 查看顶部提示和标红的字段。先补齐出口和 Auth Key，再检查是否至少启用一个协议、端口是否重复。 |
| 导入时提示格式错误 | 选网页导出的 SBTS v1 文件，大小不超过 500,000 字节。检查是否选成了服务端 JSON，或添加了未知字段。 |
| 再次导入后只有一个协议开启 | 导出会省略已关闭的协议。需要增加协议时重新打开对应开关，再下载保存。 |
| 校验通过，手机仍连不上 | 练习密钥无法登录。使用真实配置后，先在服务器执行 `sudo sbts status`，再检查入口地址、TCP 33447 的可达性及 Tailscale 登录和出口授权状态。 |
