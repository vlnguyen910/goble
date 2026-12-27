<script lang="ts">
  import Plus from "@lucide/svelte/icons/plus";
  import X from "@lucide/svelte/icons/x";
  import type { Component } from "svelte";

  type Props = {
    label: string;
    icon: Component<{ size?: number | string; strokeWidth?: number | string; class?: string }>;
    tabs: { key: string; title: string; dirty: boolean }[];
    activeKey: string;
    onselect: (key: string) => void;
    onclose: (key: string) => void;
    onadd?: () => void;
  };

  let { label, icon: Icon, tabs, activeKey, onselect, onclose, onadd }: Props = $props();
</script>

<div class="bg-crust flex h-11 flex-none items-end gap-1 overflow-x-auto px-2">
  <div role="tablist" aria-label={label} class="flex items-end gap-1">
    {#each tabs as tab (tab.key)}
      {const active = $derived(tab.key === activeKey)}
      <div
        class="flex h-9 flex-none items-center gap-2 rounded-t-lg border-t-2 pr-1.5 pl-3 font-mono text-xs {active
          ? 'bg-background border-primary text-foreground'
          : 'text-muted-foreground hover:bg-hover border-transparent'}"
      >
        <button
          type="button"
          role="tab"
          aria-selected={active}
          class="focus-visible:outline-ring flex items-center gap-2 rounded-sm focus-visible:outline-2"
          onclick={() => onselect(tab.key)}
          onauxclick={(e) => e.button === 1 && onclose(tab.key)}
        >
          <Icon size={14} strokeWidth={1.8} class={active ? "text-primary" : ""} />
          <span class="max-w-56 truncate">{tab.title}</span>
          {#if tab.dirty}
            <span role="img" title="Chưa lưu" aria-label="Chưa lưu" class="bg-warning size-2 flex-none rounded-full"></span>
          {/if}
        </button>
        <button
          type="button"
          aria-label="Đóng tab {tab.title}"
          class="text-muted-foreground hover:bg-secondary focus-visible:outline-ring flex size-6 items-center justify-center rounded-md focus-visible:outline-2"
          onclick={() => onclose(tab.key)}
        >
          <X size={13} strokeWidth={1.8} aria-hidden="true" />
        </button>
      </div>
    {/each}
  </div>
  {#if onadd}
    <button
      type="button"
      aria-label="Query mới"
      title="Query mới (Ctrl+T)"
      class="text-muted-foreground hover:bg-hover focus-visible:outline-ring mb-0.5 flex size-8 flex-none items-center justify-center rounded-md focus-visible:outline-2"
      onclick={onadd}
    >
      <Plus size={16} strokeWidth={1.8} aria-hidden="true" />
    </button>
  {/if}
</div>
