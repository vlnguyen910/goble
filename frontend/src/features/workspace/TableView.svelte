<script lang="ts">
  import ArrowDown from "@lucide/svelte/icons/arrow-down";
  import ArrowUp from "@lucide/svelte/icons/arrow-up";
  import ChevronLeft from "@lucide/svelte/icons/chevron-left";
  import ChevronRight from "@lucide/svelte/icons/chevron-right";
  import Search from "@lucide/svelte/icons/search";
  import { isBinary, Op } from "$lib/api";
  import { Button } from "$lib/components/ui/button";
  import * as Select from "$lib/components/ui/select";
  import { fkKey, pageSize, rowValues, type TableTab } from "$lib/state/workspace.svelte";
  import FkLink from "./FkLink.svelte";
  import { formatCell, isNumeric, ops } from "./grid";

  let { tab }: { tab: TableTab } = $props();

  const columns = $derived(tab.data?.columns ?? []);
  const rows = $derived(tab.data?.rows ?? []);
  const fks = $derived(tab.data?.foreign_keys ?? []);
  const fkColumns = $derived(new Set(fks.flatMap((fk) => fk.columns ?? [])));
  const fkIndex = (column: string) => fks.findIndex((fk) => fk.columns?.includes(column));
  const needsValue = $derived(tab.draft.op !== Op.OpNull && tab.draft.op !== Op.OpNotNull);
  const total = $derived(tab.data?.total ?? 0);

  const control = "bg-card dark:bg-card h-8 font-mono text-xs data-[size=default]:h-8";
</script>

<form
  class="border-border flex flex-none flex-wrap items-center gap-2 border-b px-3 py-2.5"
  onsubmit={(e) => {
    e.preventDefault();
    tab.applyFilter();
  }}
