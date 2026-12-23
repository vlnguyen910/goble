<script lang="ts">
  import { onMount } from "svelte";
  import { ConnectionService, errorMessage, type SavedConn } from "./lib/api";

  let conns: SavedConn[] = $state([]);
  let error = $state("");

  onMount(async () => {
    try {
      conns = (await ConnectionService.List()) ?? [];
    } catch (err) {
      error = errorMessage(err);
    }
  });
</script>

<main>
  <h1>goble</h1>
  {#if error}
    <p class="error">{error}</p>
  {:else if conns.length === 0}
    <p>No saved connections.</p>
  {:else}
    <ul>
      {#each conns as c (c.id)}
        <li>{c.name} <small>{c.driver}</small></li>
      {/each}
    </ul>
  {/if}
</main>
