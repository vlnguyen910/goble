<script lang="ts">
  import { isBinary } from "$lib/api";
  import type { QueryTab } from "$lib/state/query.svelte";
  import { formatCell, isNumeric } from "../workspace/grid";

  let { tab }: { tab: QueryTab } = $props();

  const result = $derived(tab.result);
  const columns = $derived(result?.columns ?? []);
  const rows = $derived(result?.rows ?? []);

  const shortcuts = [
    ["Chạy tất cả hoặc phần đang chọn", "Ctrl", "Enter"],
    ["Gợi ý theo schema", "Ctrl", "Space"],
    ["Query mới", "Ctrl", "T"],
    ["Lưu query", "Ctrl", "S"],
    ["Tìm trong query", "Ctrl", "F"],
  ];
</script>

<section aria-label="Kết quả" class="flex min-h-[180px] flex-[11_1_0] flex-col">
  {#if tab.results.length > 1}
    <div role="tablist" aria-label="Kết quả từng câu" class="border-border flex flex-none gap-1 overflow-x-auto border-b px-3 py-1.5">
      {#each tab.results as r, i (i)}
        <button
          type="button"
          role="tab"
          aria-selected={i === tab.activeResult}
          title={r.sql}
          class="focus-visible:outline-ring aria-selected:bg-secondary h-7 max-w-48 flex-none truncate rounded-md px-2.5 font-mono text-[11px] focus-visible:outline-2 {r.error
            ? 'text-destructive'
            : 'text-subtext aria-selected:text-foreground'}"
          onclick={() => (tab.activeResult = i)}>{i + 1}. {r.sql.replace(/\s+/g, " ")}</button
        >
      {/each}
    </div>
  {/if}

  <div class="min-h-0 flex-1 overflow-auto">
    {#if !result}
      <div class="flex min-h-full flex-col items-center justify-center gap-5 p-6">
        <p>Chạy query để xem kết quả ở đây.</p>
        <dl class="flex flex-col gap-2.5 text-xs">
          {#each shortcuts as [label, ...keys] (label)}
            <div class="flex items-center gap-3">
              <dt class="text-muted-foreground w-52 text-right">{label}</dt>
              <dd class="flex gap-1">
                {#each keys as key (key)}
                  <kbd class="border-input bg-card rounded-sm border px-1.5 py-0.5 font-mono text-[11px]">{key}</kbd>
                {/each}
              </dd>
            </div>
          {/each}
        </dl>
      </div>
    {:else if result.error}
      <p role="alert" class="text-destructive p-4 font-mono text-xs whitespace-pre-wrap">{result.error}</p>
    {:else if columns.length}
      <table class="w-max min-w-full border-separate border-spacing-0 font-mono text-xs">
        <thead class="sticky top-0 z-10">
          <tr>
            <th scope="col" class="bg-card border-b-input border-r-border w-12 border-r border-b px-2.5 py-[7px] text-left align-top">#</th>
            {#each columns as column, c (c)}
              <th scope="col" class="bg-card border-b-input border-r-border border-r border-b px-2.5 py-[7px] text-left whitespace-nowrap">
                <div class="font-semibold">{column.name}</div>
                <div class="text-faint text-[10px] font-normal">{column.type.toLowerCase() || " "}</div>
              </th>
            {/each}
          </tr>
        </thead>
        <tbody>
          {#each rows as row, i (i)}
            <tr class="group">
              <td class="border-border text-faint group-hover:bg-hover h-[38px] border-r border-b px-2.5 text-right">{i + 1}</td>
              {#each columns as column, c (c)}
                {const cell = $derived(row?.[c])}
                {const faint = $derived(cell === null || isBinary(cell))}
                <td
                  title={faint ? undefined : formatCell(cell)}
                  class="border-border group-hover:bg-hover h-[38px] max-w-96 truncate border-r border-b px-2.5 {faint
                    ? 'text-faint italic'
                    : isNumeric(column.type)
                      ? 'text-warning text-right'
                      : ''}">{formatCell(cell)}</td
                >
              {/each}
            </tr>
          {/each}
        </tbody>
      </table>
      {#if !rows.length}
        <p class="text-muted-foreground p-4">Query không trả về dòng nào.</p>
      {/if}
    {:else}
      <p class="text-muted-foreground p-4">
        {result.affected === null ? "Câu lệnh đã chạy, không có kết quả trả về." : `${result.affected} dòng bị ảnh hưởng.`}
      </p>
    {/if}
  </div>
</section>
