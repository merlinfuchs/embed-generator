import type { StickyMessageWire } from "../api/wire";

export function formatCooldown(seconds: number) {
  if (seconds % 3600 === 0) return plural(seconds / 3600, "hour");
  if (seconds % 60 === 0) return plural(seconds / 60, "minute");
  return plural(seconds, "second");
}

function plural(count: number, unit: string) {
  return count === 1 ? unit : `${count} ${unit}s`;
}

const COOLDOWNS = [5, 15, 60, 300, 900];

/** The waits to pick from, including the current one if it was set to something else. */
export function cooldownOptions(current: number) {
  const values = COOLDOWNS.includes(current)
    ? COOLDOWNS
    : [...COOLDOWNS, current].sort((a, b) => a - b);

  return values.map((seconds) => ({
    value: String(seconds),
    label: seconds % 60 === 0 ? `${seconds / 60} min` : `${seconds} sec`,
  }));
}

/** Stopped ones were disabled by the server, which says why. */
export function stickyState(msg: StickyMessageWire) {
  if (msg.enabled) return "active";
  return msg.last_error ? "stopped" : "paused";
}