>
  <Select.Root type="single" bind:value={() => tab.draft.column, (v) => (tab.draft.column = v)}>
    <Select.Trigger aria-label="Cột lọc" class="{control} max-w-56">
      <span class="truncate">{tab.draft.column || "Chọn cột"}</span>
    </Select.Trigger>
    <Select.Content>
      {#each columns as column (column.name)}
        <Select.Item value={column.name} label={column.name} class="font-mono text-xs" />
      {/each}
    </Select.Content>
  </Select.Root>

  <Select.Root type="single" bind:value={() => tab.draft.op, (v) => (tab.draft.op = v as Op)}>
    <Select.Trigger aria-label="Phép so sánh" class={control}>
      {ops.find((o) => o.value === tab.draft.op)?.label}
    </Select.Trigger>
    <Select.Content>
      {#each ops as op (op.value)}
        <Select.Item value={op.value} label={op.label} class="font-mono text-xs" />
      {/each}
    </Select.Content>
  </Select.Root>

  {#if needsValue}
    <input
      aria-label="Giá trị lọc"
      placeholder="Nhập giá trị…"
      autocomplete="off"
      spellcheck={false}
      class="border-input bg-card focus-visible:outline-ring h-8 min-w-[120px] flex-1 rounded-md border px-2.5 font-mono text-xs focus-visible:outline-2"
      bind:value={tab.draft.value}
    />
  {:else}
    <div class="flex-1"></div>
  {/if}

  <Button type="submit" class="h-8 gap-1.5 px-3.5 text-xs font-semibold">
    <Search size={14} strokeWidth={1.8} aria-hidden="true" />Lọc
  </Button>
  {#if tab.filters.length}
    <Button type="button" variant="outline" class="h-8 px-3 text-xs" onclick={() => tab.clearFilter()}>Bỏ lọc</Button>
  {/if}
  {#if tab.filters.length}
    <div class="flex w-full flex-wrap items-center gap-1.5 text-xs">
      <span class="text-muted-foreground">Đang lọc:</span>
      {#each tab.filters as f, i (i)}
        <span class="border-input rounded-full border px-2 py-0.5 font-mono">
          {f.column}
          {ops.find((o) => o.value === f.op)?.label}
          {f.value}
        </span>
      {/each}
    </div>
  {/if}
</form>

<div class="relative min-h-0 flex-1 overflow-auto">
  {#if tab.error}
    <p role="alert" class="text-destructive p-4 text-xs">{tab.error}</p>
  {:else if tab.data}
    <table class="w-max min-w-full border-separate border-spacing-0 font-mono text-xs">
      <thead class="sticky top-0 z-10">
        <tr>
          <th scope="col" class="bg-card border-input border-border w-12 border-r border-b px-2.5 py-[7px]"></th>
          {#each columns as column (column.name)}
            {const fk = $derived(fkColumns.has(column.name))}
            {const sorted = $derived(tab.sort?.column === column.name ? tab.sort : null)}
            <th
              scope="col"
              aria-sort={sorted ? (sorted.desc ? "descending" : "ascending") : undefined}
              class="bg-card border-b-input border-r-border border-r border-b p-0 text-left align-top font-normal"
            >
              <button
                type="button"
                title="Sắp xếp theo {column.name}"
                class="hover:bg-hover focus-visible:outline-ring flex w-full min-w-24 items-start gap-2 px-2.5 py-[7px] text-left focus-visible:-outline-offset-2 focus-visible:outline-2"
                onclick={() => tab.toggleSort(column.name)}
              >
                <span class="flex min-w-0 flex-1 flex-col">
                  <span class="truncate font-semibold {column.is_pk ? 'text-key' : fk ? 'text-fk' : 'text-foreground'}">
                    {column.name}
                  </span>
                  <span class="text-faint truncate text-[10px]">
                    {[column.type, column.is_pk && "PK", fk && "FK"].filter(Boolean).join(" · ") || " "}
                  </span>
                </span>
                {#if sorted?.desc}
                  <ArrowDown size={13} strokeWidth={1.8} class="text-primary mt-0.5" aria-label="giảm dần" />
                {:else if sorted}
                  <ArrowUp size={13} strokeWidth={1.8} class="text-primary mt-0.5" aria-label="tăng dần" />
                {/if}
              </button>
            </th>
          {/each}
        </tr>
      </thead>
      <tbody>
        {#each rows as row, i (i)}
          <tr class="group">
            <td class="text-faint group-hover:bg-hover border-border h-[38px] border-r border-b px-2.5 text-right">
              {tab.page * pageSize + i + 1}
            </td>
            {#each columns as column, c (column.name)}
              {const cell = $derived(row?.[c])}
              {const empty = $derived(cell === null || cell === undefined)}
              {const fi = $derived(empty ? -1 : fkIndex(column.name))}
              {const values = $derived(fi >= 0 ? rowValues(columns, row) : {})}
              <td
                class="group-hover:bg-hover border-border h-[38px] max-w-80 border-r border-b px-2.5
                  {empty || isBinary(cell) ? 'text-faint italic' : fkColumns.has(column.name) ? 'text-fk' : isNumeric(column.type) ? 'text-warning text-right' : 'text-foreground'}"
                title={empty ? undefined : formatCell(cell)}
              >
                {#if fi >= 0 && fkKey(fks[fi], values)}
                  <div class="flex">
                    <FkLink
                      label={formatCell(cell)}
                      title="Mở dòng {fks[fi].ref_table} được tham chiếu"
                      pressed={tab.trail.length > 0 && tab.source === `${i}:${fi}`}
                      onclick={() => tab.openRef(fks[fi], values, `${i}:${fi}`)}
                    />
                  </div>
                {:else}
                  <div class="truncate">{formatCell(cell)}</div>
                {/if}
              </td>
            {/each}
          </tr>
        {/each}
      </tbody>
    </table>
    {#if rows.length === 0}
      <p class="text-muted-foreground p-4 font-sans">
        {tab.filters.length ? "Không có dòng nào khớp bộ lọc." : "Bảng chưa có dòng nào."}
      </p>
    {/if}
  {:else}
    <p class="text-muted-foreground p-4">Đang tải…</p>
  {/if}
</div>

<div class="border-input bg-card flex flex-none flex-wrap items-center gap-3 border-t px-3 py-2">
  {#if tab.loading && tab.data}
    <span class="text-muted-foreground text-xs">Đang tải…</span>
  {/if}
  <span class="text-muted-foreground ml-auto font-mono text-[11px]">
    {total} dòng · trang {tab.page + 1}/{tab.pages}
  </span>
  <div class="flex gap-1">
    <Button
      variant="outline"
      size="icon"
      class="size-[30px]"
      aria-label="Trang trước"
      disabled={tab.page === 0 || tab.loading}
      onclick={() => tab.goTo(tab.page - 1)}
    >
      <ChevronLeft size={15} strokeWidth={1.8} aria-hidden="true" />
    </Button>
    <Button
      variant="outline"
      size="icon"
      class="size-[30px]"
      aria-label="Trang sau"
      disabled={tab.page >= tab.pages - 1 || tab.loading}
      onclick={() => tab.goTo(tab.page + 1)}
    >
      <ChevronRight size={15} strokeWidth={1.8} aria-hidden="true" />
    </Button>
  </div>
</div>
