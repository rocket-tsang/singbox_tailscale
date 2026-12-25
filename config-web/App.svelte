<script lang="ts">
  import {
    Network,
    Rss,
    Sun,
    Moon,
    Upload,
    Download,
    RotateCcw,
    Eye,
    EyeOff,
    Copy,
    ShieldCheck,
    SlidersHorizontal,
    ChevronDown,
    Waypoints,
    Layers,
    FileCode2,
    Dices,
  } from "lucide-svelte";
  import {
    initial,
    accessMode,
    setAccess,
    type AccessMode,
    validate,
    read,
    output,
    names,
    keys,
    extras,
  } from "./model";
  import Toast from "./Toast.svelte";
  import { tick } from "svelte";
  import "./style.css";
  let d = $state(initial()),
    fmt = $state("YAML"),
    show = $state(false),
    attempted = $state(false),
    file: HTMLInputElement;
  let mode = $state<AccessMode>("local");
  let t = $derived(d.tailscale),
    errors = $derived(validate(d, mode)),
    error = $derived(Object.values(errors)[0]),
    count = $derived(keys.filter((k) => d.protocols[k].enabled).length);
  let toast: Toast, dialog: HTMLDialogElement;
  let pending = $state<ReturnType<typeof initial> | null>(null);
  function apply(next: ReturnType<typeof initial> | null) {
    d = next ?? initial();
    mode = accessMode(d.subscription);
    if (!next) fmt = "YAML";
    attempted = false;
    show = false;
    pending = null;
    toast.notify(next ? "配置已导入" : "已恢复默认配置");
  }
  let light = $state(document.documentElement.classList.contains("light"));
  function toggleTheme() {
    light = !light;
    document.documentElement.classList.toggle("light", light);
    try {
      localStorage.setItem("sbts-theme", light ? "light" : "dark");
    } catch {}
  }
  async function load() {
    try {
      if (file.files?.length) {
        const f = file.files[0];
        if (f.size > 500000) throw Error();
        const next = read(await f.text());
        if (JSON.stringify(d) === JSON.stringify(initial())) apply(next);
        else {
          pending = next;
          dialog.showModal();
        }
      }
    } catch {
      toast.notify("无法导入，请检查 v1 用户配置字段和格式", "error");
    } finally {
      file.value = "";
    }
  }
  async function save(copy = false) {
    attempted = true;
    if (error) {
      toast.notify(error, error.includes("重复") ? "warning" : "error");
      await tick();
      const field = document.querySelector<HTMLElement>(
        'main [aria-invalid="true"]',
      );
      const details = field?.closest("details");
      if (details) details.open = true;
      field?.focus({ preventScroll: true });
      field?.scrollIntoView({ block: "center" });
      return;
    }
    const text = output(d, fmt);
    if (copy) {
      try {
        await navigator.clipboard.writeText(text);
        toast.notify("已复制完整配置，包含密钥");
      } catch {
        toast.notify("浏览器未允许复制，请下载文件", "warning");
      }
      return;
    }
    const a = document.createElement("a");
    a.href = URL.createObjectURL(new Blob([text], { type: "text/plain" }));
    a.download = "config." + fmt.toLowerCase();
    a.click();
    toast.notify("已发起下载 " + a.download);
    setTimeout(() => URL.revokeObjectURL(a.href), 2000);
  }
  function random(f: string) {
    return f === "uuid"
      ? crypto.randomUUID()
      : Array.from(
          crypto.getRandomValues(
            new Uint8Array(f === "short_id" ? 4 : f === "token" ? 32 : 20),
          ),
          (n) => n.toString(16).padStart(2, "0"),
        ).join("");
  }
</script>

