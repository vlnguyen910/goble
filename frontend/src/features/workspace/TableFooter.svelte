<script lang="ts">
  import ChevronLeft from "@lucide/svelte/icons/chevron-left";
  import ChevronRight from "@lucide/svelte/icons/chevron-right";
  import Plus from "@lucide/svelte/icons/plus";
  import { errorMessage } from "$lib/api";
  import { Button } from "$lib/components/ui/button";
  import { queries } from "$lib/state/query.svelte";
  import type { TableTab } from "$lib/state/table.svelte";
  import { workspace } from "$lib/state/workspace.svelte";
  import ProductionLock from "./ProductionLock.svelte";

  type Props = { tab: TableTab; readOnly: boolean; selected: unknown[] | null; onrowadded: () => void };

  let { tab, readOnly, selected, onrowadded }: Props = $props();

  const deleted = $derived(selected ? (tab.pendingFor(selected)?.deleted ?? false) : false);

  function addRow() {
    tab.addRow();
    onrowadded();
  }

  async function openInQuery() {
    try {
      queries.newTab(await tab.previewChanges());
      workspace.view = "query";
    } catch (err) {
      tab.saveError = errorMessage(err);
    }
  }
</script>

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
      disabled={tab.saving || !selected || deleted}
      onclick={() => {
        if (!selected) return;
        tab.duplicateRow(selected);
        onrowadded();
      }}
    >
      Nhân bản dòng
    </Button>
    <Button
      variant="outline"
      class="h-[30px] px-3 text-xs"
      disabled={tab.saving || !selected}
      onclick={() => selected && tab.toggleDelete(selected)}
    >
      {deleted ? "Bỏ xoá dòng" : "Xoá dòng"}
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
    {tab.total} dòng · trang {tab.page + 1}/{tab.pages}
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
