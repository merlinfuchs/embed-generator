import { expect, test } from "vitest";
import {
  formatEmbedTimestamp,
  formatTimestamp,
  isValidTimestamp,
  timestampMarkdown,
  unixSeconds,
} from "./timestamp";

test("the markdown is the unix time in seconds and the style", () => {
  expect(unixSeconds("2026-11-10T06:15:00.900Z")).toBe(1794291300);
  expect(timestampMarkdown(1794291300, "R")).toBe("<t:1794291300:R>");
  expect(timestampMarkdown(1794291300)).toBe("<t:1794291300>");
});

test("every style produces text", () => {
  for (const style of ["d", "D", "t", "T", "f", "F", "s", "S", "R"] as const) {
    expect(formatTimestamp(1794291300, style, 1794291300)).not.toBe("");
  }
});

test("only times a date can hold are valid", () => {
  expect(isValidTimestamp(1794291300)).toBe(true);
  expect(isValidTimestamp(-100)).toBe(true);
  expect(isValidTimestamp(99999999999999)).toBe(false);
});

test("an embed timestamp says today, yesterday or the date, with the time", () => {
  const now = new Date(2026, 11, 14, 15, 0);
  const time = (d: Date) =>
    d.toLocaleTimeString(undefined, { hour: "numeric", minute: "2-digit" });

  const today = new Date(2026, 11, 14, 9, 5);
  expect(formatEmbedTimestamp(today, now)).toBe(`Today at ${time(today)}`);

  const yesterday = new Date(2026, 11, 13, 23, 59);
  expect(formatEmbedTimestamp(yesterday, now)).toBe(
    `Yesterday at ${time(yesterday)}`,
  );

  const older = new Date(2026, 10, 2, 9, 5);
  expect(formatEmbedTimestamp(older, now)).toBe(
    `${older.toLocaleDateString(undefined, { year: "numeric", month: "2-digit", day: "2-digit" })} ${time(older)}`,
  );
});
