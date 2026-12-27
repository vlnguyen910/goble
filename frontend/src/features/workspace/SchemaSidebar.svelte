<script lang="ts">
  import ChevronDown from "@lucide/svelte/icons/chevron-down";
  import ChevronRight from "@lucide/svelte/icons/chevron-right";
  import Table2 from "@lucide/svelte/icons/table-2";
  import type { ActiveSession } from "$lib/state/connections.svelte";
  import { workspace } from "$lib/state/workspace.svelte";
  import ConnectionFooter from "./ConnectionFooter.svelte";

  let { session }: { session: ActiveSession } = $props();

  const query = $derived(workspace.search.trim().toLowerCase());

  const row =
    "focus-visible:outline-ring flex h-8 w-full items-center gap-2 rounded-md px-2 text-left focus-visible:outline-2";
</script>

<aside aria-label="Schema" class="bg-card border-border flex w-60 flex-none flex-col border-r">
  <div class="flex min-h-0 flex-1 flex-col gap-2.5 p-3">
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
  </div>
  <ConnectionFooter {session} />
</aside>
