import {
  ChangeKind,
  ConnectionService,
  DatabaseService,
  errorMessage,
  Op,
  type Change,
  type Column,
  type Filter,
  type ForeignKey,
  type TablePage,
  type Sort,
  type Table,
} from "$lib/api";
import type { ActiveSession } from "./connections.svelte";

export const pageSize = 50;

export type RefStep = {
  from: string;
  schema: string;
  table: string;
  key: Record<string, string>;
  page: TablePage | null;
  error: string;
};

export function rowValues(columns: Column[], row: unknown[] | null): Record<string, string> {
  const out: Record<string, string> = {};
  columns.forEach((c, i) => {
    const v = row?.[i];
    if (typeof v === "string") out[c.name] = v;
  });
  return out;
}

export function fkKey(fk: ForeignKey, values: Record<string, string>): Record<string, string> | null {
  const key: Record<string, string> = {};
  const cols = fk.columns ?? [];
  const refs = fk.ref_columns ?? [];
  for (let i = 0; i < cols.length; i++) {
    if (!(cols[i] in values)) return null;
    key[refs[i]] = values[cols[i]];
  }
  return cols.length ? key : null;
}

export type PendingRow = {
  key: Record<string, string>;
  values: Record<string, string | null>;
  deleted: boolean;
};

export type AddedRow = {
  source: Record<string, string> | null;
  base: unknown[];
  values: Record<string, string | null>;
};

export function isCopied(added: AddedRow, column: Column): boolean {
  return added.source !== null && !column.is_pk && !column.generated;
}

export function rowKey(columns: Column[], row: unknown[]): Record<string, string> | null {
  const key: Record<string, string> = {};
  let found = false;
  for (const [i, c] of columns.entries()) {
    if (!c.is_pk) continue;
    if (typeof row[i] !== "string") return null;
    key[c.name] = row[i];
    found = true;
  }
  return found ? key : null;
}

const keyId = (key: Record<string, string>) => JSON.stringify(key);

export type SchemaNode = { name: string; open: boolean; tables: Table[] | null; error: string };

export class TableTab {
  readonly connId: string;
  readonly schema: string;
  readonly table: string;
  readonly key: string;

  draft = $state({ column: "", op: Op.OpContains, value: "" });
  filters: Filter[] = $state([]);
  sort: Sort | null = $state(null);
  page = $state(0);
  data: TablePage | null = $state(null);
  total = $state(0);
  loading = $state(false);
  error = $state("");
  trail: RefStep[] = $state([]);
  source = $state("");
  pending: Record<string, PendingRow> = $state({});
  added: AddedRow[] = $state([]);
  notice = $state("");
  saveError = $state("");
  saving = $state(false);

  pages = $derived(Math.max(1, Math.ceil(this.total / pageSize)));
  hasKey = $derived(this.data?.columns?.some((c) => c.is_pk) ?? false);
  changeCount = $derived(Object.keys(this.pending).length + this.added.length);

  #request: ReturnType<typeof DatabaseService.FetchTablePage> | null = null;
  #counted = false;

  constructor(connId: string, schema: string, table: string) {
    this.connId = connId;
    this.schema = schema;
    this.table = table;
    this.key = `${schema}.${table}`;
  }

