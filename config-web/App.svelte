<script lang="ts">
  import {
    Network,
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
  import { initial, issue, read, output, names, keys, extras } from "./model";
  import "./style.css";
  let d = $state(initial()),
    fmt = $state("YAML"),
    show = $state(false),
    note = $state(""),
    file: HTMLInputElement;
  let t = $derived(d.tailscale),
    error = $derived(issue(d)),
    count = $derived(keys.filter((k) => d.protocols[k].enabled).length);
  let timer: number;
  let light = $state(document.documentElement.classList.contains("light"));
  function toggleTheme() {
    light = !light;
    document.documentElement.classList.toggle("light", light);
    try { localStorage.setItem("sbts-theme", light ? "light" : "dark"); } catch {}
  }
  function message(s: string) {
    note = s;
    clearTimeout(timer);
    timer = window.setTimeout(() => (note = ""), 4000);
  }
  async function load() {
    try {
      if (file.files?.length) {
        const f = file.files[0];
        if (f.size > 500000) throw Error();
        d = read(await f.text());
        show = false;
        message("配置已导入");
      }
    } catch {
      message("无法导入，请检查 v1 用户配置字段和格式");
    } finally {
      file.value = "";
    }
  }
  async function save(copy = false) {
    if (error) return message(error);
    const text = output(d, fmt);
    if (copy) {
      try {
        await navigator.clipboard.writeText(text);
        message("已复制完整配置，包含密钥");
      } catch {
        message("浏览器未允许复制，请下载文件");
      }
      return;
    }
    const a = document.createElement("a");
    a.href = URL.createObjectURL(new Blob([text], { type: "text/plain" }));
    a.download = "config." + fmt.toLowerCase();
    a.click();
    setTimeout(() => URL.revokeObjectURL(a.href), 2000);
  }
  function random(f: string) {
    return f === "uuid"
      ? crypto.randomUUID()
      : Array.from(
          crypto.getRandomValues(new Uint8Array(f === "short_id" ? 4 : 20)),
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
    <span class="hidden items-center gap-2 text-sm text-teal-700 dark:text-teal-300 md:flex"><ShieldCheck />仅本地处理</span>
    <button class="flex h-9 items-center gap-2 px-3 text-sm hover:border-teal-500"
      title={light ? "切换深色主题" : "切换浅色主题"}
      aria-label={light ? "切换深色主题" : "切换浅色主题"}
      onclick={toggleTheme}>
      {#if light}<Moon />{:else}<Sun />{/if}
      <span class="hidden sm:inline">{light ? "深色" : "浅色"}</span>
    </button>
    <button class="flex h-9 items-center gap-2 px-3 text-sm hover:border-teal-500"
      onclick={() => file.click()}
    >
      <Upload />导入配置
    </button></div><input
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
        if (confirm("清空当前输入并恢复默认配置？")) {
          d = initial();
          show = false;
          fmt = "YAML";
        }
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
          <label>节点主机名<input bind:value={t.hostname} /></label>
          <label>
            出口节点 <em>*</em><input
              placeholder="节点名称或 100.x.x.x"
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
              接口名<input bind:value={t.system_interface_name} />
            </label><label>
              MTU<input type="number" bind:value={t.system_interface_mtu} />
            </label>
            <label>监听地址<input bind:value={d.server.listen} /></label><label>
              自签证书名称<input bind:value={d.tls.server_name} />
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
              aria-label={names[i]}
              aria-checked={p.enabled}
              onclick={() => (p.enabled = !p.enabled)}
            ></button><strong>{names[i]}</strong><span class="badge">
              {i === 2 || i === 3 ? "UDP" : "TCP"}
            </span><input
              aria-label={names[i] + " 端口"}
              type="number"
              disabled={!p.enabled}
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
        <p>{error || "基础校验通过，实际出口需部署后验证"}</p>
      </article>
    </aside>
  </div>
</main>
{#if note}<div role="status">{note}</div>{/if}
