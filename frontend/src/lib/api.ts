export * as ConnectionService from "../../bindings/github.com/vlnguyen910/goble/internal/app/connectionservice";
export * as DatabaseService from "../../bindings/github.com/vlnguyen910/goble/internal/app/databaseservice";
export type { SavedConn } from "../../bindings/github.com/vlnguyen910/goble/internal/storage/models";
export type { ConnForm, Page, ReferenceCount, Result } from "../../bindings/github.com/vlnguyen910/goble/internal/app/models";
export type { Browse, Column, Filter, ForeignKey, Reference, Sort, Table } from "../../bindings/github.com/vlnguyen910/goble/internal/db/models";
export { Op } from "../../bindings/github.com/vlnguyen910/goble/internal/db/models";

export type Binary = { kind: "binary"; size: number };
export type Cell = string | Binary | null;

export function isBinary(cell: unknown): cell is Binary {
  return typeof cell === "object" && cell !== null && (cell as Binary).kind === "binary";
}

export function errorMessage(err: unknown): string {
  if (err instanceof Error) return err.message;
  return String(err);
}
