import { ConnectionService, type ConnForm, type SavedConn } from "$lib/api";

export type ActiveSession = { id: string; name: string; driver: string; host: string; database: string; env: string };

class Connections {
  list: SavedConn[] = $state([]);
  selectedId = $state("");
  formKey = $state(0);
  connectingId = $state("");
  notice = $state("");
  active: ActiveSession | null = $state(null);

  selected = $derived(this.list.find((c) => c.id === this.selectedId));

  select(id: string, notice = "") {
    this.selectedId = id;
    this.notice = notice;
    this.formKey++;
  }

  detach() {
    this.selectedId = "";
  }

  async load() {
    this.list = (await ConnectionService.List()) ?? [];
  }

  async save(form: ConnForm) {
    const saved = await ConnectionService.Save(form);
    await this.load();
    this.select(saved.id);
  }

  async remove(id: string) {
    await ConnectionService.Delete(id);
    if (this.selectedId === id) this.select("");
    await this.load();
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
