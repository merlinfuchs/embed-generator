import { describe, expect, it } from "vitest";
import {
  applyVariablesPreview,
  placeholderAtCursor,
  scanVariables,
  sendsSameWithVariables,
  usesLegacyTemplates,
} from "./variables";
import type { Message } from "./schema";

const seg = (text: string, placeholder: boolean) => ({ text, placeholder });
const scan = (text: string) =>
  scanVariables(text).map((s) => seg(s.text, s.placeholder));

describe("scanVariables", () => {
  // The same cases as the server's scanner in actions/variables/scan_test.go.
  it.each<[string, { text: string; placeholder: boolean }[]]>([
    ["", []],
    ["hello", [seg("hello", false)]],
    ["{user}", [seg("user", true)]],
    [
      "Hi {user.mention}!",
      [seg("Hi ", false), seg("user.mention", true), seg("!", false)],
    ],
    ["{a}{b}", [seg("a", true), seg("b", true)]],
    ["{_x}", [seg("_x", true)]],
    ['{a + "}"}', [seg('a + "}"', true)]],
    ["{x + `}`}", [seg("x + `}`", true)]],
    ['{f({"a": 1})}', [seg('f({"a": 1})', true)]],
    ["\\{user}", [seg("{user}", false)]],
    ["a \\{b} {c}", [seg("a {b} ", false), seg("c", true)]],
    ['{"a": 1}', [seg('{"a": 1}', false)]],
    ["{ x }", [seg("{ x }", false)]],
    ["{}", [seg("{}", false)]],
    ["{1}", [seg("{1}", false)]],
    ["{#if x}", [seg("{#if x}", false)]],
    ["{{ .User.Mention }}", [seg("{{ .User.Mention }}", false)]],
    ["{user", [seg("{user", false)]],
    ["{user\n}", [seg("{user\n}", false)]],
    [
      "{a} {b\nc} {d}",
      [seg("a", true), seg(" {b\nc} ", false), seg("d", true)],
    ],
    ["{ä}", [seg("{ä}", false)]],
  ])("scans %j", (text, want) => {
    expect(scan(text)).toEqual(want);
  });

  it("keeps the offsets of the raw text", () => {
    const [literal, placeholder] = scanVariables("\\{a} {b}");
    expect([literal.start, literal.end]).toEqual([0, 5]);
    expect([placeholder.start, placeholder.end]).toEqual([5, 8]);
  });
});

describe("placeholderAtCursor", () => {
  it("finds the name typed after a brace", () => {
    expect(placeholderAtCursor("Hi {user.men", 12)).toEqual({
      start: 3,
      query: "user.men",
    });
  });

  it("ignores escaped braces and finished placeholders", () => {
    expect(placeholderAtCursor("\\{user", 6)).toBeNull();
    expect(placeholderAtCursor("{user} ", 7)).toBeNull();
  });
});

describe("sendsSameWithVariables", () => {
  it("is true without anything the new variables would change", () => {
    expect(sendsSameWithVariables({ content: "Hello {} { x }" })).toBe(true);
  });

  it("is false for old templates, placeholders and escapes", () => {
    expect(sendsSameWithVariables({ content: "{{.User}}" })).toBe(false);
    expect(sendsSameWithVariables({ content: "{user}" })).toBe(false);
    expect(sendsSameWithVariables({ content: "\\{" })).toBe(false);
  });
});

describe("usesLegacyTemplates", () => {
  it("looks for double braces", () => {
    expect(usesLegacyTemplates({ content: "{{ .Server.Name }}" })).toBe(true);
    expect(usesLegacyTemplates({ content: "{server.name}" })).toBe(false);
  });
});

describe("applyVariablesPreview", () => {
  it("replaces the filled in placeholders and keeps the others", () => {
    const msg = {
      content: "Hi {user}, {nope}!",
      embeds: [],
      components: [],
    } as unknown as Message;
    const res = applyVariablesPreview(msg, [
      [
        { start: 3, end: 9, value: "Merlin" },
        { start: 11, end: 17, value: null },
      ],
    ]);
    expect(res.content).toBe("Hi Merlin, {nope}!");
  });
});
