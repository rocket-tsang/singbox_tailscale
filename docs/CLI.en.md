# SBTS command reference

[中文](CLI.md) · [English](CLI.en.md) · [Quick start](../README.en.md#quick-start)

Examples assume `sbts` is on PATH. On Windows use `.\sbts.exe` for a local executable. Commands with `sudo` target managed Linux deployments. Replace `entry.example.org` with a reachable entry host. Keep links, QR codes and exports private.

## Help and offline generation

| Example | Behavior |
| --- | --- |
| `sbts help install` / `sbts install -h` | Show command help. Also accepts --help. |
| `sbts version` | Show build and commit details. Use sbts -v or sbts --version for the short version. |
| `sbts completion bash` | Print a completion script for bash, zsh, fish or powershell. Add --no-descriptions to omit descriptions. |
| `sbts validate -c config.yaml` | Validate SBTS v1 YAML or JSON. Success prints “SBTS v1 校验通过”. |
| `sbts generate -c config.yaml -o sing-box.json` | Write server JSON with credentials to an existing parent directory. |

## Linux deployment and proxy service

| Example | Behavior |
| --- | --- |
| `sudo sbts install -c /root/config.yaml --dry-run` | Probe the environment and briefly bind ports without downloads or writes. |
| `sudo sbts install -c /root/config.yaml --server entry.example.org` | Deploy or update, save the entry host, enable at boot and start the service. |
| `sudo sbts check` | Check deployed JSON offline with sing-box. |
| `sudo sbts status` | Inspect the main process, service state, boot setting and restart count. |
| `sudo sbts start` | Start the proxy now. |
| `sudo sbts stop` | Stop the proxy and interrupt active connections. |
| `sudo sbts restart` | Restart the proxy to reload its runtime configuration. |
| `sudo sbts enable` | Enable at boot without starting the process. |
| `sudo sbts disable` | Disable at boot without stopping the process. |
| `sudo sbts logs -n 50` | Read the last 50 lines. Redact secrets before sharing. |
| `sudo sbts logs -f` | Follow new entries until Ctrl+C. |

## Nodes and local subscriptions

| Example | Behavior |
| --- | --- |
| `sudo sbts node` | List enabled links, one per line when redirected. |
| `sudo sbts node 1` | Print only the VLESS Reality link. |
| `sudo sbts qr` | Print all links and terminal QR codes. |
| `sudo sbts qr 4` | Select TUIC by its fixed number. |
| `sudo sbts qr anytls` | Select AnyTLS by name. |
| `sbts nodes --server entry.example.org --qr` | Read server JSON in the current directory. Omit --qr for links only. |
| `sbts subscription generate --server entry.example.org --name HK -o subscriptions` | Export client files to a new directory. Existing directories are rejected. |

## Online subscriptions

| Example | Behavior |
| --- | --- |
| `sbts subscription serve -c config.yaml --source sing-box.json` | Run the HTTP server in the foreground. The first run may write a generated token back to the input. |
| `sbts subscription urls -c config.yaml` | Print local test URLs in another terminal. |
| `sudo sbts subscription urls` | Print all four deployed URLs with the token. |
| `sudo sbts subscription token-reset` | Rotate the token and revoke old URLs immediately. Run urls again and update clients. |
| `sudo sbts subscription start` | Start the subscription service. |
| `sudo sbts subscription stop` | Stop subscription refreshes. |
| `sudo sbts subscription restart` | Restart the subscription service. |
| `sudo sbts subscription status` | Check whether the subscription unit is active. |

## Linux removal

| Example | Behavior |
| --- | --- |
| `sudo sbts uninstall --dry-run` | Preview standard removal. |
| `sudo sbts uninstall --purge --dry-run` | Preview removal including local state. |
| `sudo sbts uninstall` | Type uninstall to confirm. Retain configuration and identity. |
| `sudo sbts uninstall --purge` | Type purge to permanently delete managed configuration and local identity. |

## Options and defaults

| Option | Commands | Default and behavior |
| --- | --- | --- |
| `-c, --config` | `validate`, `generate`, `install` | `config.yaml`, SBTS v1 input |
| `-c, --config` | `nodes`, `subscription generate` | `sing-box.json`, server configuration |
| `-c, --config` | `node`, `qr` | `/etc/sbts/sing-box.json` |
| `-c, --config` | `subscription serve / urls / token-reset` | `/etc/sbts/config.yaml` |
| `-o, --output` | `generate` / `subscription generate` | `sing-box.json` / `subscriptions` |
| `--server` | `nodes`, `subscription generate` | Required entry hostname or IP without port |
| `--server` | `install` / `node` / `qr` | Optional. Installation saves it, queries override it once. |
| `--name` | `nodes`, `subscription generate` | Optional node name prefix, empty by default |
| `--source` | `subscription serve` | `sing-box.json` next to the user configuration |
| `-n, --lines` / `-f, --follow` | `logs` | 100 lines, follow off |
| `--qr` / `--dry-run` / `--purge` | `nodes` / `install, uninstall` / `uninstall` | All off by default |

Systemd controls use fixed units. Omit `-c`. Both `node` and `qr` take one optional [protocol number or name](../README.en.md#protocols). Disabling a protocol leaves the other numbers unchanged.

## Deployment notes

Use the [Linux quick start](../README.en.md#quick-start) for prerequisites. Download the release script again to update. Each script targets a release. Use `sudo bash install.sh --version v1.0.0` with a published tag to pin a version. For a user install, run `bash install.sh --bin-dir "$HOME/.local/bin"` and check `"$HOME/.local/bin/sbts" version`. Managed subscriptions require the standard CLI path. The script checks SHA256, skips identical binaries and verifies the version before atomic replacement. The checksum list and binary share a source. Review the script and trust the source before running it.

- Preflight checks interface names, service files, runtime configuration and state paths. A successful port check only applies at that instant. Investigate conflicts before changing existing device state.
- `sing_box_version` defaults to the only accepted version, 1.14.11. Installation locks the directory, verifies archive and binary hashes, version and build tags, then links `/opt/sbts/bin/sing-box` to `sing-box-1.14.11` in that directory. Unexpected files or conflicting links stop installation.
- The installer checks candidate JSON before replacing each configuration file atomically (0600). The proxy unit runs as root, checks configuration before startup and retries failures with rate limiting. Use a dedicated state directory under `/var/lib/` (0700). Initial installation rejects existing state or partial deployments.
- Update from an external copy. Reinstallation with the same state path preserves device identity, unspecified credentials and valid matching certificates. A running deployment skips probes for its existing interface and unchanged ports. Unchanged runtime settings avoid a restart. Stopped or disabled services are started and enabled.
- Startup, enablement or subscription loopback failures trigger an attempt to restore files and service state. Installed binaries and device identities can remain. Check logs and ownership before cleanup.
- Interactive installation can print complete links. With no saved address, check the suggested local interface address (IPv4 preferred), enter a reachable host behind NAT or type `-` to skip. Noninteractive installation skips prompts and link display. Supply `--server` for custom JSON or unattended queries without a saved host. Widen narrow terminals before scanning.

## Offline generation and client files

Run `sbts generate -c config.yaml -o sing-box.json`, then optionally `sing-box check -c sing-box.json` with an installed core. Generation downloads nothing. Protect the JSON, including its private keys and embedded PEM. New Linux files use 0600. Explicit credentials win. Reusing the output path preserves remaining credentials and unexpired certificates with matching names. Changing paths or removing and reintroducing protocols may regenerate credentials.

Reality uses a separate X25519 key and defaults its handshake host to the certificate name. Check the actual target. VMess defaults to `/vmess` without TLS. The remaining three protocols share a one-year self-signed certificate. Logging defaults to timestamped `info`.

The endpoint resolves control hosts via local `bootstrap`. Regenerate older runtime JSON from unchanged v1 input. Inbounds and the final route use `direct-via-tailscale` bound to the Tailscale interface. Both `dns.final` and `route.default_domain_resolver` use `via-ts` to reach 1.1.1.1. Disabling IPv6 selects IPv4 resolution and `0.0.0.0` for wildcard listeners.

Use SBTS server JSON with one user and one inbound per enabled protocol. Keep exports outside version control.

| Export | Use |
| --- | --- |
| `nodes.txt`, `base64.txt` | Individual links or a Base64 bundle |
| `qrcode/*.png` | Scan with a compatible client |
| `mihomo.yaml` | Mihomo profile with SHA-256 certificate fingerprints |
| `sing-box.json` | Client profile with public certificates. Keep separate from server JSON. |
| `*.crt` | Public certificates for clients supporting custom trust |

Run one full profile at a time. Both use `127.0.0.1:7890` for HTTP/SOCKS and select the first node in SBTS by default. Reality links contain the public key only for the key pair. Hysteria2 includes `pinSHA256`. If TUIC or AnyTLS certificate checks fail after scanning, import the matching certificate or the full sing-box client profile.

## Managed subscriptions and removal

Enable online subscriptions in the form and specify the client-facing entry host. Installation enables `sbts-subscription.service` and checks authentication and sing-box rendering over loopback. An empty token is generated initially and reused on redeployment. Disabling subscriptions and reinstalling stops and disables the managed unit but keeps its file. Unmanaged units are never adopted. For foreground use, generate server JSON first, run `serve` and use `urls` in another terminal. Append nothing, `/base64`, `/mihomo` or `/singbox` to `/sub/<Token>` for automatic format selection by User-Agent (Base64 fallback), Base64, Mihomo or sing-box respectively.

Before removal, back up data and keep an independent management connection. Both modes stop and disable managed units, remove their files and remove the verified dedicated core and link. Only a CLI running from `/usr/local/bin/sbts` removes itself. Independent installations remain.

Standard removal retains configuration, entry address, state and `/etc/sbts/.sbts-retained`. Reinstall the CLI and run `sudo sbts install -c /etc/sbts/config.yaml` without editing retained files. Use a separate copy for changes. Purging removes managed local data but leaves the remote device registered. Unknown state files, unmanaged units or inconsistent configuration can block cleanup.
