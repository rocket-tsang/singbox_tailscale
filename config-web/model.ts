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
    subscription: {
      enabled: false,
      name: "",
      server: "",
      listen: "127.0.0.1",
      public_host: "",
      port: 18080,
      domain: "",
      token: "",
    },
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
  subscription: z.strictObject(shape(base.subscription)).partial().optional(),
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
  return {
    ...d,
    ...v,
    subscription: { ...d.subscription, ...v.subscription },
    protocols: d.protocols,
  } as typeof d;
}
export function output(
  d: ReturnType<typeof initial>,
  fmt: string,
  mask = false,
) {
  const data = {
    ...d,
    sing_box_version: d.sing_box_version || undefined,
    subscription: d.subscription.enabled
      ? { ...d.subscription, public_host: d.subscription.public_host || undefined }
      : undefined,
    protocols: Object.fromEntries(
      Object.entries(d.protocols).filter(([, p]) => p.enabled),
    ),
  };
  const safe = JSON.parse(
    JSON.stringify(data, (k, v) =>
      mask &&
      v &&
      [
        "password",
        "uuid",
        "auth_key",
        "private_key",
        "short_id",
        "token",
      ].includes(k)
        ? "••••••••"
        : v,
    ),
  );
  return fmt === "JSON" ? JSON.stringify(safe, null, 2) : stringify(safe);
}
type Subscription = ReturnType<typeof initial>["subscription"];
export type AccessMode = "local" | "public" | "https";
export function accessMode(s: Subscription): AccessMode {
  return s.listen === "0.0.0.0" ? "public" : s.domain ? "https" : "local";
}
export function setAccess(s: Subscription, mode: AccessMode) {
  s.listen = mode === "public" ? "0.0.0.0" : "127.0.0.1";
  if (mode !== "public") s.public_host = "";
  if (mode !== "https") s.domain = "";
}
function publicIPv4(value: string) {
  if (!z.ipv4().safeParse(value).success) return false;
  const [a,b] = value.split(".").map(Number);
  return a > 0 && a < 224 && a !== 10 && a !== 127 &&
    !(a === 100 && b >= 64 && b <= 127) &&
    !(a === 169 && b === 254) && !(a === 172 && b >= 16 && b <= 31) &&
    !(a === 192 && b === 168);
}
export function validate(d: ReturnType<typeof initial>, mode = accessMode(d.subscription)) {
  const t = d.tailscale;
  const errors: Record<string, string> = {};
  if (!t.hostname.trim()) errors.hostname = "请填写节点主机名";
  if (!t.exit_node.trim() || /[<>\s]/.test(t.exit_node))
    errors.exit_node = "请填写有效的出口节点";
  if (!t.auth_key.trim() || t.auth_key.startsWith("<"))
    errors.auth_key = "请填写 Tailscale Auth Key";
  if (!/^[\w.-]{1,15}$/.test(t.system_interface_name))
    errors.system_interface_name = "请检查接口名称";
  if (
    !Number.isInteger(t.system_interface_mtu) ||
    t.system_interface_mtu < 1280 ||
    t.system_interface_mtu > 65535
  )
    errors.system_interface_mtu = "MTU 应为 1280–65535 的整数";
  if (!z.union([z.ipv4(), z.ipv6()]).safeParse(d.server.listen).success)
    errors.listen = "请填写有效的监听 IP";
  if (!d.tls.server_name.trim()) errors.server_name = "请填写证书名称";
  const active = keys.filter((k) => d.protocols[k].enabled);
  if (!active.length) errors.protocols = "至少启用一个协议";
  for (const k of active) {
    const p = d.protocols[k].listen_port;
    if (!Number.isInteger(p) || p < 1 || p > 65535)
      errors[k] = "端口应为 1–65535 的整数";
    else if (
      active.some(
        (other) => other !== k && d.protocols[other].listen_port === p,
      )
    )
      errors[k] = "端口 " + p + " 重复，请修改";
  }
  const s = d.subscription;
  if (s.enabled) {
    const host = (v: string) =>
      v.length <= 253 &&
      !["0.0.0.0", "::"].includes(v) &&
      (z.ipv6().safeParse(v).success ||
        v
          .split(".")
          .every((label) =>
            /^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$/i.test(label),
          ));
    if (!host(s.server))
      errors.subServer = "请填写入口服务器 IP 或域名，不含端口";
    if (mode === "public") {
      if (s.listen !== "0.0.0.0" || s.domain)
        errors.subListen = "公网 IPv4 模式不能同时配置域名，请重新选择访问模式";
      if (!publicIPv4(s.public_host))
        errors.subPublic = "请填写公网 IPv4 地址，不含协议或端口";
    } else {
      if (s.public_host || !(s.listen === "::1" ||
          (s.listen.startsWith("127.") && z.ipv4().safeParse(s.listen).success)))
        errors.subListen = "本机和 HTTPS 模式仅允许回环监听，请重新选择访问模式";
      if (mode === "https" && !host(s.domain))
        errors.subDomain = "请填写 HTTPS 订阅域名，不含协议、路径或端口";
    }
    if (
      !Number.isInteger(s.port) ||
      s.port < 1 ||
      s.port > 65535 ||
      active.some((k) => d.protocols[k].listen_port === s.port)
    )
      errors.subPort = "订阅端口无效或与代理端口重复";
    if (s.token && !/^[a-zA-Z0-9_-]{32,128}$/.test(s.token))
      errors.subToken = "Token 需为 32–128 位字母、数字、下划线或短横线";
  }
  return errors;
}
export function issue(d: ReturnType<typeof initial>) {
  return Object.values(validate(d))[0] ?? "";
}
