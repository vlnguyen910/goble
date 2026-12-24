import { isBinary, Op } from "$lib/api";

const numeric =
  /^(int|integer|bigint|smallint|tinyint|mediumint|int2|int4|int8|serial|bigserial|smallserial|numeric|decimal|real|double|float|float4|float8|money)\b/i;

export const isNumeric = (type: string) => numeric.test(type);

export function formatCell(cell: unknown): string {
  if (cell === null || cell === undefined) return "NULL";
  if (isBinary(cell)) return `binary · ${formatBytes(cell.size)}`;
  return String(cell);
}

function formatBytes(n: number): string {
  if (n < 1024) return `${n} B`;
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`;
  return `${(n / 1024 / 1024).toFixed(1)} MB`;
}

export const ops: { value: Op; label: string }[] = [
  { value: Op.OpContains, label: "chứa" },
  { value: Op.OpEq, label: "=" },
  { value: Op.OpNe, label: "≠" },
  { value: Op.OpGt, label: ">" },
  { value: Op.OpLt, label: "<" },
  { value: Op.OpNull, label: "là NULL" },
  { value: Op.OpNotNull, label: "khác NULL" },
];
