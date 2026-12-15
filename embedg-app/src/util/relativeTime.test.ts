import { expect, test } from "vitest";
import { formatRelative } from "./relativeTime";

test("relative times count in whole units, in both directions", () => {
  const now = 1_000_000;
  expect(formatRelative(now + 3 * 3600 + 59, now)).toBe("in 3 hours");
  expect(formatRelative(now - 2 * 86400, now)).toBe("2 days ago");
  expect(formatRelative(now - 90, now)).toBe("a minute ago");
  expect(formatRelative(now + 3600, now)).toBe("in an hour");
  expect(formatRelative(now, now)).toBe("now");
});

test("never says next or last, like Discord", () => {
  const now = 1_000_000;
  expect(formatRelative(now + 31 * 86400, now)).toBe("in a month");
  expect(formatRelative(now - 86400, now)).toBe("a day ago");
  expect(formatRelative(now + 2 * 365 * 86400, now)).toBe("in 2 years");
});
