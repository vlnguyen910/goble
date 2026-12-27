<script lang="ts">
  import ArrowDown from "@lucide/svelte/icons/arrow-down";
  import ArrowUp from "@lucide/svelte/icons/arrow-up";
  import ChevronLeft from "@lucide/svelte/icons/chevron-left";
  import Plus from "@lucide/svelte/icons/plus";
  import X from "@lucide/svelte/icons/x";
  import ChevronRight from "@lucide/svelte/icons/chevron-right";
  import Search from "@lucide/svelte/icons/search";
  import { tick } from "svelte";
  import { errorMessage, isBinary, Op } from "$lib/api";
  import { Button } from "$lib/components/ui/button";
  import * as Select from "$lib/components/ui/select";
  import { queries } from "$lib/state/query.svelte";
  import { fkKey, isCopied, pageSize, rowKey, rowValues, workspace, type AddedRow, type TableTab } from "$lib/state/workspace.svelte";
  import FkLink from "./FkLink.svelte";
  import { formatCell, isNumeric, ops } from "./grid";
  import ProductionLock from "./ProductionLock.svelte";

  let { tab }: { tab: TableTab } = $props();

  const columns = $derived(tab.data?.columns ?? []);
  const rows = $derived((tab.data?.rows ?? []).map((r) => r ?? []));
  type GridRow = { added: AddedRow | null; cells: unknown[] };
  const gridRows: GridRow[] = $derived([
    ...rows.map((cells) => ({ added: null, cells })),
    ...tab.added.map((added) => ({ added, cells: added.base })),
  ]);
  const fks = $derived(tab.data?.foreign_keys ?? []);
  const fkColumns = $derived(new Set(fks.flatMap((fk) => fk.columns ?? [])));
  const fkIndex = (column: string) => fks.findIndex((fk) => fk.columns?.includes(column));
  const needsValue = $derived(tab.draft.op !== Op.OpNull && tab.draft.op !== Op.OpNotNull);
  const total = $derived(tab.data?.total ?? 0);

  const readOnly = $derived(workspace.readOnly || !tab.hasKey);

  type Pos = { row: number; col: number };
  let cursor = $state<Pos | null>(null);
  let editing = $state<(Pos & { value: string; initial: string }) | null>(null);
  let grid: HTMLTableElement | undefined = $state();

  $effect(() => {
    void tab.data;
    cursor = null;
    editing = null;
  });

  const canEdit = ({ added, cells }: GridRow, col: number) =>
    !readOnly && !columns[col].generated && !isBinary(cells[col]) && (added !== null || rowKey(columns, cells) !== null);

  type CellView = { value: unknown; changed: boolean; hint: string };

  function shown({ added, cells }: GridRow, col: number): CellView {
    const column = columns[col];
    const values = added?.values ?? tab.pendingFor(cells)?.values;
    if (values && column.name in values) return { value: values[column.name], changed: true, hint: "" };
    if (!added || isCopied(added, column)) return { value: cells[col], changed: false, hint: "" };
    const auto = column.is_pk || column.generated || column.default !== null;
    return { value: null, changed: false, hint: auto ? "DEFAULT" : column.nullable ? "NULL" : "bắt buộc" };
  }

  function setCell({ added, cells }: GridRow, col: number, value: string | null) {
    if (added) tab.setAddedCell(added, col, value);
    else tab.setCell(cells, col, value);
  }

  function resetCell(row: number, col: number) {
    const { added } = gridRows[row];
    editing = null;
    if (added) tab.resetAddedCell(added, col);
    focusCell({ row, col });
  }

  function focusNewRow() {
    const col = columns.findIndex((c) => !c.is_pk && !c.generated);
    moveTo(gridRows.length - 1, Math.max(0, col));
  }

  function addRow() {
    tab.addRow();
    focusNewRow();
  }

  function removeAdded(added: AddedRow) {
    editing = null;
    cursor = null;
    tab.removeAdded(added);
  }

  async function openInQuery() {
    try {
      queries.newTab(await tab.previewChanges());
      workspace.view = "query";
    } catch (err) {
      tab.saveError = errorMessage(err);
    }
  }

  async function focusCell({ row, col }: Pos) {
    await tick();
    grid?.querySelector<HTMLElement>(`[data-cell="${row}:${col}"]`)?.focus();
  }

  function moveTo(row: number, col: number) {
    if (!gridRows.length || !columns.length) return;
    cursor = { row: Math.max(0, Math.min(gridRows.length - 1, row)), col: Math.max(0, Math.min(columns.length - 1, col)) };
    focusCell(cursor);
  }

  function startEdit(row: number, col: number) {
    cursor = { row, col };
    if (!canEdit(gridRows[row], col)) return;
    const { value } = shown(gridRows[row], col);
    const text = value === null || value === undefined ? "" : String(value);
    editing = { row, col, value: text, initial: text };
  }

  function finishEdit(value: string | null | undefined, then: "stay" | "leave" | Pos = "stay") {
    if (!editing) return;
    const { row, col, initial } = editing;
    editing = null;
    if (value !== undefined && value !== initial) setCell(gridRows[row], col, value);
    if (typeof then === "object" && then.col >= 0 && then.col < columns.length) startEdit(then.row, then.col);
    else if (then !== "leave") focusCell({ row, col });
  }

  function onEditorKey(e: KeyboardEvent) {
    if (!editing) return;
    e.stopPropagation();
    if (e.key === "Enter") {
      e.preventDefault();
      finishEdit(editing.value);
    } else if (e.key === "Escape") {
      e.preventDefault();
      finishEdit(undefined);
    } else if (e.key === "Tab") {
      e.preventDefault();
      finishEdit(editing.value, { row: editing.row, col: editing.col + (e.shiftKey ? -1 : 1) });
    }
  }

  function onGridKey(e: KeyboardEvent) {
    if (!cursor || editing || !(e.target as HTMLElement).dataset.cell) return;
    const { row, col } = cursor;
    const moves: Record<string, [number, number]> = {
      ArrowUp: [row - 1, col],
      ArrowDown: [row + 1, col],
      ArrowLeft: [row, col - 1],
      ArrowRight: [row, col + 1],
    };
    if (e.key in moves) {
      e.preventDefault();
      moveTo(...moves[e.key]);
    } else if (e.key === "Enter" || e.key === "F2") {
      e.preventDefault();
      startEdit(row, col);
    }
  }

  function focusEditor(node: HTMLInputElement) {
    node.focus();
    node.select();
  }

  const cursorRow = $derived(cursor ? (gridRows[cursor.row] ?? null) : null);
  const cursorSaved = $derived(cursorRow && !cursorRow.added && rowKey(columns, cursorRow.cells) ? cursorRow.cells : null);
  const cursorDeleted = $derived(cursorSaved ? (tab.pendingFor(cursorSaved)?.deleted ?? false) : false);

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
    <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
    <table
      bind:this={grid}
      class="w-max min-w-full border-separate border-spacing-0 font-mono text-xs"
      onkeydown={onGridKey}
    >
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
        {#each gridRows as gridRow, i (i)}
          {const row = $derived(gridRow.cells)}
          {const added = $derived(gridRow.added)}
          {const deleted = $derived(!added && (tab.pendingFor(row)?.deleted ?? false))}
          <tr class="group">
            <td
              class="border-border h-[38px] border-r border-b px-2.5 text-right
                {deleted
                ? 'bg-destructive/10 text-destructive line-through'
                : added
                  ? 'bg-added px-1'
                  : 'text-faint group-hover:bg-hover'}"
            >
              {#if added}
                <button
                  type="button"
                  aria-label="Bỏ dòng mới"
                  title="Bỏ dòng mới"
                  class="text-destructive hover:bg-secondary focus-visible:outline-ring ml-auto flex size-7 items-center justify-center rounded-md focus-visible:outline-2"
                  onclick={() => removeAdded(added)}
                >
                  <X size={14} strokeWidth={1.8} aria-hidden="true" />
                </button>
              {:else}
                {tab.page * pageSize + i + 1}
              {/if}
            </td>
            {#each columns as column, c (column.name)}
              {const view = $derived(shown(gridRow, c))}
              {const cell = $derived(view.value)}
              {const empty = $derived(cell === null || cell === undefined)}
              {const fi = $derived(added || empty || view.changed ? -1 : fkIndex(column.name))}
              {const values = $derived(fi >= 0 ? rowValues(columns, row) : {})}
              {const isEditing = $derived(editing?.row === i && editing?.col === c)}
              <td
                data-cell="{i}:{c}"
                tabindex={cursor?.row === i && cursor?.col === c ? 0 : -1}
                class="border-border focus:outline-ring h-[38px] max-w-80 scroll-mt-14 border-r border-b px-2.5 focus:-outline-offset-2 focus:outline-2
                  {isEditing ? 'px-1' : ''}
                  {deleted
                  ? 'bg-destructive/10 text-destructive line-through'
                  : view.changed
                    ? `bg-pending text-warning outline-warning outline-1 -outline-offset-1 ${empty ? 'italic' : isNumeric(column.type) ? 'text-right' : ''}`
                    : `${added ? 'bg-added' : 'group-hover:bg-hover'} ${empty || isBinary(cell) ? 'text-faint italic' : fkColumns.has(column.name) ? 'text-fk' : isNumeric(column.type) ? 'text-warning text-right' : 'text-foreground'}`}"
                title={view.hint || empty ? undefined : formatCell(cell)}
                onclick={() => (cursor = { row: i, col: c })}
                ondblclick={() => startEdit(i, c)}
              >
                {#if isEditing && editing}
                  <div class="flex items-center gap-1">
                    <input
                      aria-label="Giá trị mới của {column.name}"
                      autocomplete="off"
                      spellcheck={false}
                      class="bg-background ring-ring text-foreground min-w-24 flex-1 rounded-sm px-1.5 py-1 font-mono text-xs ring-1 outline-none"
                      bind:value={editing.value}
                      {@attach focusEditor}
                      onkeydown={onEditorKey}
                      onblur={() => editing?.row === i && editing.col === c && finishEdit(editing.value, "leave")}
                    />
                    {#if column.nullable}
                      <button
                        type="button"
                        class="text-faint hover:text-foreground border-input rounded-sm border px-1 text-[10px]"
                        onmousedown={(e) => e.preventDefault()}
                        onclick={() => finishEdit(null)}>NULL</button
                      >
                    {/if}
                    {#if added && column.name in added.values}
                      <button
                        type="button"
                        class="text-faint hover:text-foreground border-input rounded-sm border px-1 text-[10px]"
                        onmousedown={(e) => e.preventDefault()}
                        onclick={() => resetCell(i, c)}>{isCopied(added, column) ? "Bản gốc" : "Bỏ trống"}</button
                      >
                    {/if}
                  </div>
                {:else if fi >= 0 && fkKey(fks[fi], values)}
                  <div class="flex">
                    <FkLink
                      label={formatCell(cell)}
                      title="Mở dòng {fks[fi].ref_table} được tham chiếu"
                      pressed={tab.trail.length > 0 && tab.source === `${i}:${fi}`}
                      onclick={() => tab.openRef(fks[fi], values, `${i}:${fi}`)}
                    />
                  </div>
                {:else}
                  <div class="truncate">{view.hint || formatCell(cell)}</div>
                {/if}
              </td>
            {/each}
          </tr>
        {/each}
      </tbody>
    </table>
    {#if gridRows.length === 0}
      <p class="text-muted-foreground p-4 font-sans">
        {tab.filters.length ? "Không có dòng nào khớp bộ lọc." : "Bảng chưa có dòng nào."}
      </p>
    {/if}
  {:else}
    <p class="text-muted-foreground p-4">Đang tải…</p>
  {/if}
</div>

<div class="border-input bg-card flex flex-none flex-wrap items-center gap-3 border-t px-3 py-2">
  <ProductionLock />
  {#if tab.data && !tab.hasKey}
    <span class="text-muted-foreground text-xs">Bảng không có khoá chính nên chỉ đọc.</span>
  {:else if !readOnly && tab.data}
    <Button variant="outline" class="h-[30px] gap-1.5 pr-3 pl-2 text-xs" disabled={tab.saving} onclick={addRow}>
      <Plus size={14} strokeWidth={1.8} aria-hidden="true" />Thêm dòng
    </Button>
    <Button
      variant="outline"
      class="h-[30px] px-3 text-xs"
      disabled={tab.saving || !cursorSaved || cursorDeleted}
      onclick={() => {
        if (!cursorSaved) return;
        tab.duplicateRow(cursorSaved);
        focusNewRow();
      }}
    >
      Nhân bản dòng
    </Button>
    <Button
      variant="outline"
      class="h-[30px] px-3 text-xs"
      disabled={tab.saving || !cursorSaved}
      onclick={() => cursorSaved && tab.toggleDelete(cursorSaved)}
    >
      {cursorDeleted ? "Bỏ xoá dòng" : "Xoá dòng"}
    </Button>
  {/if}
  {#if tab.changeCount}
    <span class="text-warning text-xs">{tab.changeCount} thay đổi chưa lưu</span>
    <Button variant="outline" class="h-[30px] px-3 text-xs" onclick={() => tab.discardChanges()}>Huỷ tất cả</Button>
    <Button variant="outline" class="h-[30px] px-3 text-xs" title="Xem SQL của các thay đổi trong màn Query" onclick={openInQuery}>
      Xem SQL
    </Button>
    <Button
      class="bg-success text-crust hover:bg-success/90 h-[30px] px-3 text-xs font-semibold"
      disabled={tab.saving}
      onclick={() => tab.saveChanges()}
    >
      {tab.saving ? "Đang lưu…" : "Commit"}
    </Button>
    {#if tab.saveError}
      <span role="alert" class="text-destructive max-w-xl truncate text-xs" title={tab.saveError}>
        Không lưu được: {tab.saveError}
      </span>
    {/if}
  {:else if tab.notice}
    <span class="text-success text-xs">{tab.notice}</span>
  {/if}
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
