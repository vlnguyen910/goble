<script lang="ts">
  import ChevronDown from "@lucide/svelte/icons/chevron-down";
  import ChevronRight from "@lucide/svelte/icons/chevron-right";
  import Table2 from "@lucide/svelte/icons/table-2";
  import { connections, type ActiveSession } from "$lib/state/connections.svelte";
  import { workspace } from "$lib/state/workspace.svelte";
  import { drivers } from "../connections/form";

  let { session }: { session: ActiveSession } = $props();

  const query = $derived(workspace.search.trim().toLowerCase());
  const target = $derived(session.driver === "sqlite" ? session.database.split(/[\\/]/).pop() : session.host);

  const row =
    "focus-visible:outline-ring flex h-8 w-full items-center gap-2 rounded-md px-2 text-left focus-visible:outline-2";
</script>

<aside aria-label="Schema" class="bg-card border-border flex w-60 flex-none flex-col gap-2.5 border-r p-3">
  <button
    type="button"
    title="Đổi kết nối"
    class="border-input bg-background focus-visible:outline-ring flex h-[46px] items-center gap-2.5 rounded-lg border px-2.5 text-left focus-visible:outline-2"
    onclick={() => workspace.guardChanges(workspace.tabs, () => connections.disconnect())}
  >
    <span aria-hidden="true" class="bg-success size-2 flex-none rounded-full"></span>
    <span class="flex min-w-0 flex-1 flex-col">
      <span class="truncate font-semibold">{session.name}</span>
      <span class="text-faint truncate text-[11px]">{[drivers[session.driver], target].filter(Boolean).join(" · ")}</span>
    </span>
    <ChevronDown size={15} strokeWidth={1.8} aria-hidden="true" />
  </button>

  <input
    type="search"
    aria-label="Tìm bảng"
    placeholder="Tìm bảng…"
    class="border-input bg-card focus-visible:outline-ring h-8 w-full rounded-md border px-2.5 font-mono text-xs focus-visible:outline-2"
    bind:value={workspace.search}
    oninput={() => workspace.loadAll()}
  />

  <div class="text-faint mt-1.5 text-[11px] font-semibold tracking-[0.06em]">SCHEMAS</div>

  {#if workspace.error}
    <p role="alert" class="text-destructive text-xs">{workspace.error}</p>
  {/if}

  <ul class="-mx-1 flex min-h-0 flex-col gap-0.5 overflow-y-auto px-1">
    {#each workspace.schemas as schema (schema.name)}
      {const tables = $derived((schema.tables ?? []).filter((t) => !query || t.name.toLowerCase().includes(query)))}
      {const expanded = $derived(query ? tables.length > 0 : schema.open)}
      {#if !query || tables.length > 0}
        <li>
          <button
            type="button"
            aria-expanded={expanded}
            class="{row} text-subtext hover:bg-hover"
            onclick={() => workspace.toggle(schema)}
          >
            {#if expanded}
              <ChevronDown size={14} strokeWidth={1.8} aria-hidden="true" />
            {:else}
              <ChevronRight size={14} strokeWidth={1.8} aria-hidden="true" />
            {/if}
            <span class="flex-1 truncate">{schema.name}</span>
          </button>
          {#if expanded}
            <ul class="flex flex-col gap-0.5">
              {#if schema.error}
                <li role="alert" class="text-destructive py-1 pl-6 text-xs">{schema.error}</li>
              {:else if schema.tables === null}
                <li class="text-faint py-1 pl-6 text-xs">Đang tải…</li>
              {/if}
              {#each tables as table (table.name)}
                {const selected = $derived(workspace.activeKey === `${schema.name}.${table.name}`)}
                <li>
                  <button
                    type="button"
                    aria-current={selected ? "true" : undefined}
                    class="{row} text-subtext hover:bg-hover aria-[current=true]:bg-secondary aria-[current=true]:text-foreground pl-6 aria-[current=true]:font-semibold"
                    onclick={() => workspace.openTable(schema.name, table.name)}
                  >
                    <Table2 size={15} strokeWidth={1.8} aria-hidden="true" class={selected ? "text-primary" : "text-faint"} />
                    <span class="flex-1 truncate">{table.name}</span>
                  </button>
                </li>
              {:else}
                {#if schema.tables}
                  <li class="text-faint py-1 pl-6 text-xs">Không có bảng nào.</li>
                {/if}
              {/each}
            </ul>
          {/if}
        </li>
      {/if}
    {/each}
  </ul>
</aside>
