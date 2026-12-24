<script lang="ts">
  import Table2 from "@lucide/svelte/icons/table-2";
  import X from "@lucide/svelte/icons/x";
  import { workspace } from "$lib/state/workspace.svelte";
</script>

<div role="tablist" aria-label="Bảng đang mở" class="bg-crust flex h-11 flex-none items-end gap-1 overflow-x-auto px-2">
  {#each workspace.tabs as tab (tab.key)}
    {const active = $derived(tab.key === workspace.activeKey)}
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
        onclick={() => (workspace.activeKey = tab.key)}
        onauxclick={(e) => e.button === 1 && workspace.closeTab(tab.key)}
      >
        <Table2 size={14} strokeWidth={1.8} aria-hidden="true" class={active ? "text-primary" : ""} />
        {tab.key}
      </button>
      <button
        type="button"
        aria-label="Đóng tab {tab.key}"
        class="text-muted-foreground hover:bg-secondary focus-visible:outline-ring flex size-6 items-center justify-center rounded-md focus-visible:outline-2"
        onclick={() => workspace.closeTab(tab.key)}
      >
        <X size={13} strokeWidth={1.8} aria-hidden="true" />
      </button>
    </div>
  {/each}
</div>
