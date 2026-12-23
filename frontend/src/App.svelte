<script lang="ts">
  import { connections } from "$lib/state/connections.svelte";
  import ConnectionScreen from "./features/connections/ConnectionScreen.svelte";
  import Workspace from "./features/workspace/Workspace.svelte";
</script>

{#if connections.active}
  <Workspace session={connections.active} />
{:else}
  <ConnectionScreen />
{/if}
