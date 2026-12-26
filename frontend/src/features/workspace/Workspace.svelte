<script lang="ts">
  import { onMount } from "svelte";
  import type { ActiveSession } from "$lib/state/connections.svelte";
  import { workspace } from "$lib/state/workspace.svelte";
  import NavRail from "./NavRail.svelte";
  import ReferencePanel from "./ReferencePanel.svelte";
  import SchemaSidebar from "./SchemaSidebar.svelte";
  import TabStrip from "./TabStrip.svelte";
  import TableView from "./TableView.svelte";

  let { session }: { session: ActiveSession } = $props();

  onMount(() => {
    workspace.open(session);
  });
</script>

<div class="flex h-screen">
  <NavRail />
  <SchemaSidebar {session} />
  <main class="flex min-w-0 flex-1 flex-col">
    <TabStrip />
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
</div>
