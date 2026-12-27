<script lang="ts">
  import Code from "@lucide/svelte/icons/code";
  import Play from "@lucide/svelte/icons/play";
  import Square from "@lucide/svelte/icons/square";
  import { onMount } from "svelte";
  import { ExportFormat } from "$lib/api";
  import { Button } from "$lib/components/ui/button";
  import type { ActiveSession } from "$lib/state/connections.svelte";
  import { queries } from "$lib/state/query.svelte";
  import ProductionLock from "../workspace/ProductionLock.svelte";
  import TabStrip from "../workspace/TabStrip.svelte";
  import { describeResult } from "./format";
  import NameDialog from "./NameDialog.svelte";
  import QuerySidebar from "./QuerySidebar.svelte";
  import ResultPane from "./ResultPane.svelte";
  import SqlEditor from "./SqlEditor.svelte";

  let { session }: { session: ActiveSession } = $props();

  const tab = $derived(queries.active);
  const defaultSchema = $derived({ postgres: "public", sqlite: "main" }[session.driver] ?? session.database);
  const canExport = $derived(!!tab?.result?.columns?.length && !tab.result.error);

  const tone = { ok: "text-success", error: "text-destructive", info: "text-muted-foreground" };
  const segment =
    "focus-visible:outline-ring text-subtext aria-pressed:bg-input aria-pressed:text-foreground h-[26px] rounded-[5px] px-2.5 text-xs font-medium focus-visible:outline-2 disabled:opacity-60 aria-pressed:font-semibold";

  onMount(() => {
    queries.loadSchema();
    if (!queries.tabs.length) queries.newTab();
  });

  function onKey(e: KeyboardEvent) {
    if (!(e.ctrlKey || e.metaKey) || e.shiftKey || e.altKey) return;
    if (e.key === "t") {
      e.preventDefault();
      queries.newTab();
    } else if (e.key === "s") {
      e.preventDefault();
      if (tab) queries.save(tab);
    }
  }
</script>

<svelte:window onkeydown={onKey} />

<QuerySidebar {session} />
<main class="flex min-w-0 flex-1 flex-col">
  <TabStrip
    label="Query đang mở"
    icon={Code}
    tabs={queries.tabs.map((t) => ({ key: t.id, title: t.title, dirty: t.dirty }))}
    activeKey={queries.activeId}
    onselect={(id) => (queries.activeId = id)}
    onclose={(id) => queries.closeTab(id)}
    onadd={() => queries.newTab()}
  />
  {#if tab}
    <section aria-label="Soạn SQL" class="min-h-[140px] flex-[9_1_0] overflow-hidden">
      {#key tab.id}
        <SqlEditor {tab} driver={session.driver} schema={queries.schema} {defaultSchema} />
      {/key}
    </section>

    <div class="border-border flex flex-none flex-wrap items-center gap-2 border-y px-3 py-2.5">
      <div role="group" aria-label="Chế độ commit" class="bg-crust flex gap-0.5 rounded-[7px] p-[3px]">
        <button
          type="button"
          class={segment}
          aria-pressed={!tab.manual}
          disabled={tab.running || tab.inTx}
          title={tab.inTx ? "Commit hoặc rollback trước khi đổi chế độ" : undefined}
          onclick={() => (tab.manual = false)}>Auto commit</button
        >
        <button type="button" class={segment} aria-pressed={tab.manual} disabled={tab.running} onclick={() => (tab.manual = true)}>
          Thủ công
        </button>
      </div>
      <span role="status" class="min-w-0 truncate text-xs {tone[tab.message.tone]}" title={tab.message.text}>{tab.message.text}</span>
      <span class="flex-1"></span>
      <Button variant="outline" class="h-8 px-3 text-xs font-semibold" title="Ctrl+S" onclick={() => queries.save(tab)}>Lưu</Button>
      {#if tab.running}
        <Button variant="outline" class="h-8 gap-1.5 px-3.5 text-xs font-semibold" onclick={() => tab.cancel()}>
          <Square size={11} fill="currentColor" aria-hidden="true" />Dừng
        </Button>
      {:else}
        <Button class="h-8 gap-1.5 px-3.5 text-xs font-semibold" title="Ctrl+Enter" disabled={tab.finishing} onclick={() => tab.run()}>
          <Play size={12} fill="currentColor" aria-hidden="true" />{tab.selection.trim() ? "Chạy phần chọn" : "Chạy"}
        </Button>
      {/if}
    </div>

    <ResultPane {tab} />

    <div class="border-input bg-card flex min-h-[51px] flex-none flex-wrap items-center gap-3 border-t px-3 py-2.5">
      <ProductionLock />
      {#if tab.exporting}
        <Button variant="outline" class="h-[30px] px-3 text-xs" onclick={() => tab.cancelExport()}>Dừng xuất</Button>
      {:else if canExport}
        <Button variant="outline" class="h-[30px] px-3 text-xs" onclick={() => tab.export(ExportFormat.ExportCSV)}>Xuất CSV</Button>
        <Button variant="outline" class="h-[30px] px-3 text-xs" onclick={() => tab.export(ExportFormat.ExportJSON)}>Xuất JSON</Button>
      {/if}
      {#if tab.inTx}
        <span class="text-warning text-xs">Transaction đang mở</span>
        <Button
          class="bg-success text-crust hover:bg-success/90 h-[30px] px-3 text-xs font-semibold"
          disabled={tab.running || tab.finishing}
          onclick={tab.commit}>Commit</Button
        >
        <Button variant="outline" class="h-[30px] px-3 text-xs" disabled={tab.running || tab.finishing} onclick={tab.rollback}>
          Rollback
        </Button>
      {/if}
      <span class="text-muted-foreground ml-auto font-mono text-[11px]">
        {tab.result ? describeResult(tab.result) : "Chưa có dữ liệu"}
      </span>
    </div>
  {:else}
    <div class="m-auto flex flex-col items-center gap-3">
      <p class="text-muted-foreground">Chưa mở query nào.</p>
      <Button variant="outline" class="h-8 px-3 text-xs" onclick={() => queries.newTab()}>Query mới</Button>
    </div>
  {/if}
</main>

{#if queries.naming}
  <NameDialog request={queries.naming} />
{/if}
