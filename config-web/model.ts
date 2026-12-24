import { z } from "zod";
import { parse, stringify } from "yaml";
export const names = [
  "VLESS Reality",
  "VMess WebSocket",
  "Hysteria2",
  "TUIC",
  "AnyTLS",
];
export const keys = [
  "vless_reality",
  "vmess_ws",
  "hysteria2",
  "tuic",
  "anytls",
];
export const extras = [
  ["uuid", "server_name", "handshake_server", "private_key", "short_id"],
  ["uuid", "path"],
  ["password"],
  ["uuid", "password"],
  ["password"],
];
export function initial() {
  return {
    schema_version: 1,
    sing_box_version: "",
    server: { listen: "::", enable_ipv6: true },
    tls: { mode: "self_signed", server_name: "apple.com" },
    tailscale: {
      tag: "tailscale-main",
      auth_key: "",
      hostname: "singbox-node",
      exit_node: "",
      state_directory: "/var/lib/sing-box/tailscale",
      system_interface: true,
      system_interface_name: "tailscale-main",
      system_interface_mtu: 1280,
      exit_node_allow_lan_access: false,
      accept_routes: false,
      advertise_routes: [],
      ephemeral: false,
    },
    protocols: Object.fromEntries(
      keys.map((k, i) => [
        k,
        { enabled: true, listen_port: [33447, 2082, 14992, 50046, 63067][i] },
      ]),
    ),
  };
}
const str = z.string(),
  bool = z.boolean(),
  num = z.number();
const shape = (obj: object) =>
  Object.fromEntries(
    Object.entries(obj).map(([k, v]) => [
      k,
      Array.isArray(v)
        ? z.array(str)
        : typeof v === "boolean"
          ? bool
          : typeof v === "number"
            ? num
            : str,
    ]),
  );
const base = initial();
const schema = z.strictObject({
  schema_version: z.literal(1),
  sing_box_version: str.optional(),
  server: z.strictObject(shape(base.server)),
  tls: z.strictObject({ ...shape(base.tls), mode: z.literal("self_signed") }),
  tailscale: z.strictObject({
    ...shape(base.tailscale),
    system_interface: z.literal(true),
  }),
  protocols: z.strictObject(
    Object.fromEntries(
      keys.map((k, i) => [
        k,
        z
          .strictObject({
            enabled: bool,
            listen_port: num,
            ...Object.fromEntries(extras[i].map((f) => [f, str.optional()])),
          })
          .optional(),
      ]),
    ),
  ),
});
export function read(s: string) {
  const v = schema.parse(parse(s, { maxAliasCount: 0 }));
  const d = initial();
  for (const key of keys)
    d.protocols[key] = v.protocols[key] ?? {
      ...d.protocols[key],
      enabled: false,
    };
  return { ...d, ...v, protocols: d.protocols } as typeof d;
}
export function output(
  d: ReturnType<typeof initial>,
  fmt: string,
  mask = false,
) {
  const data = {
    ...d,
    sing_box_version: d.sing_box_version || undefined,
    protocols: Object.fromEntries(
      Object.entries(d.protocols).filter(([, p]) => p.enabled),
    ),
  };
  const safe = JSON.parse(
    JSON.stringify(data, (k, v) =>
      mask &&
      v &&
      ["password", "uuid", "auth_key", "private_key", "short_id"].includes(k)
        ? "••••••••"
        : v,
    ),
  );
  return fmt === "JSON" ? JSON.stringify(safe, null, 2) : stringify(safe);
}
export function issue(d: ReturnType<typeof initial>) {
  const t = d.tailscale;
  if (!t.hostname.trim() || !t.exit_node.trim() || /[<>\s]/.test(t.exit_node))
    return "请填写主机名和出口节点";
  if (!t.auth_key.trim() || t.auth_key.startsWith("<"))
    return "请填写 Tailscale Auth Key";
  if (
    !/^[\w.-]{1,15}$/.test(t.system_interface_name) ||
    !Number.isInteger(t.system_interface_mtu) ||
    t.system_interface_mtu < 1280 ||
    t.system_interface_mtu > 65535
  )
    return "请检查接口名称和 MTU";
  if (
    !z.union([z.ipv4(), z.ipv6()]).safeParse(d.server.listen).success ||
    !d.tls.server_name.trim()
  )
    return "请检查监听 IP 和证书名称";
  const ports = Object.values(d.protocols)
    .filter((p) => p.enabled)
    .map((p) => p.listen_port);
  if (!ports.length) return "至少启用一个协议";
  if (ports.some((p) => !Number.isInteger(p) || p < 1 || p > 65535))
    return "端口应为 1–65535 的整数";
  if (new Set(ports).size !== ports.length) return "启用的协议端口重复";
  return "";
}
