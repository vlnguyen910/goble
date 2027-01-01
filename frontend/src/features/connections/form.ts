import type { ConnForm, SavedConn } from "$lib/api";

export const drivers: Record<string, string> = {
  postgres: "PostgreSQL",
  mysql: "MySQL",
  sqlite: "SQLite",
};

export const defaultPorts: Record<string, number> = { postgres: 5432, mysql: 3306 };

export const envs = ["local", "dev", "staging", "production"];

export const colors = [
  { label: "Xanh dương", hex: "#89B4FA" },
  { label: "Tím", hex: "#CBA6F7" },
  { label: "Hồng", hex: "#F5C2E7" },
  { label: "Đỏ", hex: "#F38BA8" },
  { label: "Cam", hex: "#FAB387" },
  { label: "Vàng", hex: "#F9E2AF" },
  { label: "Xanh lá", hex: "#A6E3A1" },
  { label: "Xanh ngọc", hex: "#94E2D5" },
];

export const ssl: Record<string, { param: string; fallback: string; options: string[] }> = {
  postgres: {
    param: "sslmode",
    fallback: "prefer",
    options: ["disable", "allow", "prefer", "require", "verify-ca", "verify-full"],
  },
  mysql: {
    param: "tls",
    fallback: "false",
    options: ["false", "preferred", "skip-verify", "true"],
  },
};

export function emptyForm(): ConnForm {
  return {
    id: "",
    name: "",
    driver: "",
    host: "",
    port: 0,
    user: "",
    password: "",
    database: "",
    params: {},
    color: colors[0].hex,
    env: "",
    ask_password: false,
  };
}

export function formFrom(saved: SavedConn): ConnForm {
  const { has_password, ...fields } = saved;
  return { ...emptyForm(), ...fields, params: { ...saved.params } };
}

export function formSnapshot(form: ConnForm): string {
  const source = form.params ?? {};
  const params = Object.keys(source)
    .sort()
    .map((key) => [key, source[key]]);
  return JSON.stringify({ ...form, params });
}

export function displayName(form: ConnForm): string {
  const base = form.database.split(/[\\/]/).pop();
  return form.name.trim() || base || form.host;
}

export function describe(conn: SavedConn): string {
  const target = conn.driver === "sqlite" ? conn.database : [conn.host, conn.database].filter(Boolean).join("/");
  return [drivers[conn.driver] ?? conn.driver, target].filter(Boolean).join(" · ");
}
