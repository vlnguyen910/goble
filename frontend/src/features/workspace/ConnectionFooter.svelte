<script lang="ts">
  import Unplug from "@lucide/svelte/icons/unplug";
  import { connections, type ActiveSession } from "$lib/state/connections.svelte";
  import { queries } from "$lib/state/query.svelte";
  import { workspace } from "$lib/state/workspace.svelte";
  import { drivers } from "../connections/form";

  let { session }: { session: ActiveSession } = $props();

  const target = $derived(session.driver === "sqlite" ? session.database.split(/[\\/]/).pop() : session.host);
</script>

<div class="border-input bg-background flex h-[51px] flex-none items-center gap-2.5 border-t pr-3 pl-5">
  <span aria-hidden="true" class="bg-success size-2 flex-none rounded-full"></span>
  <span class="flex min-w-0 flex-1 flex-col">
    <span class="truncate font-semibold">{session.name}</span>
    <span class="text-faint truncate text-[11px]">{[drivers[session.driver], target].filter(Boolean).join(" · ")}</span>
  </span>
  <button
    type="button"
    aria-label="Ngắt kết nối {session.name}"
    title="Ngắt kết nối"
    class="text-destructive hover:bg-secondary focus-visible:outline-ring flex size-8 flex-none items-center justify-center rounded-md focus-visible:outline-2"
    onclick={() => workspace.confirmLoss([...workspace.unsaved(), ...queries.unsaved()], () => connections.disconnect())}
  >
    <Unplug size={16} strokeWidth={1.8} aria-hidden="true" />
  </button>
</div>
