export * as ConnectionService from "../../bindings/github.com/vlnguyen910/goble/internal/app/connectionservice";
export * as DatabaseService from "../../bindings/github.com/vlnguyen910/goble/internal/app/databaseservice";
export type { ConnForm, Result } from "../../bindings/github.com/vlnguyen910/goble/internal/app/models";
export type { SavedConn } from "../../bindings/github.com/vlnguyen910/goble/internal/storage/models";
export type { Table, Column } from "../../bindings/github.com/vlnguyen910/goble/internal/db/models";

export type Binary = { kind: "binary"; size: number };
export type Cell = string | Binary | null;

export function isBinary(cell: unknown): cell is Binary {
  return typeof cell === "object" && cell !== null && (cell as Binary).kind === "binary";
}

export function errorMessage(err: unknown): string {
  if (err instanceof Error) return err.message;
  return String(err);
}
