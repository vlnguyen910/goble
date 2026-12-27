<script lang="ts">
  import { Dialogs } from "@wailsio/runtime";
  import { untrack } from "svelte";
  import { ConnectionService, errorMessage, type ConnForm } from "$lib/api";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import { Button } from "$lib/components/ui/button";
  import { Checkbox } from "$lib/components/ui/checkbox";
  import { Input } from "$lib/components/ui/input";
  import { Label } from "$lib/components/ui/label";
  import { connections } from "$lib/state/connections.svelte";
  import SelectField from "./SelectField.svelte";
  import { colors, defaultPorts, displayName, drivers, emptyForm, envs, ssl } from "./form";

  let { initial }: { initial: ConnForm } = $props();

  let form = $state(untrack(() => initial));
  let url = $state("");
  let urlError = $state("");
  let status = $state(untrack(() => ({ text: connections.notice, ok: !connections.notice })));
  let busy = $state(false);
  let parseCount = 0;

  const hadPassword = $derived(!!connections.selected?.has_password);
  const sslConfig = $derived(ssl[form.driver]);
  const field = "h-[54px] bg-card dark:bg-card px-4 font-mono text-base md:text-base";

  async function parseUrl() {
    const count = ++parseCount;
    urlError = "";
    if (!url.trim()) return;
    try {
      const parsed = await ConnectionService.ParseURL(url);
      if (count !== parseCount) return;
      const keep = form.id ? emptyForm() : form;
      form = {
        ...parsed,
        params: parsed.params ?? {},
        id: keep.id,
        name: keep.name,
        color: keep.color,
        env: keep.env,
        ask_password: keep.ask_password,
      };
      connections.detach();
      status.text = "";
    } catch (err) {
      if (count === parseCount) urlError = errorMessage(err);
    }
  }

  function changeDriver(driver: string) {
    form.driver = driver;
    form.port = 0;
    form.params = {};
  }

  async function run(action: () => Promise<unknown>, success = "") {
    busy = true;
    status = { text: "", ok: true };
    try {
      await action();
      status = { text: success, ok: true };
    } catch (err) {
      status = { text: errorMessage(err), ok: false };
    } finally {
      busy = false;
    }
  }

  const named = () => ({ ...$state.snapshot(form), name: displayName(form) });
  const test = () => run(() => ConnectionService.Test(named()), "✓ Kết nối thành công");
  const connect = () => run(() => connections.connect(named()));
  const save = () => run(() => connections.save(named()), "✓ Đã lưu");
  const remove = () => run(() => connections.remove(form.id));

  const chooseFile = () =>
    run(async () => {
      const path = await Dialogs.OpenFile({ Title: "Chọn file database", CanChooseFiles: true });
      if (path) form.database = path;
    });
</script>

<form
  class="flex flex-col gap-7"
  onsubmit={(e) => {
    e.preventDefault();
    connect();
  }}
