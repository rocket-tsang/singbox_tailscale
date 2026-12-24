<script lang="ts">
  import { onDestroy } from "svelte";
  import { fly } from "svelte/transition";
  import { CircleCheck, CircleAlert, TriangleAlert, X } from "lucide-svelte";
  const styles = {
    success:
      "bg-emerald-50 text-emerald-800 border-emerald-300 dark:bg-emerald-950 dark:text-emerald-200 dark:border-emerald-700",
    warning:
      "bg-amber-50 text-amber-900 border-amber-300 dark:bg-amber-950 dark:text-amber-200 dark:border-amber-700",
    error:
      "bg-rose-50 text-rose-800 border-rose-300 dark:bg-rose-950 dark:text-rose-200 dark:border-rose-700",
  };
  type Kind = keyof typeof styles;
  let kind = $state<Kind>("success"),
    text = $state("");
  let timer: number,
    remaining = 0,
    start = 0,
    hover = false,
    focused = false;
  function close() {
    clearTimeout(timer);
    text = "";
    hover = focused = false;
  }
  function resume() {
    if (hover || focused || !text) return;
    start = performance.now();
    timer = window.setTimeout(close, remaining);
  }
  function pause() {
    if (hover || focused) return;
    clearTimeout(timer);
    remaining = Math.max(0, remaining - performance.now() + start);
  }
  export function notify(value: string, type: Kind = "success") {
    clearTimeout(timer);
    kind = type;
    text = value;
    remaining = { success: 2000, warning: 3000, error: 5000 }[type];
    resume();
  }
  onDestroy(() => clearTimeout(timer));
</script>

<div
  class="pointer-events-none fixed inset-x-0 top-5 z-50 flex justify-center px-3"
  aria-live="polite"
  aria-atomic="true"
>
  {#if text}
    <div
      role="status"
      transition:fly={{ y: -18, duration: 180 }}
      onmouseenter={() => {
        pause();
        hover = true;
      }}
      onmouseleave={() => {
        hover = false;
        resume();
      }}
      class={[
        "pointer-events-auto flex max-w-full items-center gap-3 rounded-xl border border-solid px-4 py-3 text-sm shadow-lg",
        styles[kind],
      ]}
    >
      {#if kind === "success"}<CircleCheck
        />{:else if kind === "warning"}<TriangleAlert />{:else}<CircleAlert
        />{/if}
      <span>{text}</span>
      <button
        aria-label="关闭提示"
        onclick={close}
        onfocus={() => {
          pause();
          focused = true;
        }}
        onblur={() => {
          focused = false;
          resume();
        }}
        class="shrink-0 border-0 bg-transparent p-1 text-inherit opacity-75 hover:opacity-100"
      >
        <X />
      </button>
    </div>
  {/if}
</div>
