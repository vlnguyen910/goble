export * as ConnectionService from "../../bindings/github.com/vlnguyen910/goble/internal/app/connectionservice";
export * as DatabaseService from "../../bindings/github.com/vlnguyen910/goble/internal/app/databaseservice";
export * as QueryService from "../../bindings/github.com/vlnguyen910/goble/internal/app/queryservice";
export type { SavedConn, SavedQuery } from "../../bindings/github.com/vlnguyen910/goble/internal/storage/models";
export { ExportFormat } from "../../bindings/github.com/vlnguyen910/goble/internal/app/models";
export type { ConnForm, StatementResult, TablePage } from "../../bindings/github.com/vlnguyen910/goble/internal/app/models";
export type { Browse, Change, Column, Filter, ForeignKey, SchemaColumns, Sort, Table } from "../../bindings/github.com/vlnguyen910/goble/internal/db/models";
export { ChangeKind, Op } from "../../bindings/github.com/vlnguyen910/goble/internal/db/models";

export type Binary = { kind: "binary"; size: number };
export type Cell = string | Binary | null;

export function isBinary(cell: unknown): cell is Binary {
  return typeof cell === "object" && cell !== null && (cell as Binary).kind === "binary";
}

export function errorMessage(err: unknown): string {
  if (err instanceof Error) return err.message;
  return String(err);
}
