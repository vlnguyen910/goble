<script lang="ts">
  import ArrowDown from "@lucide/svelte/icons/arrow-down";
  import ArrowUp from "@lucide/svelte/icons/arrow-up";
  import X from "@lucide/svelte/icons/x";
  import { tick } from "svelte";
  import { isBinary } from "$lib/api";
  import { fkKey, isCopied, pageSize, rowKey, rowValues, type AddedRow, type TableTab } from "$lib/state/table.svelte";
  import { workspace } from "$lib/state/workspace.svelte";
  import FilterBar from "./FilterBar.svelte";
  import FkLink from "./FkLink.svelte";
  import { formatCell, isNumeric } from "./grid";
  import TableFooter from "./TableFooter.svelte";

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

  const readOnly = $derived(workspace.readOnly || !tab.hasKey);

  type Pos = { row: number; col: number };
  let cursor = $state<Pos | null>(null);
  let highlightRow = $state<number | null>(null);
  let highlightCol = $state<number | null>(null);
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

  function removeAdded(added: AddedRow) {
    editing = null;
    cursor = null;
    tab.removeAdded(added);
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

  function onWindowKey(e: KeyboardEvent) {
    if (e.key !== "Escape" || e.defaultPrevented || editing) return;
    const target = e.target instanceof HTMLElement ? e.target : null;
    if (target?.closest('[role="dialog"], [role="alertdialog"], [role="menu"]')) return;
    if (highlightRow === null && highlightCol === null) return;
    e.preventDefault();
    highlightRow = null;
    highlightCol = null;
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
</script>

<svelte:window onkeydown={onWindowKey} />

<FilterBar {tab} />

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
          {#each columns as column, c (column.name)}
            {const fk = $derived(fkColumns.has(column.name))}
            {const sorted = $derived(tab.sort?.column === column.name ? tab.sort : null)}
            {const activeCol = $derived(highlightCol === c)}
            <th
              scope="col"
              aria-sort={sorted ? (sorted.desc ? "descending" : "ascending") : undefined}
              class="bg-card border-r-border border-r border-b p-0 text-left align-top font-normal {activeCol
                ? 'cell-col border-b-primary'
                : 'border-b-input'}"
            >
              <button
                type="button"
                title="Sắp xếp theo {column.name}"
                class="hover:bg-hover focus-visible:outline-ring flex w-full min-w-24 items-start gap-2 px-2.5 py-[7px] text-left focus-visible:-outline-offset-2 focus-visible:outline-2"
                onclick={() => {
                  highlightCol = c;
                  highlightRow = null;
                  tab.toggleSort(column.name);
                }}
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
          {const activeRow = $derived(highlightRow === i)}
          <tr class="group">
            <td
              class="border-border h-[38px] border-r border-b px-2.5 text-right
                {deleted
                ? 'bg-destructive/10 text-destructive line-through'
                : added
                  ? 'bg-added px-1'
                  : 'text-faint group-hover:bg-hover'}
                {activeRow ? 'cell-row' : ''}"
              onclick={(e) => {
                if ((e.target as HTMLElement).closest("button")) return;
                highlightRow = i;
                highlightCol = null;
              }}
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
              {const activeCol = $derived(highlightCol === c)}
              <td
                data-cell="{i}:{c}"
                tabindex={cursor?.row === i && cursor?.col === c ? 0 : -1}
                class="border-border focus:outline-ring h-[38px] max-w-80 scroll-mt-14 border-r border-b px-2.5 focus:-outline-offset-2 focus:outline-2
                  {isEditing ? 'px-1' : ''}
                  {deleted
                  ? 'bg-destructive/10 text-destructive line-through'
                  : view.changed
                    ? `bg-pending text-warning outline-warning outline-1 -outline-offset-1 ${empty ? 'italic' : isNumeric(column.type) ? 'text-right' : ''}`
                    : `${added ? 'bg-added' : 'group-hover:bg-hover'} ${empty || isBinary(cell) ? 'text-faint italic' : fkColumns.has(column.name) ? 'text-fk' : isNumeric(column.type) ? 'text-warning text-right' : 'text-foreground'}`}
                  {activeRow && activeCol ? 'cell-row cell-col' : activeRow ? 'cell-row' : activeCol ? 'cell-col' : ''}"
                title={view.hint || empty ? undefined : formatCell(cell)}
                onclick={(e) => {
                  if (editing?.row === i && editing?.col === c) return;
                  if ((e.target as HTMLElement).closest("input, textarea")) return;
                  cursor = { row: i, col: c };
                  highlightRow = null;
                  highlightCol = null;
                  focusCell(cursor);
                }}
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

<TableFooter {tab} {readOnly} selected={cursorSaved} onrowadded={focusNewRow} />

<style>
  .cell-row {
    box-shadow:
      inset 0 1px 0 0 var(--mauve),
      inset 0 -1px 0 0 var(--mauve);
  }

  .cell-col {
    box-shadow:
      inset 1px 0 0 0 var(--mauve),
      inset -1px 0 0 0 var(--mauve);
  }

  .cell-row.cell-col {
    box-shadow:
      inset 0 1px 0 0 var(--mauve),
      inset 0 -1px 0 0 var(--mauve),
      inset 1px 0 0 0 var(--mauve),
      inset -1px 0 0 0 var(--mauve);
  }
</style>
