import { describe, expect, it } from "vitest";
import { monthsFree } from "./plans";

describe("monthsFree", () => {
  it("counts the months a year saves", () => {
    expect(monthsFree(499, 4990)).toBe(2);
    expect(monthsFree(999, 9990)).toBe(2);
  });

  it("allows for a converted price that's a cent off", () => {
    expect(monthsFree(458, 4581)).toBe(2);
  });

  it("rounds down to whole months", () => {
    expect(monthsFree(499, 4999)).toBe(1);
  });

  it("is 0 when a year isn't cheaper", () => {
    expect(monthsFree(499, 5988)).toBe(0);
    expect(monthsFree(499, 7000)).toBe(0);
    expect(monthsFree(0, 4990)).toBe(0);
  });
});
