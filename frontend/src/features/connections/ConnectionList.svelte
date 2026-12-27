<script lang="ts">
  import PencilIcon from "@lucide/svelte/icons/pencil";
  import PlusIcon from "@lucide/svelte/icons/plus";
  import { errorMessage, type SavedConn } from "$lib/api";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { connections } from "$lib/state/connections.svelte";
  import { describe, formFrom } from "./form";

  let search = $state("");

  const visible = $derived.by(() => {
    const term = search.trim().toLowerCase();
    return connections.list.filter((c) => `${c.name} ${describe(c)} ${c.env ?? ""}`.toLowerCase().includes(term));
  });

  async function quickConnect(conn: SavedConn) {
    if (conn.ask_password) {
      connections.select(conn.id, `Nhập mật khẩu để kết nối “${conn.name}”.`);
      return;
    }
    connections.connectingId = conn.id;
    try {
      await connections.connect(formFrom(conn));
    } catch (err) {
      connections.select(conn.id, errorMessage(err));
    } finally {
      connections.connectingId = "";
    }
  }
</script>

<aside aria-label="Danh sách kết nối" class="bg-sidebar flex w-[380px] shrink-0 flex-col gap-3 border-r px-3.5 py-5">
  <div class="flex items-center justify-between">
    <h2 class="text-lg font-semibold">Kết nối</h2>
    <Button variant="ghost" size="icon" aria-label="Kết nối mới" onclick={() => connections.select("")}>
      <PlusIcon />
    </Button>
  </div>
  <Input
    type="search"
    aria-label="Tìm kết nối"
    placeholder="Tìm kết nối…"
    class="bg-crust dark:bg-crust h-[54px] shrink-0 px-4 font-mono text-base md:text-base"
    bind:value={search}
  />
  <div class="-mx-1 flex min-h-0 flex-col gap-1 overflow-y-auto p-1">
    {#each visible as conn (conn.id)}
      {const selected = $derived(conn.id === connections.selectedId)}
      {const connecting = $derived(conn.id === connections.connectingId)}
      <div
        class={[
          "group hover:bg-background relative flex min-h-[76px] shrink-0 items-stretch rounded-[10px] border",
          selected ? "border-primary bg-secondary hover:bg-secondary" : "border-transparent",
        ]}
      >
        <button
          type="button"
          title="Kết nối tới {conn.name}"
          disabled={!!connections.connectingId}
          class="focus-visible:outline-ring flex min-w-0 flex-1 cursor-pointer items-center gap-3 rounded-[10px] py-3 pr-12 pl-3.5 text-left focus-visible:outline-2 disabled:cursor-wait"
          onclick={() => quickConnect(conn)}
        >
          <span aria-hidden="true" class="w-1 shrink-0 self-stretch rounded-xs" style:background={conn.color || "var(--surface1)"}
          ></span>
          <span class="flex min-w-0 flex-1 flex-col gap-0.5">
            <span class="truncate text-base font-semibold">{conn.name}</span>
            <span class="text-muted-foreground truncate font-mono text-[13px]">
              {connecting ? "Đang kết nối…" : describe(conn)}
            </span>
          </span>
          {#if conn.env}
            <span
              class="rounded-full border px-2 py-px text-[13px] font-medium"
              style:color={conn.color || "var(--subtext0)"}
              style:border-color={conn.color || "var(--surface1)"}>{conn.env}</span
            >
          {/if}
        </button>
        <button
          type="button"
          aria-label="Sửa {conn.name}"
          aria-pressed={selected}
          title="Sửa kết nối"
          class="text-muted-foreground hover:bg-input hover:text-foreground focus-visible:outline-ring aria-pressed:text-primary absolute top-1/2 right-2 flex size-8 -translate-y-1/2 items-center justify-center rounded-md opacity-0 group-hover:opacity-100 focus-visible:opacity-100 focus-visible:outline-2 aria-pressed:opacity-100"
          onclick={() => connections.select(conn.id)}
        >
          <PencilIcon size={15} strokeWidth={1.8} aria-hidden="true" />
        </button>
      </div>
    {:else}
      <p class="text-muted-foreground px-3 py-2">{search ? "Không tìm thấy kết nối." : "Chưa có kết nối nào."}</p>
    {/each}
  </div>
</aside>
