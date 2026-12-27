<script lang="ts">
  import Table2 from "@lucide/svelte/icons/table-2";
  import { onMount } from "svelte";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import type { ActiveSession } from "$lib/state/connections.svelte";
  import { queries } from "$lib/state/query.svelte";
  import { workspace } from "$lib/state/workspace.svelte";
  import QueryView from "../query/QueryView.svelte";
  import NavRail from "./NavRail.svelte";
  import ReferencePanel from "./ReferencePanel.svelte";
  import SchemaSidebar from "./SchemaSidebar.svelte";
  import TabStrip from "./TabStrip.svelte";
  import TableView from "./TableView.svelte";

  let { session }: { session: ActiveSession } = $props();

  onMount(() => {
    workspace.open(session);
    queries.open(session);
  });
</script>

<div class="flex h-screen">
  <NavRail />
  {#if workspace.view === "query"}
    <QueryView {session} />
  {:else}
    <SchemaSidebar {session} />
    <main class="flex min-w-0 flex-1 flex-col">
      <TabStrip
        label="Bảng đang mở"
        icon={Table2}
        tabs={workspace.tabs.map((t) => ({ key: t.key, title: t.key, dirty: t.changeCount > 0 }))}
        activeKey={workspace.activeKey}
        onselect={(key) => (workspace.activeKey = key)}
        onclose={(key) => workspace.closeTab(key)}
      />
      {#if workspace.active}
        {#key workspace.active.key}
          <TableView tab={workspace.active} />
        {/key}
      {:else}
        <p class="text-muted-foreground m-auto">Chọn một bảng ở sidebar để xem dữ liệu.</p>
      {/if}
    </main>
    {#if workspace.active?.trail.length}
      <ReferencePanel tab={workspace.active} />
    {/if}
  {/if}
</div>

<AlertDialog.Root bind:open={() => workspace.confirm !== null, (open) => !open && (workspace.confirm = null)}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>{workspace.confirm?.title}</AlertDialog.Title>
      <AlertDialog.Description>{workspace.confirm?.lines.join(" ")}</AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>{workspace.confirm?.cancel}</AlertDialog.Cancel>
      <AlertDialog.Action variant="destructive" onclick={() => workspace.acceptConfirm()}>{workspace.confirm?.action}</AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
