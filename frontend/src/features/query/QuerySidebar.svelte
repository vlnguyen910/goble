<script lang="ts">
  import Code from "@lucide/svelte/icons/code";
  import Pencil from "@lucide/svelte/icons/pencil";
  import Trash2 from "@lucide/svelte/icons/trash-2";
  import type { ActiveSession } from "$lib/state/connections.svelte";
  import { queries } from "$lib/state/query.svelte";
  import ConnectionFooter from "../workspace/ConnectionFooter.svelte";
  import { timeAgo } from "./format";

  let { session }: { session: ActiveSession } = $props();

  const term = $derived(queries.search.trim().toLowerCase());
  const visible = $derived(queries.saved.filter((q) => q.name.toLowerCase().includes(term)));

  const action =
    "text-muted-foreground hover:bg-input hover:text-foreground focus-visible:outline-ring flex size-7 items-center justify-center rounded-md opacity-0 group-hover:opacity-100 focus-visible:opacity-100 focus-visible:outline-2";
</script>

<aside aria-label="Query đã lưu" class="bg-card border-border flex w-60 flex-none flex-col border-r">
  <div class="flex min-h-0 flex-1 flex-col gap-2.5 p-3">
    <input
      type="search"
      aria-label="Tìm query đã lưu"
      placeholder="Tìm query…"
      class="border-input bg-card focus-visible:outline-ring h-8 w-full rounded-md border px-2.5 font-mono text-xs focus-visible:outline-2"
      bind:value={queries.search}
    />
    <div class="text-faint mt-1.5 text-[11px] font-semibold tracking-[0.06em]">QUERY ĐÃ LƯU</div>
    {#if queries.error}
      <p role="alert" class="text-destructive text-xs">{queries.error}</p>
    {/if}
    <ul class="-mx-1 flex min-h-0 flex-col gap-0.5 overflow-y-auto px-1">
      {#each visible as q (q.id)}
        {const selected = $derived(queries.active?.savedId === q.id)}
        <li class="group relative">
          <button
            type="button"
            aria-pressed={selected}
            class="focus-visible:outline-ring text-subtext hover:bg-background aria-pressed:bg-secondary aria-pressed:text-foreground flex min-h-[50px] w-full items-start gap-2.5 rounded-md p-2 text-left focus-visible:outline-2"
            onclick={() => queries.openSaved(q)}
          >
            <Code size={15} strokeWidth={1.8} aria-hidden="true" class="mt-0.5 flex-none {selected ? 'text-primary' : 'text-faint'}" />
            <span class="flex min-w-0 flex-1 flex-col gap-0.5">
              <span class="truncate {selected ? 'font-semibold' : ''}" title={q.name}>{q.name}</span>
              <span class="text-muted-foreground text-[11px]">{timeAgo(q.updated_at)}</span>
            </span>
          </button>
          <div class="absolute right-1.5 bottom-1 flex">
            <button type="button" class={action} aria-label="Đổi tên {q.name}" title="Đổi tên" onclick={() => queries.rename(q)}>
              <Pencil size={13} strokeWidth={1.8} aria-hidden="true" />
            </button>
            <button type="button" class={action} aria-label="Xoá {q.name}" title="Xoá" onclick={() => queries.remove(q)}>
              <Trash2 size={13} strokeWidth={1.8} aria-hidden="true" />
            </button>
          </div>
        </li>
      {:else}
        <li class="text-muted-foreground p-2 text-xs">{term ? "Không tìm thấy query nào." : "Chưa lưu query nào."}</li>
      {/each}
    </ul>
  </div>
  <ConnectionFooter {session} />
</aside>
