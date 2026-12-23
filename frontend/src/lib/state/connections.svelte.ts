import { ConnectionService, type ConnForm, type SavedConn } from "$lib/api";

export type ActiveSession = { id: string; name: string; driver: string };

class Connections {
  list: SavedConn[] = $state([]);
  selectedId = $state("");
  active: ActiveSession | null = $state(null);

  selected = $derived(this.list.find((c) => c.id === this.selectedId));

  async load() {
    this.list = (await ConnectionService.List()) ?? [];
  }

  async save(form: ConnForm) {
    const saved = await ConnectionService.Save(form);
    await this.load();
    this.selectedId = saved.id;
  }

  async remove(id: string) {
    await ConnectionService.Delete(id);
    if (this.selectedId === id) this.selectedId = "";
    await this.load();
  }

  async connect(form: ConnForm) {
    const id = await ConnectionService.Connect(form);
    this.active = { id, name: form.name, driver: form.driver };
  }

  async disconnect() {
    if (!this.active) return;
    const { id } = this.active;
    this.active = null;
    await ConnectionService.Disconnect(id);
  }
}

export const connections = new Connections();