>
  <h1 class="text-[32px] leading-tight font-semibold">{form.id ? "Sửa kết nối" : "Kết nối mới"}</h1>

  <section class="border-primary bg-card flex flex-col gap-3 rounded-xl border border-dashed p-6">
    <Label for="url" class="text-primary text-lg font-semibold">Dán connection URL</Label>
    <Input
      id="url"
      class="bg-crust dark:bg-crust h-[54px] px-4 font-mono text-base md:text-base"
      placeholder="postgres://user:password@host:5432/database"
      autocomplete="off"
      spellcheck={false}
      aria-invalid={!!urlError}
      aria-describedby="url-error"
      bind:value={url}
      oninput={parseUrl}
    />
    <p id="url-error" class="text-destructive text-xs empty:hidden">{urlError}</p>
  </section>

  <div class="flex flex-col gap-[22px]">
    <div class="flex flex-col gap-1.5">
      <Label for="name" class="text-subtext text-[15px]">Tên kết nối</Label>
      <Input id="name" class={field} placeholder={displayName(form) || "vd. smurl-local"} autocomplete="off" bind:value={form.name} />
    </div>

    <div class="flex flex-col gap-2">
      <span id="color-label" class="text-subtext text-[15px] font-medium">Màu nhận diện</span>
      <div role="group" aria-labelledby="color-label" class="flex flex-wrap gap-1">
        {#each colors as color (color.hex)}
          <button
            type="button"
            aria-label={color.label}
            title={color.label}
            aria-pressed={form.color === color.hex}
            class="aria-pressed:border-foreground focus-visible:outline-ring flex size-[50px] cursor-pointer items-center justify-center rounded-full border-2 border-transparent focus-visible:outline-2"
            onclick={() => (form.color = color.hex)}
          >
            <span class="size-9 rounded-full" style:background={color.hex}></span>
          </button>
        {/each}
      </div>
    </div>

    <div class="grid grid-cols-2 gap-4">
      <SelectField
        id="env"
        label="Tag"
        placeholder="Không có tag"
        options={[{ value: "", label: "Không có tag" }, ...envs.map((value) => ({ value, label: value }))]}
        value={form.env}
        onchange={(value) => (form.env = value)}
      />
      <SelectField
        id="driver"
        label="Loại database"
        placeholder="Chọn loại database…"
        options={Object.entries(drivers).map(([value, label]) => ({ value, label }))}
        value={form.driver}
        onchange={changeDriver}
      />
    </div>

    {#if form.driver === "sqlite"}
      <div class="flex items-end gap-2">
        <div class="flex flex-1 flex-col gap-1.5">
          <Label for="path" class="text-subtext text-[15px]">Đường dẫn file database</Label>
          <Input id="path" class={field} placeholder="/đường/dẫn/tới/app.db" autocomplete="off" bind:value={form.database} />
        </div>
        <Button variant="outline" class="h-[52px] px-6 text-base" disabled={busy} onclick={chooseFile}>Chọn file…</Button>
      </div>
    {:else if form.driver}
      <div class="grid grid-cols-[3fr_1fr] gap-4">
        <div class="flex flex-col gap-1.5">
          <Label for="host" class="text-subtext text-[15px]">Host</Label>
          <Input id="host" class={field} placeholder="localhost" autocomplete="off" bind:value={form.host} />
        </div>
        <div class="flex flex-col gap-1.5">
          <Label for="port" class="text-subtext text-[15px]">Port</Label>
          <Input
            id="port"
            class={field}
            inputmode="numeric"
            placeholder={String(defaultPorts[form.driver])}
            autocomplete="off"
            bind:value={() => form.port || "", (v) => (form.port = Number(String(v).replace(/\D/g, "")))}
          />
        </div>
      </div>

      <div class="grid grid-cols-2 gap-4">
        <div class="flex flex-col gap-1.5">
          <Label for="user" class="text-subtext text-[15px]">User</Label>
          <Input id="user" class={field} autocomplete="off" bind:value={form.user} />
        </div>
        <div class="flex flex-col gap-1.5">
          <Label for="password" class="text-subtext text-[15px]">Mật khẩu</Label>
          <Input
            id="password"
            type="password"
            class={field}
            placeholder={hadPassword ? "Đã lưu, để trống để giữ nguyên" : ""}
            autocomplete="off"
            bind:value={form.password}
          />
        </div>
        <div class="flex flex-col gap-1.5">
          <Label for="database" class="text-subtext text-[15px]">Database</Label>
          <Input id="database" class={field} placeholder="tên database" autocomplete="off" bind:value={form.database} />
        </div>
        <SelectField
          id="ssl"
          label="SSL mode"
          options={sslConfig.options.map((value) => ({ value, label: value }))}
          value={form.params?.[sslConfig.param] ?? sslConfig.fallback}
          onchange={(value) => (form.params = { ...form.params, [sslConfig.param]: value })}
        />
      </div>

      <Label class="text-subtext min-h-11 gap-2.5 text-base font-normal">
        <Checkbox bind:checked={() => !form.ask_password, (v) => (form.ask_password = !v)} />
        Lưu mật khẩu
      </Label>
    {/if}

    <p
      role="status"
      class={["text-[15px] wrap-anywhere empty:hidden", status.ok ? "text-success" : "text-destructive"]}
    >{status.text}</p>

    <div class="flex items-center gap-2 border-t pt-4">
      <Button variant="outline" class="h-[52px] px-6 text-base" disabled={busy || !form.driver} onclick={test}>Kiểm tra kết nối</Button>
      {#if form.id}
        <AlertDialog.Root>
          <AlertDialog.Trigger>
            {#snippet child({ props })}
              <Button {...props} variant="destructive" class="h-[52px] px-6 text-base" disabled={busy}>Xoá</Button>
            {/snippet}
          </AlertDialog.Trigger>
          <AlertDialog.Content>
            <AlertDialog.Header>
              <AlertDialog.Title>Xoá kết nối này?</AlertDialog.Title>
              <AlertDialog.Description>
                Cấu hình, mật khẩu và các query đã lưu của “{connections.selected?.name}” sẽ bị xoá. Dữ liệu trong database không bị ảnh hưởng.
              </AlertDialog.Description>
            </AlertDialog.Header>
            <AlertDialog.Footer>
              <AlertDialog.Cancel>Huỷ</AlertDialog.Cancel>
              <AlertDialog.Action variant="destructive" onclick={remove}>Xoá</AlertDialog.Action>
            </AlertDialog.Footer>
          </AlertDialog.Content>
        </AlertDialog.Root>
      {/if}
      <span class="flex-1"></span>
      <Button type="submit" class="h-[52px] px-6 text-base font-semibold" disabled={busy || !form.driver}>Kết nối</Button>
      <Button variant="outline" class="h-[52px] px-6 text-base" disabled={busy || !form.driver} onclick={save}>Lưu</Button>
    </div>
  </div>
</form>
