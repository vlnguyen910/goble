<script lang="ts">
  import Search from "@lucide/svelte/icons/search";
  import { Op } from "$lib/api";
  import { Button } from "$lib/components/ui/button";
  import * as Select from "$lib/components/ui/select";
  import { needsValue, type TableTab } from "$lib/state/table.svelte";
  import { ops } from "./grid";

  let { tab }: { tab: TableTab } = $props();

  const columns = $derived(tab.data?.columns ?? []);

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

  {#if needsValue(tab.draft.op)}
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
