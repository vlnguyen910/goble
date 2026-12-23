<script lang="ts">
  import PlusIcon from "@lucide/svelte/icons/plus";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { connections } from "$lib/state/connections.svelte";
  import { describe } from "./form";

  let search = $state("");

  const visible = $derived.by(() => {
    const term = search.trim().toLowerCase();
    return connections.list.filter((c) => `${c.name} ${describe(c)} ${c.env ?? ""}`.toLowerCase().includes(term));
  });
</script>

<aside aria-label="Danh sách kết nối" class="bg-sidebar flex w-[340px] shrink-0 flex-col gap-3 border-r px-3.5 py-5">
  <div class="flex items-center justify-between">
    <h2 class="text-lg font-semibold">Kết nối</h2>
    <Button variant="ghost" size="icon" aria-label="Kết nối mới" onclick={() => (connections.selectedId = "")}>
      <PlusIcon />
    </Button>
  </div>
  <Input
    type="search"
    aria-label="Tìm kết nối"
    placeholder="Tìm kết nối…"
    class="bg-crust dark:bg-crust h-10 shrink-0 font-mono text-[13px] md:text-[13px]"
    bind:value={search}
  />
  <div class="-mx-1 flex min-h-0 flex-col gap-1 overflow-y-auto p-1">
    {#each visible as conn (conn.id)}
      <button
        type="button"
        aria-pressed={conn.id === connections.selectedId}
        class="hover:bg-background aria-pressed:border-primary aria-pressed:bg-secondary focus-visible:outline-ring flex min-h-15 w-full shrink-0 cursor-pointer items-center gap-3 rounded-[10px] border border-transparent px-3 py-2.5 text-left focus-visible:outline-2"
        onclick={() => (connections.selectedId = conn.id)}
      >
        <span aria-hidden="true" class="w-1 shrink-0 self-stretch rounded-xs" style:background={conn.color || "var(--surface1)"}
        ></span>
        <span class="flex min-w-0 flex-1 flex-col gap-0.5">
          <span class="truncate font-semibold">{conn.name}</span>
          <span class="text-muted-foreground truncate font-mono text-[11px]">{describe(conn)}</span>
        </span>
        {#if conn.env}
          <span
            class="rounded-full border px-2 py-px text-[11px] font-medium"
            style:color={conn.color || "var(--subtext0)"}
            style:border-color={conn.color || "var(--surface1)"}>{conn.env}</span
          >
        {/if}
      </button>
    {:else}
      <p class="text-muted-foreground px-3 py-2">{search ? "Không tìm thấy kết nối." : "Chưa có kết nối nào."}</p>
    {/each}
  </div>
</aside>
