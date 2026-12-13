import { screen } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { COMPONENTS_V2_FLAG, messageDocumentStore } from "../state/document";
import { useSendSettingsStore } from "../state/sendSettings";
import {
  currentComponents,
  editorUser,
  loadMessage,
  renderEditor,
} from "../test/editor";
import EditorComponents from "./EditorComponents";

vi.mock("../util/premium", () => ({
  usePremiumGuildFeatures: () => ({
    max_actions_per_component: 5,
  }),
  usePremiumUserFeatures: () => ({}),
}));

/** A row holding a select menu with the given option labels. */
function selectMenuMessage(labels: string[]) {
  return {
    content: "",
    flags: COMPONENTS_V2_FLAG,
    components: [
      {
        type: 1,
        components: [
          {
            type: 3,
            placeholder: "Pick one",
            options: labels.map((label, i) => ({
              type: 3,
              label,
              action_set_id: `set-${i}`,
            })),
          },
        ],
      },
    ],
    actions: Object.fromEntries(
      labels.map((_, i) => [`set-${i}`, { actions: [] }]),
    ),
  };
}

function firstSelectMenu() {
  const components = currentComponents() as {
    components: {
      type: number;
      max_values?: number;
      action_set_id?: string;
      options?: { label: string }[];
    }[];
  }[];

  return components[0].components[0];
}

beforeEach(() => {
  loadMessage(selectMenuMessage(["One", "Two"]));
});

afterEach(() => {
  useSendSettingsStore.setState({ mode: "webhook" });
});

test("a select menu row added from the menu holds a select menu", async () => {
  useSendSettingsStore.setState({ mode: "channel" });
  loadMessage({ content: "", flags: COMPONENTS_V2_FLAG, components: [] });
  renderEditor(<EditorComponents defaultCollapsed={false} />);

  await editorUser().click(
    screen.getByRole("button", { name: /Add Component/ }),
  );
  await editorUser().click(screen.getByRole("button", { name: "Select Menu" }));

  expect(currentComponents()).toMatchObject([
    { type: 1, components: [{ type: 3, options: [] }] },
  ]);
});

test("webhooks can't send select menus, so the menu doesn't offer them", async () => {
  loadMessage({ content: "", flags: COMPONENTS_V2_FLAG, components: [] });
  renderEditor(<EditorComponents defaultCollapsed={false} />);

  await editorUser().click(
    screen.getByRole("button", { name: /Add Component/ }),
  );

  expect(screen.queryByRole("button", { name: "Select Menu" })).toBeNull();
  expect(
    screen.getByRole("button", { name: "Button Row" }),
  ).toBeInTheDocument();
});

test("adding an option gives it an action set", async () => {
  renderEditor(<EditorComponents defaultCollapsed={false} />);

  await editorUser().click(screen.getByRole("button", { name: "Add Option" }));

  const options = firstSelectMenu().options ?? [];
  expect(options).toHaveLength(3);

  const added = options[2] as unknown as { action_set_id: string };
  expect(messageDocumentStore.getState().actions[added.action_set_id]).toEqual({
    actions: [],
  });
});

test("typing an option label reaches the message", async () => {
  renderEditor(<EditorComponents defaultCollapsed={false} />);

  await editorUser().type(screen.getAllByLabelText("Label")[0], "!");

  expect(firstSelectMenu().options?.[0].label).toBe("One!");
});

test("reordering options reorders them in the message", async () => {
  renderEditor(<EditorComponents defaultCollapsed={false} />);

  // Only the first option can move down, the last only up.
  await editorUser().click(
    screen.getAllByRole("button", { name: "Move down" })[0],
  );

  expect(firstSelectMenu().options).toMatchObject([
    { label: "Two" },
    { label: "One" },
  ]);
});

test("removing an option drops its action set", async () => {
  renderEditor(<EditorComponents defaultCollapsed={false} />);
  const before = Object.keys(messageDocumentStore.getState().actions);

  await editorUser().click(
    screen.getAllByRole("button", { name: "Remove" })[1],
  );

  expect(firstSelectMenu().options).toMatchObject([{ label: "Two" }]);
  const after = Object.keys(messageDocumentStore.getState().actions);
  expect(after).toHaveLength(before.length - 1);
  expect(after).not.toContain("set-0");
});

test("clearing options empties the menu and its options' action sets", async () => {
  renderEditor(<EditorComponents defaultCollapsed={false} />);

  await editorUser().click(
    screen.getByRole("button", { name: "Clear Options" }),
  );

  expect(firstSelectMenu().options).toEqual([]);
  // Only the menu's own action set is left.
  expect(Object.keys(messageDocumentStore.getState().actions)).toEqual([
    firstSelectMenu().action_set_id,
  ]);
});

test("duplicating an option copies it without sharing the action set", async () => {
  renderEditor(<EditorComponents defaultCollapsed={false} />);

  await editorUser().click(
    screen.getAllByRole("button", { name: "Duplicate" })[1],
  );

  const options = (firstSelectMenu().options ?? []) as unknown as {
    label: string;
    action_set_id: string;
  }[];
  expect(options.map((o) => o.label)).toEqual(["One", "One", "Two"]);
  expect(options[0].action_set_id).not.toBe(options[1].action_set_id);
});

test("clearing after use is off until turned on", async () => {
  renderEditor(<EditorComponents defaultCollapsed={false} />);
  const toggle = screen.getByRole("checkbox", {
    name: "Show the placeholder again after each pick",
  });
  expect(firstSelectMenu()).toMatchObject({ reset_selection: undefined });

  await editorUser().click(toggle);
  expect(firstSelectMenu()).toMatchObject({ reset_selection: true });

  await editorUser().click(toggle);
  expect(firstSelectMenu()).toMatchObject({ reset_selection: undefined });
});

test("a menu that picks more than one runs its own actions instead of the options'", async () => {
  renderEditor(<EditorComponents defaultCollapsed={false} />);
  expect(screen.getAllByRole("button", { name: "Add Action" })).toHaveLength(2);

  await editorUser().type(screen.getByLabelText("Max Choices"), "2");

  const menu = firstSelectMenu();
  expect(menu.max_values).toBe(2);
  // Only the menu's actions are left to add to.
  expect(screen.getAllByRole("button", { name: "Add Action" })).toHaveLength(1);

  await editorUser().click(screen.getByRole("button", { name: "Add Action" }));
  const actions = messageDocumentStore.getState().actions;
  expect(actions[menu.action_set_id ?? ""]?.actions).toHaveLength(1);
});

test("a menu whose action set is missing gets one when it picks more than one", async () => {
  renderEditor(<EditorComponents defaultCollapsed={false} />);
  // Saved before menus had actions of their own: the ID without a set.
  const setId = firstSelectMenu().action_set_id ?? "";
  messageDocumentStore.setState((state) => {
    delete state.actions[setId];
  });

  await editorUser().type(screen.getByLabelText("Max Choices"), "2");

  expect(messageDocumentStore.getState().actions[setId]).toEqual({
    actions: [],
  });
});
