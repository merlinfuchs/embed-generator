const relativeUnits: [Intl.RelativeTimeFormatUnit, number][] = [
  ["year", 365 * 24 * 3600],
  ["month", 30 * 24 * 3600],
  ["day", 24 * 3600],
  ["hour", 3600],
  ["minute", 60],
  ["second", 1],
];

// Discord says "in a month" and "a day ago", never "next month" or "yesterday". Only the very
// moment is "now".
const formatter = new Intl.RelativeTimeFormat(undefined, { numeric: "always" });
const nowFormatter = new Intl.RelativeTimeFormat(undefined, {
  numeric: "auto",
});
const isEnglish = formatter.resolvedOptions().locale.startsWith("en");

// "in 3 hours", "2 days ago", from Unix seconds. Like Discord it counts in whole units, rounded
// down.
export function formatRelative(unix: number, nowUnix: number): string {
  const diff = unix - nowUnix;
  const abs = Math.abs(diff);
  if (abs < 1) return nowFormatter.format(0, "second");
  for (const [unit, seconds] of relativeUnits) {
    if (abs >= seconds) {
      const value = Math.trunc(abs / seconds);
      const formatted = formatter.format(diff < 0 ? -value : value, unit);
      if (value === 1 && isEnglish)
        return formatted.replace(/\b1\b/, unit === "hour" ? "an" : "a");
      return formatted;
    }
  }
  return "";
}
