const relativeUnits: [Intl.RelativeTimeFormatUnit, number][] = [
  ["year", 365 * 24 * 3600],
  ["month", 30 * 24 * 3600],
  ["day", 24 * 3600],
  ["hour", 3600],
  ["minute", 60],
  ["second", 1],
];

// "in 3 hours", "2 days ago", from Unix seconds. Like Discord it counts in whole units, rounded
// down.
export function formatRelative(unix: number, nowUnix: number): string {
  const diff = unix - nowUnix;
  const abs = Math.abs(diff);
  for (const [unit, seconds] of relativeUnits) {
    if (abs >= seconds || unit === "second") {
      const value = Math.trunc(abs / seconds);
      // Discord says "in a month" and "a day ago", never "next month" or "yesterday". Only the
      // very moment is "now".
      const formatter = new Intl.RelativeTimeFormat(undefined, {
        numeric: value === 0 ? "auto" : "always",
      });
      const formatted = formatter.format(diff < 0 ? -value : value, unit);
      if (value === 1 && formatter.resolvedOptions().locale.startsWith("en"))
        return formatted.replace(/\b1\b/, unit === "hour" ? "an" : "a");
      return formatted;
    }
  }
  return "";
}
