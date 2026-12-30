import { ConnectionService, DatabaseService, errorMessage, type Table } from "$lib/api";
import type { ActiveSession } from "./connections.svelte";
import { TableTab } from "./table.svelte";

export type SchemaNode = { name: string; open: boolean; tables: Table[] | null; error: string };

export type View = "database" | "query";

export type Confirm = { title: string; lines: string[]; action: string; cancel: string; run: () => void };

class Workspace {
  session: ActiveSession | null = $state.raw(null);
  writable = $state(false);
  schemas: SchemaNode[] = $state([]);
  tabs: TableTab[] = $state([]);
  activeKey = $state("");
  search = $state("");
  view: View = $state("database");
  confirm: Confirm | null = $state.raw(null);
  error = $state("");

  active = $derived(this.tabs.find((t) => t.key === this.activeKey));
  readOnly = $derived(this.session?.env === "production" && !this.writable);

  async open(session: ActiveSession) {
    this.session = session;
    this.writable = false;
    this.schemas = [];
    this.tabs = [];
    this.activeKey = "";
    this.search = "";
    this.view = "database";
    this.confirm = null;
    this.error = "";
    try {
      const names = (await DatabaseService.ListSchemas(session.id)) ?? [];
      this.schemas = names.map((name) => ({ name, open: false, tables: null, error: "" }));
    } catch (err) {
      this.error = errorMessage(err);
      return;
    }
    const preferred = ["public", "main", session.database];
    const first = this.schemas.filter((s) => this.schemas.length === 1 || preferred.includes(s.name));
    await Promise.all((first.length ? first : this.schemas.slice(0, 1)).map((s) => this.toggle(s)));
  }

  async allowWrites() {
    if (!this.session) return;
    try {
      await ConnectionService.SetReadOnly(this.session.id, false);
      this.writable = true;
      this.error = "";
    } catch (err) {
      this.error = errorMessage(err);
    }
  }

  unsaved(tabs = this.tabs): string[] {
    const count = tabs.reduce((n, t) => n + t.changeCount, 0);
    return count ? [`${count} thay đổi chưa được lưu vào database sẽ bị mất.`] : [];
  }

  confirmLoss(lines: string[], run: () => void) {
    if (lines.length) this.confirm = { title: "Bỏ thay đổi chưa lưu?", lines, action: "Bỏ thay đổi", cancel: "Quay lại", run };
    else run();
  }

  acceptConfirm() {
    const run = this.confirm?.run;
    this.confirm = null;
    run?.();
  }

  async toggle(schema: SchemaNode) {
    schema.open = !schema.open;
    if (schema.open) await this.loadTables(schema);
  }

  async loadTables(schema: SchemaNode) {
    if (schema.tables || !this.session) return;
    try {
      schema.tables = (await DatabaseService.ListTables(this.session.id, schema.name)) ?? [];
      schema.error = "";
    } catch (err) {
      schema.error = errorMessage(err);
    }
  }

  async loadAll() {
    await Promise.all(this.schemas.map((s) => this.loadTables(s)));
  }

  openTable(schema: string, table: string) {
    if (!this.session) return;
    const key = `${schema}.${table}`;
    if (!this.tabs.some((t) => t.key === key)) {
      const tab = new TableTab(this.session.id, schema, table);
      this.tabs.push(tab);
      tab.load();
    }
    this.activeKey = key;
  }

  closeTab(key: string) {
    this.confirmLoss(this.unsaved(this.tabs.filter((t) => t.key === key)), () => this.#removeTab(key));
  }

  #removeTab(key: string) {
    const i = this.tabs.findIndex((t) => t.key === key);
    if (i < 0) return;
    this.tabs.splice(i, 1);
    if (this.activeKey === key) this.activeKey = this.tabs[Math.min(i, this.tabs.length - 1)]?.key ?? "";
  }
}

export const workspace = new Workspace();
