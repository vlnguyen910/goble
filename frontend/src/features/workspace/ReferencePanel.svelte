<script lang="ts">
  import ChevronRight from "@lucide/svelte/icons/chevron-right";
  import Table2 from "@lucide/svelte/icons/table-2";
  import X from "@lucide/svelte/icons/x";
  import { isBinary } from "$lib/api";
  import { fkKey, referenceFilters, rowValues, workspace, type TableTab } from "$lib/state/workspace.svelte";
  import FkLink from "./FkLink.svelte";
  import { formatCell } from "./grid";

  let { tab }: { tab: TableTab } = $props();

  const step = $derived(tab.trail[tab.trail.length - 1]);
  const columns = $derived(step.page?.columns ?? []);
  const row = $derived(step.page?.rows?.[0] ?? null);
  const fks = $derived(step.page?.foreign_keys ?? []);
  const values = $derived(rowValues(columns, row));
</script>

<aside aria-label="Bản ghi được tham chiếu" class="bg-card border-border flex w-80 flex-none flex-col border-l">
  <div class="border-border flex h-11 flex-none items-center gap-1.5 border-b pr-2 pl-4 font-mono text-xs">
    <nav aria-label="Đường dẫn tham chiếu" class="flex min-w-0 flex-1 flex-wrap items-center gap-x-1.5">
      <span class="text-muted-foreground">{tab.trail[0].from}</span>
      {#each tab.trail as s, i (i)}
        <ChevronRight size={13} strokeWidth={1.8} class="text-faint" aria-hidden="true" />
        {#if i === tab.trail.length - 1}
          <span class="text-fk font-semibold" aria-current="location">{s.table}</span>
        {:else}
          <button
            type="button"
            class="text-subtext hover:text-fk focus-visible:outline-ring rounded-sm underline-offset-3 hover:underline focus-visible:outline-2"
            onclick={() => tab.backTo(i)}>{s.table}</button
          >
        {/if}
      {/each}
    </nav>
    <button
      type="button"
      aria-label="Đóng panel"
      class="text-muted-foreground hover:bg-secondary focus-visible:outline-ring flex size-8 flex-none items-center justify-center rounded-md focus-visible:outline-2"
      onclick={() => tab.closePanel()}
    >
      <X size={16} strokeWidth={1.8} aria-hidden="true" />
    </button>
  </div>

  <div class="flex min-h-0 flex-1 flex-col gap-[18px] overflow-y-auto p-4">
    {#if step.error}
      <p role="alert" class="text-destructive text-xs">{step.error}</p>
    {:else if !step.page}
      <p class="text-muted-foreground">Đang tải…</p>
    {:else if !row}
      <p class="text-muted-foreground">Không tìm thấy dòng được tham chiếu.</p>
    {:else}
      <dl>
        {#each columns as column, c (column.name)}
          {const cell = $derived(row[c])}
          {const fi = $derived(fks.findIndex((fk) => fk.columns?.includes(column.name)))}
          {const empty = $derived(cell === null || cell === undefined)}
          <div class="border-border flex flex-col gap-[3px] border-b py-[9px]">
            <dt class="text-faint text-[11px]">
              {[column.name, column.type, column.is_pk && "PK", fi >= 0 && "FK"].filter(Boolean).join(" · ")}
            </dt>
            <dd class="font-mono text-xs wrap-anywhere">
              {#if !empty && fi >= 0 && fkKey(fks[fi], values)}
                <FkLink
                  label={formatCell(cell)}
                  title="Mở dòng {fks[fi].ref_table} được tham chiếu"
                  onclick={() => tab.pushRef(fks[fi], values, `${step.table}.${(fks[fi].columns ?? []).join(", ")}`)}
                />
              {:else}
                <span class={empty || isBinary(cell) ? "text-faint italic" : column.is_pk ? "text-key" : "text-foreground"}>
                  {formatCell(cell)}
                </span>
              {/if}
            </dd>
          </div>
        {/each}
      </dl>

      <section class="flex flex-col gap-2">
        <h3 class="text-faint text-[11px] font-semibold tracking-[0.06em]">ĐƯỢC THAM CHIẾU BỞI</h3>
        {#if step.refs === null}
          <p class="text-muted-foreground text-xs">Đang đếm…</p>
        {:else}
          {#each step.refs as { reference, count }, i (i)}
            {const filters = $derived(referenceFilters(reference, values))}
            <button
              type="button"
              disabled={!filters}
              title="Mở {reference.table} lọc theo dòng này"
              class="border-input bg-background hover:bg-hover focus-visible:outline-ring flex min-h-11 items-center gap-2.5 rounded-lg border px-3 text-left font-mono text-xs focus-visible:outline-2 disabled:opacity-50"
              onclick={() => filters && workspace.openTable(reference.schema, reference.table, filters)}
            >
              <Table2 size={15} strokeWidth={1.8} class="text-primary flex-none" aria-hidden="true" />
              <span class="min-w-0 flex-1 truncate">
                {reference.schema === step.schema ? "" : `${reference.schema}.`}{reference.table}.{(reference.columns ?? []).join(", ")}
              </span>
              <span class="bg-input rounded-full px-2 py-0.5 font-semibold {count ? '' : 'text-muted-foreground'}">{count}</span>
              <ChevronRight size={14} strokeWidth={1.8} aria-hidden="true" />
            </button>
          {:else}
            <p class="text-muted-foreground text-xs">Không có bảng nào tham chiếu tới bảng này.</p>
          {/each}
        {/if}
      </section>
    {/if}
  </div>
</aside>
