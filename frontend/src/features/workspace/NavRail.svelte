<script lang="ts">
  import Code from "@lucide/svelte/icons/code";
  import Database from "@lucide/svelte/icons/database";
  import { workspace, type View } from "$lib/state/workspace.svelte";

  const items: { view: View; label: string; icon: typeof Code }[] = [
    { view: "database", label: "Database", icon: Database },
    { view: "query", label: "Query", icon: Code },
  ];

  function onKey(e: KeyboardEvent) {
    const item = (e.ctrlKey || e.metaKey) && !e.shiftKey && !e.altKey ? items[Number(e.key) - 1] : undefined;
    if (!item) return;
    e.preventDefault();
    workspace.view = item.view;
  }
</script>

<svelte:window onkeydown={onKey} />

<nav aria-label="Khu vực chính" class="bg-crust flex w-[76px] flex-none flex-col items-center gap-1.5 py-3.5">
  {#each items as item, i (item.view)}
    <button
      type="button"
      aria-current={workspace.view === item.view ? "page" : undefined}
      title="{item.label} (Ctrl+{i + 1})"
      class="text-muted-foreground hover:text-foreground aria-[current=page]:bg-secondary aria-[current=page]:text-primary focus-visible:outline-ring flex h-[62px] w-16 flex-col items-center justify-center gap-1.5 rounded-[10px] text-[11px] font-medium focus-visible:outline-2"
      onclick={() => (workspace.view = item.view)}
    >
      <item.icon size={22} strokeWidth={1.8} aria-hidden="true" />
      {item.label}
    </button>
  {/each}
</nav>
