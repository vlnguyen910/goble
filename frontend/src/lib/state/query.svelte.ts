import type { EditorState } from "@codemirror/state";
import { Dialogs } from "@wailsio/runtime";
import { errorMessage, ExportFormat, QueryService, type SavedQuery, type SchemaColumns, type StatementResult } from "$lib/api";
import type { ActiveSession } from "./connections.svelte";
import { workspace } from "./workspace.svelte";

type Message = { text: string; tone: "ok" | "error" | "info" };

const quiet: Message = { text: "", tone: "info" };

export class QueryTab {
  readonly id = crypto.randomUUID();
  readonly connId: string;

  savedId = $state("");
  title = $state("");
  sql = $state("");
  savedSql = $state("");
  selection = $state("");
  manual = $state(false);
  running = $state(false);
  finishing = $state(false);
  inTx = $state(false);
  results: StatementResult[] = $state.raw([]);
  activeResult = $state(0);
  message: Message = $state.raw(quiet);
  editor: EditorState | null = null;

  dirty = $derived(this.sql !== this.savedSql && this.sql.trim() !== "");
  result = $derived(this.results[this.activeResult]);

  #cancelled = false;
  #export: ReturnType<typeof QueryService.Export> | null = null;

  constructor(connId: string, title: string, sql = "") {
    this.connId = connId;
    this.title = title;
    this.sql = sql;
  }

  async run() {
    if (this.running || this.finishing) return;
    const script = this.selection.trim() ? this.selection : this.sql;
    if (!script.trim()) {
      this.message = { text: "Nhập câu lệnh SQL trước khi chạy.", tone: "error" };
      return;
    }
    this.running = true;
    this.#cancelled = false;
    this.message = { text: "Đang chạy…", tone: "info" };
    try {
      const res = await QueryService.RunScript(this.connId, this.id, script, { manual: this.manual, limit: 0 });
      this.results = res.statements ?? [];
      const failed = this.results.findIndex((r) => r.error);
      this.activeResult = failed >= 0 ? failed : Math.max(0, this.results.findLastIndex((r) => r.columns?.length));
      const hadTx = this.inTx || this.manual;
      this.inTx = res.in_tx;
      this.message = this.#summary(failed, res.tx_lost && hadTx);
    } catch (err) {
      this.message = { text: errorMessage(err), tone: "error" };
    } finally {
      this.running = false;
    }
  }

  #summary(failed: number, txLost: boolean): Message {
    if (txLost) return { text: "Mất kết nối, transaction đang mở đã bị rollback.", tone: "error" };
    if (this.#cancelled && failed >= 0) return { text: "Đã huỷ", tone: "info" };
    if (failed >= 0) return { text: this.results.length > 1 ? `Lỗi ở câu ${failed + 1}` : "Có lỗi", tone: "error" };
    return { text: this.results.length > 1 ? `✓ Đã chạy ${this.results.length} câu` : "✓ Đã chạy", tone: "ok" };
  }

  cancel() {
    this.#cancelled = true;
    QueryService.CancelRun(this.connId, this.id);
  }

  commit = () => this.#finish(QueryService.Commit, "✓ Đã commit");
  rollback = () => this.#finish(QueryService.Rollback, "Đã rollback");

