import { describe, expect, it } from "vitest";
import { monthsFree } from "./plans";

describe("monthsFree", () => {
  it("counts the months a year saves", () => {
    expect(monthsFree(499, 4990)).toBe(2);
    expect(monthsFree(999, 9990)).toBe(2);
  });

  it("rounds a year at a round price to the nearest month", () => {
    expect(monthsFree(499, 5000)).toBe(2);
    expect(monthsFree(999, 10000)).toBe(2);
    expect(monthsFree(458, 4590)).toBe(2);
    expect(monthsFree(499, 5500)).toBe(1);
  });

  it("is 0 when a year saves less than half a month", () => {
    expect(monthsFree(499, 5988)).toBe(0);
    expect(monthsFree(499, 5900)).toBe(0);
    expect(monthsFree(499, 7000)).toBe(0);
    expect(monthsFree(0, 5000)).toBe(0);
  });
});
