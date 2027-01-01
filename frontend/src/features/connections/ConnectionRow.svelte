<script lang="ts">
  import type { SavedConn } from "$lib/api";
  import * as ContextMenu from "$lib/components/ui/context-menu";
  import { connections } from "$lib/state/connections.svelte";
  import { describe } from "./form";

  let { conn, selected, connecting }: { conn: SavedConn; selected: boolean; connecting: boolean } = $props();

  function onClick(e: MouseEvent) {
    if (e.detail > 1) return;
    connections.requestOpen(conn.id);
  }

  function onKey(e: KeyboardEvent) {
    if (e.key !== "ContextMenu" && !(e.shiftKey && e.key === "F10")) return;
    e.preventDefault();
    const current = e.currentTarget as HTMLElement;
    const rect = current.getBoundingClientRect();
    current.dispatchEvent(
      new MouseEvent("contextmenu", { bubbles: true, cancelable: true, clientX: rect.left + 24, clientY: rect.top + rect.height / 2 }),
    );
  }
</script>

<ContextMenu.Root>
  <ContextMenu.Trigger>
    {#snippet child({ props })}
      <div
        {...props}
        onkeydown={onKey}
        class={[
          "group relative flex min-h-[76px] shrink-0 items-stretch rounded-[10px] border",
          selected ? "border-primary bg-secondary" : "border-transparent hover:bg-background",
        ]}
      >
        <button
          type="button"
          data-connection-row
          title="Kết nối tới {conn.name}"
          disabled={!!connections.connectingId}
          class="focus-visible:outline-ring flex min-w-0 flex-1 cursor-pointer items-center gap-3 rounded-[10px] py-3 pr-3.5 pl-3.5 text-left focus-visible:outline-2 disabled:cursor-wait"
          onclick={onClick}
          ondblclick={() => connections.requestConnect(conn)}
        >
          <span aria-hidden="true" class="w-1 shrink-0 self-stretch rounded-xs" style:background={conn.color || "var(--surface1)"}
          ></span>
          <span class="flex min-w-0 flex-1 flex-col gap-0.5">
            <span class="truncate text-base font-semibold">{conn.name}</span>
            <span class="text-muted-foreground truncate font-mono text-[13px]">
              {connecting ? "Đang kết nối…" : describe(conn)}
            </span>
          </span>
          {#if conn.env}
            <span
              class="rounded-full border px-2 py-px text-[13px] font-medium"
              style:color={conn.color || "var(--subtext0)"}
              style:border-color={conn.color || "var(--surface1)"}>{conn.env}</span
            >
          {/if}
        </button>
      </div>
    {/snippet}
  </ContextMenu.Trigger>
  <ContextMenu.Content>
    <ContextMenu.Item onSelect={() => connections.requestConnect(conn)}>Kết nối</ContextMenu.Item>
    <ContextMenu.Item onSelect={() => connections.requestOpen(conn.id)}>Sửa</ContextMenu.Item>
    <ContextMenu.Item onSelect={() => connections.requestDuplicate(conn)}>Nhân bản</ContextMenu.Item>
    <ContextMenu.Separator />
    <ContextMenu.Item class="text-destructive" onSelect={() => connections.requestRemove(conn)}>Xoá</ContextMenu.Item>
  </ContextMenu.Content>
</ContextMenu.Root>