  async #finish(end: typeof QueryService.Commit, done: string) {
    if (this.running || this.finishing) return;
    this.finishing = true;
    try {
      await end(this.connId, this.id);
      this.message = { text: done, tone: "ok" };
      this.inTx = false;
    } catch (err) {
      this.message = { text: errorMessage(err), tone: "error" };
      this.inTx = await QueryService.InTx(this.connId, this.id).catch(() => false);
    } finally {
      this.finishing = false;
    }
  }

  exporting = $state(false);

  async export(format: ExportFormat) {
    if (!this.result || this.exporting) return;
    const sql = this.result.sql;
    this.exporting = true;
    try {
      const path = await Dialogs.SaveFile({
        Title: "Xuất kết quả",
        Filename: `${this.title}.${format}`.replace(/[\\/:*?"<>|]/g, "-"),
        Filters: [{ DisplayName: format.toUpperCase(), Pattern: `*.${format}` }],
      });
      if (!path) return;
      this.message = { text: "Đang xuất…", tone: "info" };
      this.#export = QueryService.Export(this.connId, sql, format, path);
      const n = await this.#export;
      this.message = { text: `✓ Đã xuất ${n.toLocaleString("vi")} dòng`, tone: "ok" };
    } catch (err) {
      this.message = this.#export ? { text: errorMessage(err), tone: "error" } : quiet;
    } finally {
      this.exporting = false;
      this.#export = null;
    }
  }

  async cancelExport() {
    await this.#export?.cancel();
  }
}

export type NameRequest = { title: string; name: string; submit: (name: string) => Promise<void> };

class Queries {
  tabs: QueryTab[] = $state([]);
  activeId = $state("");
  saved: SavedQuery[] = $state([]);
  search = $state("");
  error = $state("");
  schema: SchemaColumns = $state.raw({});
  naming: NameRequest | null = $state.raw(null);

  active = $derived(this.tabs.find((t) => t.id === this.activeId));

  #session: ActiveSession | null = null;
  #count = 0;

  async open(session: ActiveSession) {
    this.#session = session;
    this.tabs = [];
    this.activeId = "";
    this.saved = [];
    this.search = "";
    this.error = "";
    this.schema = {};
    this.naming = null;
    this.#count = 0;
    try {
      this.saved = (await QueryService.ListSaved(session.id)) ?? [];
    } catch (err) {
      this.error = errorMessage(err);
    }
  }

  // Also called when the Query screen opens, so tables created meanwhile show up in autocomplete.
  async loadSchema() {
    const session = this.#session;
    if (!session) return;
    try {
      const schema = (await QueryService.ColumnNames(session.id)) ?? {};
      if (session === this.#session) this.schema = schema;
    } catch (err) {
      this.error = errorMessage(err);
    }
  }

  newTab(sql = "") {
    if (!this.#session) return;
    this.#count++;
    const tab = new QueryTab(this.#session.id, this.#count > 1 ? `Query mới ${this.#count}` : "Query mới", sql);
    this.tabs.push(tab);
    this.activeId = tab.id;
  }

  openSaved(q: SavedQuery) {
    const open = this.tabs.find((t) => t.savedId === q.id);
    if (open) {
      this.activeId = open.id;
      return;
    }
    const tab = new QueryTab(q.conn_id, q.name, q.sql);
    tab.savedId = q.id;
    tab.savedSql = q.sql;
    this.tabs.push(tab);
    this.activeId = tab.id;
  }

  closeTab(id: string) {
    const tab = this.tabs.find((t) => t.id === id);
    if (tab) workspace.confirmLoss(this.unsaved([tab]), () => this.#remove(id));
  }

  #remove(id: string) {
    const i = this.tabs.findIndex((t) => t.id === id);
    if (i < 0) return;
    const [tab] = this.tabs.splice(i, 1);
    QueryService.CloseTab(tab.connId, tab.id);
    if (this.activeId === id) this.activeId = this.tabs[Math.min(i, this.tabs.length - 1)]?.id ?? "";
  }

  unsaved(tabs = this.tabs): string[] {
    const open = tabs.filter((t) => t.inTx || (t.manual && t.running)).length;
    const dirty = tabs.filter((t) => t.dirty).length;
    return [
      open ? `${open} transaction chưa commit sẽ bị rollback.` : "",
      dirty ? `${dirty} query chưa lưu sẽ bị mất.` : "",
    ].filter(Boolean);
  }

  save(tab: QueryTab) {
    if (!tab.sql.trim()) {
      tab.message = { text: "Chưa có gì để lưu.", tone: "error" };
      return;
    }
    const existing = this.saved.find((q) => q.id === tab.savedId);
    if (existing) {
      this.#store(tab, existing.name).catch((err) => (tab.message = { text: errorMessage(err), tone: "error" }));
      return;
    }
    this.naming = { title: "Lưu query", name: "", submit: (name) => this.#store(tab, name) };
  }

  async #store(tab: QueryTab, name: string) {
    const sql = tab.sql;
    const q = await QueryService.SaveQuery({ id: tab.savedId, conn_id: tab.connId, name, sql, updated_at: new Date().toISOString() });
    tab.savedId = q.id;
    tab.title = q.name;
    tab.savedSql = sql;
    tab.message = { text: "✓ Đã lưu", tone: "ok" };
    this.saved = [q, ...this.saved.filter((s) => s.id !== q.id)];
  }

  rename(q: SavedQuery) {
    this.naming = {
      title: "Đổi tên query",
      name: q.name,
      submit: async (name) => {
        const next = await QueryService.SaveQuery({ ...q, name });
        this.saved = this.saved.map((s) => (s.id === q.id ? next : s));
        const tab = this.tabs.find((t) => t.savedId === q.id);
        if (tab) tab.title = next.name;
      },
    };
  }

  remove(q: SavedQuery) {
    workspace.confirm = {
      title: "Xoá query này?",
      lines: [`“${q.name}” sẽ bị xoá khỏi danh sách đã lưu.`],
      action: "Xoá",
      cancel: "Huỷ",
      run: async () => {
        try {
          await QueryService.DeleteSaved(q.id);
          this.saved = this.saved.filter((s) => s.id !== q.id);
          const tab = this.tabs.find((t) => t.savedId === q.id);
          if (tab) {
            tab.savedId = "";
            tab.savedSql = "";
          }
        } catch (err) {
          this.error = errorMessage(err);
        }
      },
    };
  }
}

export const queries = new Queries();
