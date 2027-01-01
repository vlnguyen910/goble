import { ConnectionService, errorMessage, type ConnForm, type SavedConn } from "$lib/api";
import { formFrom } from "../../features/connections/form";

export type ActiveSession = { id: string; name: string; driver: string; host: string; database: string; env: string };

export type Confirm = { title: string; lines: string[]; action: string; cancel: string; run: () => void };

class Connections {
  list: SavedConn[] = $state([]);
  selectedId = $state("");
  formKey = $state(0);
  connectingId = $state("");
  notice = $state("");
  error = $state("");
  dirty = $state(false);
  draft: ConnForm | null = $state.raw(null);
  focusPassword = $state(false);
  confirm: Confirm | null = $state.raw(null);
  active: ActiveSession | null = $state(null);

  selected = $derived(this.list.find((c) => c.id === this.selectedId));

  open(id: string, notice = "") {
    this.selectedId = id;
    this.notice = notice;
    this.draft = null;
    this.dirty = false;
    this.formKey++;
  }

  #guard(run: () => void) {
    if (this.dirty) {
      this.confirm = {
        title: "Bỏ thay đổi chưa lưu?",
        lines: ["Thay đổi trên form kết nối sẽ bị mất."],
        action: "Bỏ thay đổi",
        cancel: "Quay lại",
        run: () => {
          this.confirm = null;
          run();
        },
      };
      return;
    }
    run();
  }

  acceptConfirm() {
    const run = this.confirm?.run;
    this.confirm = null;
    run?.();
  }

  cancelConfirm() {
    this.confirm = null;
  }

  requestOpen(id: string, notice = "") {
    if (id === this.selectedId && !notice) return;
    this.#guard(() => this.open(id, notice));
  }

  requestNew() {
    this.#guard(() => this.open(""));
  }

  requestDuplicate(conn: SavedConn) {
    this.#guard(() => {
      this.draft = { ...formFrom(conn), id: "", name: `${conn.name} (bản sao)` };
      this.selectedId = "";
      this.notice = "";
      this.dirty = false;
      this.formKey++;
    });
  }

  requestRemove(conn: SavedConn) {
    this.confirm = {
      title: "Xoá kết nối này?",
      lines: [`Cấu hình, mật khẩu và các query đã lưu của “${conn.name}” sẽ bị xoá. Dữ liệu trong database không bị ảnh hưởng.`],
      action: "Xoá",
      cancel: "Huỷ",
      run: () => {
        this.confirm = null;
        void this.remove(conn.id);
      },
    };
  }

  requestConnect(conn: SavedConn) {
    if (conn.ask_password) {
      this.#guard(() => {
        this.open(conn.id, `Nhập mật khẩu để kết nối “${conn.name}”.`);
        this.focusPassword = true;
      });
      return;
    }
    this.#guard(() => void this.#connect(conn));
  }

  async #connect(conn: SavedConn) {
    this.connectingId = conn.id;
    try {
      await this.connect(formFrom(conn));
    } catch (err) {
      this.open(conn.id, errorMessage(err));
    } finally {
      this.connectingId = "";
    }
  }

  detach() {
    this.selectedId = "";
    this.draft = null;
  }

  async load() {
    this.list = (await ConnectionService.List()) ?? [];
  }

  async save(form: ConnForm) {
    const saved = await ConnectionService.Save(form);
    await this.load();
    this.open(saved.id);
  }

  async remove(id: string) {
    try {
      await ConnectionService.Delete(id);
      if (this.selectedId === id) this.open("");
      await this.load();
    } catch (err) {
      this.error = errorMessage(err);
    }
  }

  async connect(form: ConnForm) {
    const id = await ConnectionService.Connect(form);
    this.active = { id, name: form.name, driver: form.driver, host: form.host, database: form.database, env: form.env };
  }

  async disconnect() {
    if (!this.active) return;
    const { id } = this.active;
    this.active = null;
    await ConnectionService.Disconnect(id);
  }
}

export const connections = new Connections();
