<script lang="ts">
  import { onMount } from "svelte";
  import { DatabaseService, errorMessage, type Table } from "$lib/api";
  import { Button } from "$lib/components/ui/button";
  import { connections, type ActiveSession } from "$lib/state/connections.svelte";

  let { session }: { session: ActiveSession } = $props();

  let tables: Table[] = $state([]);
  let loading = $state(true);
  let error = $state("");

  onMount(async () => {
    try {
      const schemas = (await DatabaseService.Schemas(session.id)) ?? [];
      const lists = await Promise.all(schemas.map((schema) => DatabaseService.Tables(session.id, schema)));
      tables = lists.flatMap((list) => list ?? []);
    } catch (err) {
      error = errorMessage(err);
    } finally {
      loading = false;
    }
  });
</script>

<main class="flex h-screen flex-col gap-4 overflow-y-auto p-8">
  <div class="flex items-center justify-between">
    <h1 class="text-2xl font-semibold">{session.name}</h1>
    <Button variant="outline" onclick={() => connections.disconnect()}>Ngắt kết nối</Button>
  </div>
  {#if error}
    <p role="alert" class="text-destructive">{error}</p>
  {:else if loading}
    <p class="text-muted-foreground">Đang tải danh sách bảng…</p>
  {:else}
    <ul class="font-mono">
      {#each tables as table (`${table.schema}.${table.name}`)}
        <li>{table.schema}.{table.name}</li>
      {:else}
        <li class="text-muted-foreground">Database chưa có bảng nào.</li>
      {/each}
    </ul>
  {/if}
</main>
