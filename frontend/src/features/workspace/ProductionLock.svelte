<script lang="ts">
  import { Button } from "$lib/components/ui/button";
  import { workspace } from "$lib/state/workspace.svelte";
</script>

{#if workspace.session?.env === "production"}
  <span class="border-warning text-warning rounded-full border px-2 py-0.5 text-[11px]">
    Production · {workspace.readOnly ? "chỉ đọc" : "đang cho phép sửa"}
  </span>
  {#if workspace.readOnly}
    <Button variant="outline" class="h-[30px] px-3 text-xs" onclick={() => workspace.allowWrites()}>Cho phép sửa</Button>
  {/if}
{/if}
