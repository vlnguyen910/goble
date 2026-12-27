<script lang="ts">
  import { onMount } from "svelte";
  import { errorMessage } from "$lib/api";
  import { connections } from "$lib/state/connections.svelte";
  import ConnectionForm from "./ConnectionForm.svelte";
  import ConnectionList from "./ConnectionList.svelte";
  import { emptyForm, formFrom } from "./form";

  let loadError = $state("");

  onMount(async () => {
    connections.select("");
    try {
      await connections.load();
    } catch (err) {
      loadError = errorMessage(err);
    }
  });
</script>

<div class="flex h-screen">
  <ConnectionList />
  <main class="flex min-w-0 flex-1 justify-center overflow-y-auto px-12 py-10">
    <div class="w-full max-w-[1200px]">
      {#if loadError}
        <p role="alert" class="text-destructive mb-4">{loadError}</p>
      {/if}
      {#key connections.formKey}
        <ConnectionForm initial={connections.selected ? formFrom(connections.selected) : emptyForm()} />
      {/key}
    </div>
  </main>
</div>
