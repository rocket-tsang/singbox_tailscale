# Your first SBTS configuration

[简体中文](GUIDELINE.md) · **English** · [Command reference](CLI.en.md)

This exercise creates a `config.yaml` with only VLESS Reality enabled. The web interface is in Chinese. Match the labels below to the screenshots. You can stop after step 4 without deploying anything.

**Phone → entry server running sing-box → Tailscale exit node → Internet**

The phone connects to the **entry** server’s public IP or domain. The **exit** is a device approved to provide internet access on your Tailscale network. Use the fictional values below for practice. Deployment requires a real exit and an Auth Key for the entry server to join the same network.

## 1. Open the page offline

Download `config-web.html` from [Releases](https://github.com/rocket-tsang/singbox_tailscale/releases) and open it in a browser. If unavailable, [build it locally](../README.en.md#build) and open `config-web/dist/index.html`.

On desktop, edit on the left and preview on the right. On a narrow screen, scroll down to the preview. To resume work on an existing SBTS v1 file, select **导入配置** (Import) at the top right.

![Default view with all five protocols enabled](images/web-overview.png)

## 2. Configure the Tailscale exit

| Field | Practice value | For deployment |
| --- | --- | --- |
| 节点主机名 (Hostname) | `singbox-node` | Name of the entry server on Tailscale. The default is fine. |
| 出口节点 (Exit node) | `home-exit` | Approved exit device name or Tailscale IP |
| Auth Key | `tskey-auth-demo-only` | Registration key for the entry server. The example cannot sign in. |

![Exit settings with a masked Auth Key](images/web-exit.png)

Leave **高级与服务设置** (Advanced and service settings) collapsed for practice. Before deployment, check the listen address, interface name and ports.

## 3. Keep one inbound

1. Keep **VLESS Reality** on port `33447`.
2. Switch the other four rows off. Confirm **已启用 1 / 5** (1 of 5 enabled).
3. Expand the arrow beside the port to see optional fields. Leave them blank for this exercise. The CLI supplies missing credentials during generation.
4. Leave **在线订阅** (Online subscriptions) off. For automatic refresh, see [Subscriptions](../README.en.md#subscriptions).

<img src="images/web-protocol.png" width="620" alt="VLESS Reality expanded with four other inbounds disabled">

If your client needs a different protocol, use the [protocol table](../README.en.md#protocols). Keep at least one active and assign distinct ports.

## 4. Review and download

Select **YAML** under **实时预览** (Live preview). Check that `exit_node` is `home-exit` and `protocols` contains only `vless_reality` on port `33447`. **路由摘要** (Route summary) should show one inbound and the intended exit. The page does not sign in or test connectivity.

<img src="images/web-preview.png" width="480" alt="Masked YAML preview and intended home-exit route">

Select **下载 YAML** (Download YAML) at the top and locate `config.yaml` in Downloads. JSON produces the equivalent `config.json`.

**Downloads and 复制完整配置 (Copy full configuration) contain plaintext keys.** Keep them out of repositories and chat. Only the theme persists, so download before refreshing.

## 5. Decide what to do next

Run the following in Downloads with SBTS on PATH. For a Windows executable in the current folder use `.\sbts.exe` in place of `sbts`. A successful check prints `SBTS v1 校验通过`.

```sh
sbts validate -c config.yaml
```

The exported file is input for SBTS. Replace practice values before [generating server JSON](CLI.en.md#offline-generation-and-client-files) or following the [Linux quick start](../README.en.md#quick-start). Installation starts the service. Run `sudo sbts qr 1` on the server to scan this example. If prompted, enter the entry address reachable from your phone. Keep the code private.

## Troubleshooting

| Symptom | Action |
| --- | --- |
| No download | Check the top message and highlighted fields. Fill in the exit and Auth Key and check enabled ports. |
| Import rejected | Choose an SBTS v1 file up to 500,000 bytes. Server JSON and unknown fields are rejected. |
| Only one protocol after import | Disabled protocols are omitted on export. Enable any others you need and download again. |
| Validation passes but the phone cannot connect | Replace demo credentials, run `sudo sbts status` and check the entry host, TCP 33447, Tailscale login and exit approval. |
