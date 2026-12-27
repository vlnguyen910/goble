<script lang="ts">
  import { untrack } from "svelte";
  import { errorMessage } from "$lib/api";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { queries, type NameRequest } from "$lib/state/query.svelte";

  let { request }: { request: NameRequest } = $props();

  let name = $state(untrack(() => request.name));
  let error = $state("");
  let busy = $state(false);
  let input: HTMLInputElement | null = $state(null);

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    if (busy || !name.trim()) return;
    busy = true;
    try {
      await request.submit(name.trim());
      queries.naming = null;
    } catch (err) {
      error = errorMessage(err);
    } finally {
      busy = false;
    }
  }
</script>

<AlertDialog.Root bind:open={() => true, (open) => !open && (queries.naming = null)}>
  <AlertDialog.Content
    onOpenAutoFocus={(e) => {
      e.preventDefault();
      input?.select();
    }}
  >
    <form class="contents" onsubmit={submit}>
      <AlertDialog.Header>
        <AlertDialog.Title>{request.title}</AlertDialog.Title>
        <AlertDialog.Description>Tên hiện trong danh sách query đã lưu của kết nối này.</AlertDialog.Description>
      </AlertDialog.Header>
      <div class="flex flex-col gap-1.5">
        <Input
          aria-label="Tên query"
          placeholder="vd. Top link theo lượt click"
          autocomplete="off"
          class="bg-crust dark:bg-crust h-10"
          bind:value={name}
          bind:ref={input}
        />
        {#if error}<p role="alert" class="text-destructive text-xs">{error}</p>{/if}
      </div>
      <AlertDialog.Footer>
        <AlertDialog.Cancel type="button">Huỷ</AlertDialog.Cancel>
        <Button type="submit" disabled={busy || !name.trim()}>Lưu</Button>
      </AlertDialog.Footer>
    </form>
  </AlertDialog.Content>
</AlertDialog.Root>
