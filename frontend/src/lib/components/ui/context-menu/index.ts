import { ContextMenu as ContextMenuPrimitive } from "bits-ui";
import Content from "./context-menu-content.svelte";
import Item from "./context-menu-item.svelte";
import Separator from "./context-menu-separator.svelte";

export const Root = ContextMenuPrimitive.Root;
export const Trigger = ContextMenuPrimitive.Trigger;
export { Content, Item, Separator };
