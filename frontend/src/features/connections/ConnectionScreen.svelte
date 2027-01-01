<script lang="ts">
  import { onMount } from "svelte";
  import { errorMessage } from "$lib/api";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import { connections } from "$lib/state/connections.svelte";
  import ConnectionForm from "./ConnectionForm.svelte";
  import ConnectionList from "./ConnectionList.svelte";
  import { emptyForm, formFrom } from "./form";

  let loadError = $state("");

  onMount(async () => {
    connections.open("");
    try {
      await connections.load();
    } catch (err) {
      loadError = errorMessage(err);
    }
  });

  const initial = $derived(connections.draft ?? (connections.selected ? formFrom(connections.selected) : emptyForm()));
</script>

<div class="flex h-screen">
  <ConnectionList />
  <main class="flex min-w-0 flex-1 justify-center overflow-y-auto px-12 py-10">
    <div class="w-full max-w-[1200px]">
      {#if loadError}
        <p role="alert" class="text-destructive mb-4">{loadError}</p>
      {/if}
      {#if connections.error}
        <p role="alert" class="text-destructive mb-4">{connections.error}</p>
      {/if}
      {#key connections.formKey}
        <ConnectionForm {initial} />
      {/key}
    </div>
  </main>
</div>

<AlertDialog.Root bind:open={() => connections.confirm !== null, (open) => !open && connections.cancelConfirm()}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>{connections.confirm?.title}</AlertDialog.Title>
      <AlertDialog.Description>{connections.confirm?.lines.join(" ")}</AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>{connections.confirm?.cancel}</AlertDialog.Cancel>
      <AlertDialog.Action variant="destructive" onclick={() => connections.acceptConfirm()}>{connections.confirm?.action}</AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
