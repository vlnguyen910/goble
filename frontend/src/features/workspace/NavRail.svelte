<script lang="ts">
  import Code from "@lucide/svelte/icons/code";
  import Database from "@lucide/svelte/icons/database";
  import History from "@lucide/svelte/icons/history";

  const items = [
    { label: "Database", icon: Database, active: true },
    { label: "Query", icon: Code, active: false },
    { label: "Lịch sử", icon: History, active: false },
  ];
</script>

<nav aria-label="Khu vực chính" class="bg-crust flex w-[76px] flex-none flex-col items-center gap-1.5 py-3.5">
  {#each items as item (item.label)}
    <button
      type="button"
      aria-current={item.active ? "page" : undefined}
      disabled={!item.active}
      title={item.active ? item.label : `${item.label} (sắp có)`}
      class="text-muted-foreground aria-[current=page]:bg-secondary aria-[current=page]:text-primary focus-visible:outline-ring flex h-[62px] w-16 flex-col items-center justify-center gap-1.5 rounded-[10px] text-[11px] font-medium focus-visible:outline-2 disabled:opacity-50"
    >
      <item.icon size={22} strokeWidth={1.8} aria-hidden="true" />
      {item.label}
    </button>
  {/each}
</nav>
