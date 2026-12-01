import { beforeEach, expect, test } from "vitest";
import { messageActionSchema } from "../discord/schema";
import { useCommandActionsStore } from "./actions";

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
  expect(actions.map((a) => a.type)).toEqual([10, 3]);
  expect(messageActionSchema.safeParse(actions[0]).success).toBe(true);
});
