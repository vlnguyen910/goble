<script lang="ts">
  import { connections } from "$lib/state/connections.svelte";
  import ConnectionScreen from "./features/connections/ConnectionScreen.svelte";
  import Workspace from "./features/workspace/Workspace.svelte";

  function onContextMenu(e: MouseEvent) {
    if (e.defaultPrevented) return;
    const target = e.target;
    if (target instanceof HTMLElement && target.closest("input, textarea, [contenteditable='true'], .cm-editor")) return;
    e.preventDefault();
  }
</script>

<svelte:window oncontextmenu={onContextMenu} />

{#if connections.active}
  <Workspace session={connections.active} />
{:else}
  <ConnectionScreen />
{/if}
