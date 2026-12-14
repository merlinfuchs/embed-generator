import { describe, expect, it } from "vitest";
import type { VariableWire } from "../api/wire";
import {
  type VariablesInfo,
  checkPlaceholder,
  commandArgFields,
  placeholderProblemText,
} from "./variables";

const v = (
  name: string,
  fields: VariableWire[] = [],
  type = fields.length ? "object" : "text",
): VariableWire => ({ name, description: "", type, fields });

const info: VariablesInfo = {
  settings: { scope: "message", enabled: true, guildId: null, channelId: null },
  variables: [v("server", [v("name"), v("id")]), v("channel", [v("name")])],
  functions: [],
  available: new Map([
    ["server", ["message", "component"]],
    ["channel", ["message", "component"]],
    ["user", ["component", "command"]],
  ]),
};

describe("checkPlaceholder", () => {
  it("accepts variables, fields, functions and strings", () => {
    expect(checkPlaceholder("server.name", info)).toBeNull();
    expect(checkPlaceholder('upper(server.name) + " user.x"', info)).toBeNull();
    expect(checkPlaceholder("let x = 1; x + 1", info)).toBeNull();
    expect(checkPlaceholder("channel.name ?? true", info)).toBeNull();
  });

  it("finds unknown names and fields", () => {
    expect(checkPlaceholder("nope", info)).toEqual({
      kind: "unknown",
      name: "nope",
    });
    expect(checkPlaceholder("server.nope", info)).toEqual({
      kind: "field",
      name: "server",
      field: "nope",
    });
  });

  it("finds fields read from a list instead of its items", () => {
    const withRoles: VariablesInfo = {
      ...info,
      variables: [v("user", [v("roles", [v("name")], "list")])],
    };
    const problem = checkPlaceholder("user.roles.name", withRoles);
    expect(problem).toEqual({
      kind: "list",
      name: "user.roles",
      field: "name",
    });
    expect(problem && placeholderProblemText(problem)).toBe(
      "{user.roles} is a list, so it has no name. Use {map(user.roles, .name)} for the name of each.",
    );
    expect(checkPlaceholder("map(user.roles, .name)", withRoles)).toBeNull();
  });

  it("tells where a name is available instead", () => {
    const problem = checkPlaceholder("user.mention", info);
    expect(problem).toEqual({
      kind: "unavailable",
      name: "user",
      scopes: ["component", "command"],
    });
    expect(problem && placeholderProblemText(problem)).toBe(
      "{user} only works in replies to buttons and select menus and replies to custom commands, so it's sent as written here.",
    );
  });
});

describe("checkPlaceholder in a webhook message", () => {
  it("sends every placeholder as written, functions too", () => {
    const webhook: VariablesInfo = {
      ...info,
      settings: { ...info.settings, scope: "webhook" },
    };
    expect(checkPlaceholder("now()", webhook)).toEqual({ kind: "webhook" });
    expect(checkPlaceholder("server.name", webhook)).toEqual({
      kind: "webhook",
    });
  });
});

describe("commandArgFields", () => {
  it("lists the options of a command by the type of their value", () => {
    expect(
      commandArgFields([
        { id: 1, name: "reason", description: "Why", type: 3 },
        { id: 2, name: "target", description: "Who", type: 6 },
        { id: 3, name: "", description: "", type: 3 },
      ]).args.map((f) => [f.name, f.type]),
    ).toEqual([
      ["reason", "text"],
      ["target", "user"],
    ]);
  });
});
