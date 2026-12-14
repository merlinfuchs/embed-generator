import { beforeEach, expect, test } from "vitest";
import {
  type ActionCondition,
  type MessageAction,
  messageActionSchema,
} from "../discord/schema";
import { useCommandActionsStore } from "./actions";
import { actionRoleIds, hasCheckBefore } from "./actionSetSlice";

const CMD = "cmd";

beforeEach(() => {
  useCommandActionsStore.getState().setActionSet(CMD, {
    actions: [
      {
        id: 1,
        type: 3,
        target_id: "50",
        public: false,
        allow_role_mentions: false,
        disable_default_response: false,
      },
    ],
  });
});

function firstAction() {
  return useCommandActionsStore.getState().actions[CMD].actions[0];
}

test("a role action can act on a command option and back on whoever uses it", () => {
  const { setActionUser } = useCommandActionsStore.getState();

  setActionUser(CMD, 0, { source: "option", name: "member" });
  expect(firstAction()).toMatchObject({
    user: { source: "option", name: "member" },
  });

  setActionUser(CMD, 0, undefined);
  expect("user" in firstAction()).toBe(false);
});

test("switching between role actions keeps the member", () => {
  const { setActionUser, setActionType } = useCommandActionsStore.getState();
  setActionUser(CMD, 0, { source: "selected" });

  setActionType(CMD, 0, 2);
  expect(firstAction()).toMatchObject({
    type: 2,
    user: { source: "selected" },
  });

  setActionType(CMD, 0, 1);
  expect("user" in firstAction()).toBe(false);
});

test("a role action can give several roles", () => {
  const { setActionRoleIds } = useCommandActionsStore.getState();

  setActionRoleIds(CMD, 0, ["50", "51", "52"]);
  expect(firstAction()).toMatchObject({
    target_id: "50",
    role_ids: ["50", "51", "52"],
  });
  expect(messageActionSchema.safeParse(firstAction()).success).toBe(true);

  setActionRoleIds(CMD, 0, []);
  expect(firstAction()).toMatchObject({ target_id: "", role_ids: [] });
  expect(messageActionSchema.safeParse(firstAction()).success).toBe(false);
});

test("an older role action has its one role in target_id", () => {
  expect(actionRoleIds({ target_id: "50" })).toEqual(["50"]);
  expect(actionRoleIds({ target_id: "50", role_ids: null })).toEqual(["50"]);
  expect(actionRoleIds({ target_id: "50", role_ids: ["50", "51"] })).toEqual([
    "50",
    "51",
  ]);
  expect(actionRoleIds({ target_id: "" })).toEqual([]);
});

test("a role action takes at most 10 roles", () => {
  const action = {
    id: 1,
    type: 3,
    target_id: "1",
    role_ids: Array.from({ length: 11 }, (_, i) => String(i + 1)),
  };
  expect(messageActionSchema.safeParse(action).success).toBe(false);
});

test("switching between role actions keeps the roles", () => {
  const { setActionRoleIds, setActionType } = useCommandActionsStore.getState();
  setActionRoleIds(CMD, 0, ["50", "51"]);

  setActionType(CMD, 0, 2);
  expect(firstAction()).toMatchObject({
    type: 2,
    target_id: "50",
    role_ids: ["50", "51"],
  });

  setActionType(CMD, 0, 1);
  expect("role_ids" in firstAction()).toBe(false);
});

test("only role actions take a member", () => {
  const { setActionType, setActionUser } = useCommandActionsStore.getState();
  setActionType(CMD, 0, 1);
  setActionUser(CMD, 0, { source: "selected" });

  expect("user" in firstAction()).toBe(false);
});

test("the schema keeps the member of a role action", () => {
  const parsed = messageActionSchema.parse({
    type: 3,
    target_id: "50",
    user: { source: "form_field", name: "who" },
  });
  expect(parsed).toMatchObject({ user: { source: "form_field", name: "who" } });

  expect(
    messageActionSchema.safeParse({
      type: 3,
      target_id: "50",
      user: { source: "everyone" },
    }).success,
  ).toBe(false);
});

test("a check can be put in front of a role action", () => {
  const { addCheckBefore } = useCommandActionsStore.getState();
  addCheckBefore(CMD, 0);

  const actions = useCommandActionsStore.getState().actions[CMD].actions;
  expect(actions.map((a) => a.type)).toEqual([15, 3]);
  expect(actions[0]).toMatchObject({
    conditions: [{ type: "has_permissions", permissions: "268435456" }],
  });
  expect(messageActionSchema.safeParse(actions[0]).success).toBe(true);
  expect(hasCheckBefore({ actions }, 1)).toBe(true);
});

