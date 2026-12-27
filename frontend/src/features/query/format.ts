import type { StatementResult } from "$lib/api";

const relative = new Intl.RelativeTimeFormat("vi", { numeric: "auto" });
const units: [Intl.RelativeTimeFormatUnit, number][] = [
  ["year", 31536000],
  ["month", 2592000],
  ["week", 604800],
  ["day", 86400],
  ["hour", 3600],
  ["minute", 60],
];

export function timeAgo(value: string): string {
  const seconds = (Date.now() - new Date(value).getTime()) / 1000;
  const unit = units.find(([, size]) => seconds >= size);
  return unit ? relative.format(-Math.floor(seconds / unit[1]), unit[0]) : "vừa xong";
}

export function describeResult(r: StatementResult): string {
  const time = `${r.duration_ms} ms`;
  if (r.error) return time;
  if (r.columns?.length) {
    const n = r.rows?.length ?? 0;
    return `${r.truncated ? `${n} dòng đầu` : `${n} dòng`} · ${time}`;
  }
  return r.affected === null ? time : `${r.affected} dòng bị ảnh hưởng · ${time}`;
}
