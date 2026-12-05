import { expect, test } from "vitest";
import type { StickyMessageWire } from "../api/wire";
import { cooldownOptions, formatCooldown, stickyState } from "./sticky";

test("formats waits", () => {
  expect(formatCooldown(15)).toBe("15 seconds");
  expect(formatCooldown(60)).toBe("minute");
  expect(formatCooldown(300)).toBe("5 minutes");
  expect(formatCooldown(3600)).toBe("hour");
  expect(formatCooldown(90)).toBe("90 seconds");
});

test("keeps a custom wait in the options", () => {
  expect(cooldownOptions(15)).toHaveLength(5);
  expect(cooldownOptions(30).map((o) => o.value)).toEqual([
    "5",
    "15",
    "30",
    "60",
    "300",
    "900",
  ]);
});

test("tells stopped from paused", () => {
  const msg = { enabled: false, last_error: null } as StickyMessageWire;
  expect(stickyState(msg)).toBe("paused");
  expect(stickyState({ ...msg, last_error: "gone" })).toBe("stopped");
  expect(stickyState({ ...msg, enabled: true })).toBe("active");
});