  // Counting a large table is slow, so paging and sorting reuse the last total.
  async load(recount = true): Promise<void> {
    this.#request?.cancel();
    if (recount) this.#counted = false;
    const withCount = !this.#counted;
    const request = DatabaseService.FetchTablePage(
      this.connId,
      {
        schema: this.schema,
        table: this.table,
        filters: this.filters,
        sort: this.sort,
        limit: pageSize,
        offset: this.page * pageSize,
      },
      withCount,
    );
    this.#request = request;
    this.loading = true;
    try {
      const data = await request;
      if (request !== this.#request) return;
      if (data.total !== null) {
        this.total = data.total;
        this.#counted = true;
      }
      if (!data.rows?.length && this.page > 0) {
        if (withCount) this.page = Math.min(this.page, this.pages) - 1;
        return await this.load();
      }
      this.data = data;
      this.error = "";
      if (!this.draft.column) this.draft.column = data.columns?.[0]?.name ?? "";
    } catch (err) {
      if (request === this.#request) this.error = errorMessage(err);
    } finally {
      if (request === this.#request) {
        this.loading = false;
        this.#request = null;
      }
    }
  }

  applyFilter() {
    const { column, op, value } = this.draft;
    const needsValue = op !== Op.OpNull && op !== Op.OpNotNull;
    this.setFilters(column && (value || !needsValue) ? [{ column, op, value: needsValue ? value : "" }] : []);
  }

  clearFilter() {
    this.draft.value = "";
    this.setFilters([]);
  }

  setFilters(filters: Filter[]) {
    this.filters = filters;
    this.page = 0;
    this.closePanel();
    this.load();
  }

  openRef(fk: ForeignKey, values: Record<string, string>, source: string) {
    this.trail = [];
    this.source = source;
    this.pushRef(fk, values, `${this.table}.${(fk.columns ?? []).join(", ")}`);
  }

  pushRef(fk: ForeignKey, values: Record<string, string>, from: string) {
    const key = fkKey(fk, values);
    if (!key) return;
    this.trail.push({ from, schema: fk.ref_schema, table: fk.ref_table, key, page: null, error: "" });
    this.#loadStep(this.trail[this.trail.length - 1]);
  }

  backTo(index: number) {
    this.trail = this.trail.slice(0, index + 1);
  }

  closePanel() {
    this.trail = [];
    this.source = "";
  }

  async #loadStep(step: RefStep) {
    try {
      step.page = await DatabaseService.FindRowByKey(this.connId, step.schema, step.table, step.key);
    } catch (err) {
      step.error = errorMessage(err);
    }
  }

  pendingFor(row: unknown[]): PendingRow | undefined {
    const key = rowKey(this.data?.columns ?? [], row);
    return key ? this.pending[keyId(key)] : undefined;
  }

  setCell(row: unknown[], col: number, value: string | null) {
    const columns = this.data?.columns ?? [];
    const key = rowKey(columns, row);
    if (!key) return;
    const id = keyId(key);
    const entry = this.pending[id] ?? { key, values: {}, deleted: false };
    const name = columns[col].name;
    if (value === row[col]) delete entry.values[name];
    else entry.values[name] = value;
    this.#store(id, entry);
  }

  toggleDelete(row: unknown[]) {
    const key = rowKey(this.data?.columns ?? [], row);
    if (!key) return;
    const id = keyId(key);
    const entry = this.pending[id] ?? { key, values: {}, deleted: false };
    entry.deleted = !entry.deleted;
    this.#store(id, entry);
  }

  addRow() {
    this.#touch();
    this.added.push({ source: null, base: [], values: {} });
  }

  duplicateRow(row: unknown[]) {
    const columns = this.data?.columns ?? [];
    const source = rowKey(columns, row);
    if (!source) return;
    const values = { ...this.pendingFor(row)?.values };
    const pk = columns.filter((c) => c.is_pk);
    for (const { name } of pk) {
      if (pk.length > 1) values[name] ??= source[name];
      else delete values[name];
    }
    this.#touch();
    this.added.push({ source, base: row, values });
  }

  setAddedCell(added: AddedRow, col: number, value: string | null) {
    const column = (this.data?.columns ?? [])[col];
    this.#touch();
    if (isCopied(added, column) && value === added.base[col]) delete added.values[column.name];
    else added.values[column.name] = value;
  }

  resetAddedCell(added: AddedRow, col: number) {
    this.#touch();
    delete added.values[(this.data?.columns ?? [])[col].name];
  }

  removeAdded(added: AddedRow) {
    this.#touch();
    this.added = this.added.filter((a) => a !== added);
  }

  #touch() {
    this.notice = "";
    this.saveError = "";
  }

  #store(id: string, entry: PendingRow) {
    this.#touch();
    if (entry.deleted || Object.keys(entry.values).length) this.pending[id] = entry;
    else delete this.pending[id];
  }

  discardChanges() {
    this.pending = {};
    this.added = [];
    this.saveError = "";
  }

  changes(): Change[] {
    const edits = Object.values(this.pending).map((p) =>
      p.deleted
        ? { kind: ChangeKind.ChangeDelete, key: p.key, values: null }
        : { kind: ChangeKind.ChangeUpdate, key: p.key, values: p.values },
    );
    const copies = this.added
      .filter((a) => a.source)
      .map((a) => ({ kind: ChangeKind.ChangeCopy, key: a.source, values: a.values }));
    const inserts = this.added
      .filter((a) => !a.source)
      .map((a) => ({ kind: ChangeKind.ChangeInsert, key: null, values: a.values }));
    // Copies read their source row from the database, so they must run before it is edited or deleted.
    return [...copies, ...edits, ...inserts];
  }

  async previewChanges(): Promise<string> {
    const stmts = await DatabaseService.PreviewChanges(this.connId, this.schema, this.table, this.changes());
    return (stmts ?? []).join("\n");
  }

  async saveChanges() {
    if (this.saving || !this.changeCount) return;
    this.saving = true;
    this.saveError = "";
    try {
      const n = await DatabaseService.ApplyChanges(this.connId, this.schema, this.table, this.changes());
      this.pending = {};
      this.added = [];
      this.notice = `Đã lưu ${n} thay đổi`;
      this.closePanel();
      await this.load();
    } catch (err) {
      this.saveError = errorMessage(err);
    } finally {
      this.saving = false;
    }
  }

  toggleSort(column: string) {
    if (this.sort?.column !== column) this.sort = { column, desc: false };
    else if (!this.sort.desc) this.sort = { column, desc: true };
    else this.sort = null;
    this.page = 0;
    this.source = "";
    this.load(false);
  }

  goTo(page: number) {
    if (page < 0 || page >= this.pages || page === this.page) return;
    this.page = page;
    this.source = "";
    this.load(false);
  }
}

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