<header>
  <nav class="flex h-16 items-center gap-2 whitespace-nowrap sm:gap-4">
    <b class="brand"><i><Network /></i>SBTS</b><span class="sub">
      sing-box × Tailscale
    </span>
    <div class="ml-auto flex items-center gap-2 sm:gap-4">
      <span
        class="hidden items-center gap-2 text-sm text-teal-700 dark:text-teal-300 md:flex"
      >
        <ShieldCheck />仅本地处理
      </span>
      <button
        class="flex h-9 items-center gap-2 px-3 text-sm hover:border-teal-500"
        title={light ? "切换深色主题" : "切换浅色主题"}
        aria-label={light ? "切换深色主题" : "切换浅色主题"}
        onclick={toggleTheme}
      >
        {#if light}<Moon />{:else}<Sun />{/if}
        <span class="hidden sm:inline">{light ? "深色" : "浅色"}</span>
      </button>
      <button
        class="flex h-9 items-center gap-2 px-3 text-sm hover:border-teal-500"
        onclick={() => file.click()}
      >
        <Upload />导入配置
      </button>
    </div>
    <input
      hidden
      type="file"
      accept=".yaml,.yml,.json"
      bind:this={file}
      onchange={load}
    />
  </nav>
</header>
<main>
  <section>
    <div>
      <h1>配置生成器</h1>
      <p>配置 Tailscale 出口与入站协议，导出部署所需的用户配置。</p>
    </div>
    <button
      title="恢复默认"
      onclick={() => {
        pending = null;
        dialog.showModal();
      }}
    >
      <RotateCcw />重置
    </button>
    <button class="primary" onclick={() => save()}>
      <Download />下载 {fmt}
    </button>
  </section>
  <div class="grid">
    <div>
      <article>
        <h2><Waypoints />Tailscale 出口 <small>单一出口</small></h2>
        <div class="fields">
          <label>
            节点主机名<input
              aria-invalid={attempted && !!errors["hostname"]}
              bind:value={t.hostname}
            />
          </label>
          <label>
            出口节点 <em>*</em><input
              placeholder="节点名称或 100.x.x.x"
              aria-invalid={attempted && !!errors["exit_node"]}
              bind:value={t.exit_node}
            />
          </label>
          <label class="wide">
            Auth Key <em>*</em>
            <div class="input">
              <input
                type={show ? "text" : "password"}
                autocomplete="off"
                placeholder="tskey-auth-…"
                aria-invalid={attempted && !!errors["auth_key"]}
                bind:value={t.auth_key}
              /><button title="切换密钥显示" onclick={() => (show = !show)}>
                {#if show}<EyeOff />{:else}<Eye />{/if}
              </button>
            </div>
          </label>
        </div>
        <details>
          <summary><SlidersHorizontal />高级与服务设置<ChevronDown /></summary>
          <div class="fields">
            <label>
              接口名<input
                aria-invalid={attempted && !!errors["system_interface_name"]}
                bind:value={t.system_interface_name}
              />
            </label><label>
              MTU<input
                type="number"
                aria-invalid={attempted && !!errors["system_interface_mtu"]}
                bind:value={t.system_interface_mtu}
              />
            </label>
            <label>
              监听地址<input
                aria-invalid={attempted && !!errors["listen"]}
                bind:value={d.server.listen}
              />
            </label><label>
              自签证书名称<input
                aria-invalid={attempted && !!errors["server_name"]}
                bind:value={d.tls.server_name}
              />
            </label>
            <label>
              内核版本<input
                placeholder="使用部署端默认版本"
                bind:value={d.sing_box_version}
              />
            </label>
            <label>状态目录<input bind:value={t.state_directory} /></label>
            <label>
              <input type="checkbox" bind:checked={d.server.enable_ipv6} /> IPv6
            </label>
            <label>
              <input type="checkbox" bind:checked={t.ephemeral} /> 临时节点
            </label>
            <label>
              <input type="checkbox" bind:checked={t.accept_routes} /> 接受路由
            </label>
            <label>
              <input
                type="checkbox"
                bind:checked={t.exit_node_allow_lan_access}
              /> 允许局域网访问
            </label>
          </div>
        </details>
      </article>
      <article>
        <h2><Layers />入站协议 <small>已启用 {count} / 5</small></h2>
        {#each keys.map((key) => d.protocols[key]) as p, i}
          <div class="row">
            <button
              class="switch"
              role="switch"
              aria-invalid={attempted && !!errors.protocols}
              aria-label={names[i]}
              aria-checked={p.enabled}
              onclick={() => (p.enabled = !p.enabled)}
            ></button><strong>{names[i]}</strong><span class="badge">
              {i === 2 || i === 3 ? "UDP" : "TCP"}
            </span><input
              aria-label={names[i] + " 端口"}
              type="number"
              disabled={!p.enabled}
              aria-invalid={attempted && !!errors[keys[i]]}
              bind:value={p.listen_port}
            />
          </div>
          <details class="extra">
            <summary aria-label={names[i] + " 参数"}><ChevronDown /></summary>
            <div class="fields">
              {#each extras[i] as f}
                <label>
                  {f}
                  <div class="input">
                    <input
                      placeholder="可选"
                      type={!show &&
                      ["private_key", "password", "uuid", "short_id"].includes(
                        f,
                      )
                        ? "password"
                        : "text"}
                      value={p[f] ?? ""}
                      oninput={(e) => {
                        if (e.currentTarget.value) p[f] = e.currentTarget.value;
                        else delete p[f];
                      }}
                    />{#if ["uuid", "password", "short_id"].includes(f)}<button
                        title="随机生成"
                        onclick={() => (p[f] = random(f))}
                      >
                        <Dices />
                      </button>{/if}
                  </div>
                </label>
              {/each}
            </div>
          </details>
        {/each}
      </article>
      <article>
        <h2>
          <Rss />在线订阅
          <button
            class="switch ml-auto"
            role="switch"
            aria-label="启用在线订阅"
            aria-checked={d.subscription.enabled}
            onclick={() => (d.subscription.enabled = !d.subscription.enabled)}
          ></button>
        </h2>
        {#if d.subscription.enabled}
          <div class="fields">
            <label class="wide">
              订阅访问模式
              <select value={mode} aria-invalid={attempted && !!errors.subListen}
                onchange={(e) => {
                  mode = e.currentTarget.value as AccessMode;
                  setAccess(d.subscription, mode);
                }}>
                <option value="local">本机模式 · HTTP</option>
                <option value="public">公网 IPv4 · HTTP 明文</option>
                <option value="https">HTTPS 域名 · 反向代理</option>
              </select>
            </label>
            <label>
              节点名称前缀<input
                placeholder="USA"
                bind:value={d.subscription.name}
              />
            </label>
            <label>
              入口服务器 <em>*</em><input
                placeholder="入口 VPS 的 IP 或域名"
                aria-invalid={attempted && !!errors.subServer}
                bind:value={d.subscription.server}
              />
            </label>
            <label>
              监听地址<input readonly value={d.subscription.listen} />
            </label>
            <label>
              订阅端口<input
                type="number"
                aria-invalid={attempted && !!errors.subPort}
                bind:value={d.subscription.port}
              />
            </label>
            {#if mode === "public"}
            <label class="wide">
              订阅公网 IPv4 <em>*</em><input
                placeholder="203.0.113.10"
                aria-invalid={attempted && !!errors.subPublic}
                bind:value={d.subscription.public_host}
              />
            </label>
            {:else if mode === "https"}
            <label class="wide">
              HTTPS 订阅域名 <em>*</em><input
                placeholder="sub.example.com"
                aria-invalid={attempted && !!errors.subDomain}
                bind:value={d.subscription.domain}
              />
            </label>
            {/if}
            <label class="wide">
              访问 Token
              <div class="input">
                <input
                  type={show ? "text" : "password"}
                  autocomplete="off"
                  placeholder="留空，首次启动时自动生成"
                  aria-invalid={attempted && !!errors.subToken}
                  bind:value={d.subscription.token}
                />
                <button
                  title="生成订阅 Token"
                  onclick={() => (d.subscription.token = random("token"))}
                >
                  <Dices />
                </button>
              </div>
            </label>
          </div>
          {#if mode === "public"}
            <p class="public-warning">所有 IPv4 接口均可接收连接。HTTP 会明文传输 Token 和节点凭据，建议使用 HTTPS 域名。</p>
          {:else if mode === "https"}
            <p>请在服务器配置 HTTPS 反向代理，转发到本机订阅端口。</p>
          {:else}
            <p>仅允许服务器本机访问。入口服务器用于生成客户端节点。</p>
          {/if}
        {:else}<p>
            默认关闭。启用后可配置 Base64、Mihomo 和 sing-box 动态订阅。
          </p>{/if}
      </article>
    </div>
    <aside>
      <div class="code">
        <h2>
          <FileCode2 />实时预览
          <div class="tabs">
            {#each ["YAML", "JSON"] as v}<button
                class={{ active: fmt === v }}
                onclick={() => (fmt = v)}
              >
                {v}
              </button>{/each}
          </div>
        </h2>
        <pre>{#each output(d, fmt, !show)
            .trimEnd()
            .split("\n") as line, index}<div><u>{index + 1}</u><span
                >{line.match(/^.*?:\s|^.*?:$/)?.[0] ?? ""}</span
              >{line.replace(/^.*?:\s|^.*?:$/, "")}</div>{/each}</pre>
        <footer>
          <button onclick={() => (show = !show)}>
            {#if show}<EyeOff />隐藏密钥{:else}<Eye />显示密钥{/if}
          </button><button onclick={() => save(true)}>
            <Copy />复制完整配置
          </button>
        </footer>
      </div>
      <p class="hint">复制和下载均包含明文密钥，请妥善保管。</p>
      <article>
        <h2><Network />路由摘要</h2>
        <p>{count} 个入站 → direct-via-tailscale</p>
        <b>{t.system_interface_name} → {t.exit_node || "待填写出口节点"}</b>
        <p class={attempted && error ? "text-rose-700 dark:text-rose-300" : ""}>
          {error || "基础校验通过，实际出口需部署后验证"}
        </p>
      </article>
    </aside>
  </div>
</main>
<Toast bind:this={toast} />
<dialog
  bind:this={dialog}
  aria-labelledby="confirm-title"
  onclose={() => (pending = null)}
  class="w-96 max-w-[85vw] rounded-2xl p-6 shadow-xl"
>
  <h2 id="confirm-title">
    {pending ? "导入并覆盖当前配置？" : "恢复默认配置？"}
  </h2>
  <p>当前填写的内容将被替换，未导出的修改会丢失。</p>
  <div class="mt-6 flex justify-end gap-3">
    <button onclick={() => dialog.close()}>取消</button>
    <button
      class="primary"
      onclick={() => {
        dialog.close();
        apply(pending);
      }}
    >
      {pending ? "确认导入" : "确认重置"}
    </button>
  </div>
</dialog>