test("a check that requires nothing doesn't count as one", () => {
  const check = (permissions: string, role_ids: string[]) =>
    ({
      type: 10,
      id: 1,
      permissions,
      role_ids,
      disable_default_response: false,
    }) as MessageAction;
  const role = { type: 3, id: 2, target_id: "50" } as MessageAction;

  expect(hasCheckBefore({ actions: [check("0", []), role] }, 1)).toBe(false);
  expect(hasCheckBefore({ actions: [check("", []), role] }, 1)).toBe(false);
  expect(hasCheckBefore({ actions: [check("8", []), role] }, 1)).toBe(true);
  expect(hasCheckBefore({ actions: [check("0", ["7"]), role] }, 1)).toBe(true);
  expect(hasCheckBefore({ actions: [role, check("8", [])] }, 1)).toBe(false);
});

test("a check counts when a condition limits who can use it", () => {
  const check = (conditions: ActionCondition[]) =>
    ({
      type: 15,
      id: 1,
      conditions,
      disable_default_response: false,
    }) as MessageAction;
  const role = {
    type: 3,
    id: 2,
    target_id: "50",
    user: { source: "option", name: "member" },
  } as MessageAction;
  const counts = (conditions: ActionCondition[]) =>
    hasCheckBefore({ actions: [check(conditions), role] }, 1);

  expect(counts([{ type: "has_roles", role_ids: ["7"] }])).toBe(true);
  expect(counts([{ type: "has_permissions", permissions: "8" }])).toBe(true);
  expect(
    counts([{ type: "outranks", user: { source: "option", name: "member" } }]),
  ).toBe(true);
  expect(
    counts([{ type: "outranks", user: { source: "option", name: "other" } }]),
  ).toBe(false);
  expect(
    counts([
      {
        type: "has_roles",
        user: { source: "option", name: "member" },
        role_ids: ["7"],
      },
    ]),
  ).toBe(false);
  expect(
    counts([{ type: "not_self", user: { source: "option", name: "member" } }]),
  ).toBe(false);
});

test("a check needs at least one condition", () => {
  const { setActionType, setActionConditions } =
    useCommandActionsStore.getState();
  setActionType(CMD, 0, 15);
  expect(messageActionSchema.safeParse(firstAction()).success).toBe(false);

  setActionConditions(CMD, 0, [
    { type: "not_self", user: { source: "option", name: "member" } },
  ]);
  expect(messageActionSchema.safeParse(firstAction()).success).toBe(true);
  expect(firstAction()).toMatchObject({
    conditions: [{ type: "not_self" }],
  });
});

test("a new check takes an error response", () => {
  const { setActionType, setActionDisableDefaultResponse, setActionText } =
    useCommandActionsStore.getState();
  setActionType(CMD, 0, 15);
  setActionDisableDefaultResponse(CMD, 0, true);
  setActionText(CMD, 0, "Staff only.");

  expect(firstAction()).toMatchObject({
    disable_default_response: true,
    text: "Staff only.",
  });
});

test("switching a Check Permissions action keeps what it checks", () => {
  const { setActionSet, setActionType } = useCommandActionsStore.getState();
  setActionSet(CMD, {
    actions: [
      {
        id: 1,
        type: 10,
        permissions: "8",
        role_ids: ["7"],
        disable_default_response: true,
        text: "Staff only.",
      },
    ],
  });
  setActionType(CMD, 0, 15);

  expect(firstAction()).toEqual({
    id: 1,
    type: 15,
    conditions: [
      { type: "has_permissions", permissions: "8" },
      { type: "has_roles", role_ids: ["7"] },
    ],
    disable_default_response: true,
    text: "Staff only.",
  });
  expect(messageActionSchema.safeParse(firstAction()).success).toBe(true);
});

test("Check Permissions actions don't take conditions", () => {
  const parsed = messageActionSchema.parse({
    id: 1,
    type: 10,
    permissions: "0",
    role_ids: [],
    disable_default_response: false,
    conditions: [{ type: "has_roles", role_ids: ["7"] }],
  });
  expect("conditions" in parsed).toBe(false);
});

test("a text condition that contains nothing doesn't validate", () => {
  const { setActionType, setActionConditions } =
    useCommandActionsStore.getState();
  setActionType(CMD, 0, 15);
  setActionConditions(CMD, 0, [
    { type: "compare", text: "{{.User.ID}}", operator: "contains", value: "" },
  ]);
  expect(messageActionSchema.safeParse(firstAction()).success).toBe(false);
});

test("a condition without permissions doesn't validate", () => {
  const { setActionType, setActionConditions } =
    useCommandActionsStore.getState();
  setActionType(CMD, 0, 15);
  setActionConditions(CMD, 0, [{ type: "has_permissions", permissions: "0" }]);
  expect(messageActionSchema.safeParse(firstAction()).success).toBe(false);
});

test("a text condition without a value loads, as the server leaves it out", () => {
  const parsed = messageActionSchema.safeParse({
    id: 1,
    type: 15,
    disable_default_response: false,
    conditions: [
      { type: "compare", text: "{{.Channel.ID}}", operator: "not_equals" },
    ],
  });
  expect(parsed.success).toBe(true);
});
