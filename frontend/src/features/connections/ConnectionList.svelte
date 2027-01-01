<script lang="ts">
  import PlusIcon from "@lucide/svelte/icons/plus";
  import { tick } from "svelte";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { connections } from "$lib/state/connections.svelte";
  import ConnectionRow from "./ConnectionRow.svelte";
  import { describe } from "./form";

  let search = $state("");
  let searchInput: HTMLInputElement | null = $state(null);

  const visible = $derived.by(() => {
    const term = search.trim().toLowerCase();
    return connections.list.filter((c) => `${c.name} ${describe(c)} ${c.env ?? ""}`.toLowerCase().includes(term));
  });

  function isEditable(target: EventTarget | null) {
    return target instanceof HTMLElement && !!target.closest("input, textarea, select, [contenteditable='true'], .cm-editor");
  }

  async function editSelected() {
    const conn = connections.selected;
    if (!conn) return;
    connections.requestOpen(conn.id);
    if (connections.confirm) return;
    await tick();
    document.getElementById("name")?.focus();
  }

  function onKey(e: KeyboardEvent) {
    const mod = e.ctrlKey || e.metaKey;
    if (mod && !e.shiftKey && !e.altKey) {
      if (e.key.toLowerCase() === "n") {
        e.preventDefault();
        connections.requestNew();
      } else if (e.key.toLowerCase() === "f") {
        e.preventDefault();
        searchInput?.focus();
        searchInput?.select();
      }
      return;
    }
    if (connections.confirm) return;
    const target = e.target instanceof HTMLElement ? e.target : null;
    if (target?.closest('[role="menu"], [role="dialog"], [role="alertdialog"]')) return;
    if (e.key === "F2") {
      e.preventDefault();
      editSelected();
      return;
    }
    if (isEditable(e.target)) return;
    if (target?.closest("button") && !target.closest("[data-connection-row]")) return;
    if (e.key === "Delete") {
      const conn = connections.selected;
      if (!conn) return;
      e.preventDefault();
      connections.requestRemove(conn);
    } else if (e.key === "Enter") {
      const conn = connections.selected;
      if (!conn) return;
      e.preventDefault();
      connections.requestConnect(conn);
    }
  }
</script>

<svelte:window onkeydown={onKey} />

<aside aria-label="Danh sách kết nối" class="bg-sidebar flex w-[380px] shrink-0 flex-col gap-3 border-r px-3.5 py-5">
  <div class="flex items-center justify-between">
    <h2 class="text-lg font-semibold">Kết nối</h2>
    <Button variant="ghost" size="icon" aria-label="Kết nối mới" title="Kết nối mới (Ctrl+N)" onclick={() => connections.requestNew()}>
      <PlusIcon />
    </Button>
  </div>
  <Input
    type="search"
    aria-label="Tìm kết nối"
    title="Tìm kết nối (Ctrl+F)"
    placeholder="Tìm kết nối…"
    class="bg-crust dark:bg-crust h-[54px] shrink-0 px-4 font-mono text-base md:text-base"
    bind:value={search}
    bind:ref={searchInput}
  />
  <div class="-mx-1 flex min-h-0 flex-col gap-1 overflow-y-auto p-1">
    {#each visible as conn (conn.id)}
      <ConnectionRow {conn} selected={conn.id === connections.selectedId} connecting={conn.id === connections.connectingId} />
    {:else}
      <p class="text-muted-foreground px-3 py-2">{search ? "Không tìm thấy kết nối." : "Chưa có kết nối nào."}</p>
    {/each}
  </div>
</aside>
