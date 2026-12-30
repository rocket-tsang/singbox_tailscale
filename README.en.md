# SBTS · sing-box × Tailscale

[简体中文](README.md) · **English**

Choose inbound protocols and one Tailscale exit node in an offline form. Use the SBTS CLI to generate a sing-box configuration or deploy it on a Linux entry server.

`SBTS v1` · `sing-box 1.14.11` · `Linux AMD64 / ARM64` · `Offline Web`

[✨ Features](#features) · [🏗️ How it works](#how-it-works) · [🚀 Quick start](#quick-start) · [🛠️ Commands](#commands) · [📡 Subscriptions](#subscriptions) · [💻 Build](#build) · [📚 CLI reference](docs/CLI.en.md)

<a name="features"></a>

## ✨ Features

- **Offline editing** — Import, validate and export SBTS v1 YAML or JSON locally. Only the theme preference persists.
- **Linux deployment** — Preview installation and manage the proxy and optional subscription service with systemd.
- **Client setup** — Export links, QR codes, Mihomo profiles and sing-box client configurations.

<a name="how-it-works"></a>

## 🏗️ How it works

![Browser to local proxy, entry VPS, Tailscale exit node and website, with the response following the reverse path](docs/images/request-response.svg)

The client connects to the **entry VPS**. Its sing-box instance forwards traffic through Tailscale to the **exit node**. With this route active, websites see the exit node’s public IP. Verify login, egress IP and disconnect behavior separately. The form only generates configuration.

<a name="protocols"></a>

## 📦 Protocols

| ID | Selector | Inbound | Default port | Optional settings |
| --- | --- | --- | --- | --- |
| 1 | `vless` | VLESS Reality | 33447/TCP | UUID, service name, handshake target, private key, Short ID |
| 2 | `vmess` | VMess WebSocket | 2082/TCP | UUID, WS path |
| 3 | `hysteria2` | Hysteria2 | 14992/UDP | Password |
| 4 | `tuic` | TUIC | 50046/UDP | UUID, password |
| 5 | `anytls` | AnyTLS | 63067/TCP | Password |

All five start enabled. Keep at least one and use distinct ports. Disabled protocols are omitted on export and missing protocols stay disabled on import. IDs are fixed.

<a name="quick-start"></a>

## 🚀 Quick start

### 1. Export a configuration

Open `config-web.html` from [Releases](https://github.com/rocket-tsang/singbox_tailscale/releases) in a browser or [build from source](#build) if assets are unavailable. For a local exercise, use the fictional values in the [illustrated guide](docs/GUIDELINE.en.md).

Enter the entry hostname, approved exit node name or Tailscale IP, and an Auth Key to register the entry. Select a supported protocol, check the listen address and download `config.yaml`. **The preview masks secrets. Copies and downloads contain plaintext credentials.**

### 2. Install the CLI

Use a Linux AMD64 or ARM64 VPS with root access, systemd, TUN, `CAP_NET_ADMIN` and HTTPS downloads. The release script needs Bash, curl, awk and GNU coreutils. Review the downloaded script before running it. This step installs only the CLI.

```bash
curl -fsSL --proto '=https' https://github.com/rocket-tsang/singbox_tailscale/releases/latest/download/install.sh -o install.sh
```

```bash
sudo bash install.sh
sbts version
```

### 3. Transfer and preview

Securely transfer the real configuration to `/root/config.yaml` on the VPS. Run these commands there. Preflight briefly probes ports without downloading or writing files.

```bash
sudo chmod 600 /root/config.yaml
sudo sbts validate -c /root/config.yaml
sudo sbts install -c /root/config.yaml --dry-run
```

### 4. Deploy and check

After successful preflight, replace `entry.example.org` with the entry hostname or IP reachable by clients. **Installation sets up sing-box 1.14.11, enables and starts the service, and may register a Tailscale device.**

```bash
sudo sbts install -c /root/config.yaml --server entry.example.org
sudo sbts check
sudo sbts status
```

### 5. Connect a client

Copy a link from `sudo sbts node` or scan a code from `sudo sbts qr` with a compatible client. Use `sudo sbts qr 1` for VLESS Reality alone. Keep terminal screenshots private. Check the actual exit IP after connecting.

<a name="interface"></a>

## 📸 Interface

[![Offline form with live preview in Chinese](docs/images/web-overview.png)](docs/GUIDELINE.en.md)

<a name="commands"></a>

## 🛠️ Commands

[Full command and option tables](docs/CLI.en.md) · For a local Windows executable use `.\sbts.exe`. Commands with `sudo` target Linux deployments.

| Command | Purpose |
| --- | --- |
| `sbts validate -c config.yaml` | Validate user input |
| `sbts generate -c config.yaml -o sing-box.json` | Generate server JSON offline |
| `sudo sbts status` | Inspect service and boot state |
| `sudo sbts logs -n 50` | Read the last 50 log lines |
| `sudo sbts restart` | Restart the proxy |
| `sudo sbts qr anytls` | Show the AnyTLS link and QR code |
| `sudo sbts uninstall --dry-run` | Preview removal |

<a name="subscriptions"></a>

## 📡 Subscriptions

After importing `mihomo.yaml` or refreshing `/mihomo`, open `SBTS` to pick a node manually (the first is the default), select **自动选择** for latency-based switching with a 50 ms tolerance, or select **负载均衡** for consistent hashing by destination. Both groups use a 300-second health check interval and probe `https://www.gstatic.com/generate_204` through the nodes.

**Local export** — Run beside the server `sing-box.json`. Substitute your entry host and choose a new directory. Keep the exported client JSON separate from the server file of the same name.

```sh
sbts subscription generate --server entry.example.org -o subscriptions
```

**Online refresh** — Enable online subscriptions in the form, enter the entry host and redeploy. Check `sudo sbts subscription status` and obtain URLs with `sudo sbts subscription urls`. Import the matching `/mihomo`, `/singbox` or `/base64` URL.

The default listener is `127.0.0.1:18080`. Public IPv4 mode sends tokens and node credentials over plaintext HTTP. For public access, use HTTPS domain mode with a reverse proxy.

<a name="files-and-directories"></a>

## 📂 Files and directories

| Linux default path | Contents |
| --- | --- |
| `/usr/local/bin/sbts` | CLI |
| `/opt/sbts/bin/sing-box` | Core symlink |
| `/etc/sbts/config.yaml` | User configuration |
| `/etc/sbts/sing-box.json` | Server runtime configuration |
| `/etc/sbts/server.conf` | Saved entry address |
| `/var/lib/sing-box/tailscale` | Device identity and state |
| `/etc/systemd/system/` | `sbts-sing-box.service` and optional `sbts-subscription.service` |

<a name="faq"></a>

## ❓ FAQ

| Question | Suggested action |
| --- | --- |
| How do I update settings? | Edit a copy outside the deployment directory. Repeat preflight and installation. |
| Service active but unreachable? | Check the entry host, TCP or UDP port, Tailscale login and exit approval. Follow `sudo sbts logs -f`. |
| How do I recover after standard removal? | Reinstall the CLI and run `sudo sbts install -c /etc/sbts/config.yaml` with unchanged retained files. Purging deletes local identity. |

<a name="build"></a>

## 💻 Build

From the repository root use Go 1.24+ for the CLI and Node.js 24 with pnpm for the offline page. Use `sbts.exe` as the Windows output name.

```sh
go test ./...
go build -o sbts ./cmd/sbts
cd config-web
pnpm install --frozen-lockfile
pnpm test
pnpm run build
```

Open `config-web/dist/index.html`. For development run `pnpm run dev` inside `config-web/`.

<a name="documentation"></a>

## 📚 Documentation

- [Illustrated guide](docs/GUIDELINE.en.md) · [CLI manual](docs/CLI.en.md) · [Fictional example for practice only](configs/example.yaml)
- In Chinese — [Online subscriptions](docs/ONLINE-SUBSCRIPTION.md) · [Progress](docs/PROGRESS.md) · [Architecture](docs/ARCHITECTURE.md) · [Releases](docs/RELEASE.md)
- In Chinese — [Requirements](docs/DEVELOPMENT-PROMPT.md) · [Contributing](AGENTS.md)

<a name="acknowledgments"></a>

## 🙏 Acknowledgments

Thanks to the maintainers of [sing-box](https://github.com/SagerNet/sing-box) and [Tailscale](https://github.com/tailscale/tailscale). The documentation layout draws on [sing-box-windows](https://github.com/xinggaoya/sing-box-windows#quick-start).
