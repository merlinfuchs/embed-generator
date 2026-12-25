import { beforeEach, expect, test } from "vitest";
import {
  componentEmbedPayload,
  componentEmbedStore,
  replaceComponentEmbed,
} from "./componentEmbed";
import { addCollapsible } from "./collapsible";
import type { CollapsibleItemNode, MenuItemNode } from "./document";
import { childIds } from "./documentConvert";
import { addOverflowMenu } from "./overflowMenu";

function containerId() {
  const state = componentEmbedStore.getState();
  return childIds(state.nodes[state.rootId], "components")[0];
}

beforeEach(() => {
  componentEmbedStore.getState().clear();
});

test("the document holds an empty container", () => {
  expect(componentEmbedStore.getState().nodes[containerId()]?.type).toBe(
    "container",
  );
  expect(componentEmbedPayload()).toEqual({
    component: { type: 17, components: [] },
  });
});

test("the payload is the container without the editor's own fields", () => {
  const { insert } = componentEmbedStore.getState();

  insert(containerId(), "components", "end", {
    type: "textDisplay",
    content: "# Patch Notes",
  });
  const rowId = insert(containerId(), "components", "end", {
    type: "actionRow",
  });
  insert(rowId, "components", "end", {
    type: "button",
    style: 5,
    label: "Open",
    url: "https://message.style",
  });

  expect(componentEmbedPayload()).toEqual({
    component: {
      type: 17,
      components: [
        { type: 10, content: "# Patch Notes" },
        {
          type: 1,
          components: [
            { type: 2, style: 5, label: "Open", url: "https://message.style" },
          ],
        },
      ],
    },
  });
});

test("a custom emoji keeps its id", () => {
  const rowId = componentEmbedStore
    .getState()
    .insert(containerId(), "components", "end", { type: "actionRow" });
  componentEmbedStore.getState().insert(rowId, "components", "end", {
    type: "button",
    style: 5,
    label: "",
    url: "https://message.style",
    emoji: { id: "123", name: "wave", animated: false },
  });

  expect(componentEmbedPayload()?.component.components).toEqual([
    {
      type: 1,
      components: [
        {
          type: 2,
          style: 5,
          label: "",
          url: "https://message.style",
          emoji: { id: "123", name: "wave", animated: false },
        },
      ],
    },
  ]);
});

test("collapsibles and overflow menus leave only what Discord reads", () => {
  const state = componentEmbedStore.getState();
  const collapsibleId = addCollapsible(state, containerId());
  const [itemId] = childIds(
    componentEmbedStore.getState().nodes[collapsibleId],
    "items",
  );
  state.update<CollapsibleItemNode>(itemId, { label: "Rules" });
  const rowId = state.insert(containerId(), "components", "end", {
    type: "actionRow",
  });
  const menuId = addOverflowMenu(state, rowId, "components", false);
  const [groupId] = childIds(
    componentEmbedStore.getState().nodes[menuId],
    "groups",
  );
  const [menuItemId] = childIds(
    componentEmbedStore.getState().nodes[groupId],
    "components",
  );
  state.update<MenuItemNode>(menuItemId, {
    label: "Docs",
    url: "https://message.style",
  });

  expect(componentEmbedPayload()?.component.components).toEqual([
    {
      type: 24,
      items: [{ label: "Rules", components: [{ type: 10, content: "" }] }],
    },
    {
      type: 1,
      components: [
        {
          type: 25,
          groups: [
            {
              components: [
                {
                  type: 26,
                  style: 3,
                  label: "Docs",
                  url: "https://message.style",
                },
              ],
            },
          ],
        },
      ],
    },
  ]);
});

test("a pasted container replaces the component embed", () => {
  replaceComponentEmbed({
    type: 17,
    accent_color: 0xff0000,
    components: [{ type: 10, content: "Pasted" }],
  });

  expect(componentEmbedPayload()).toEqual({
    component: {
      type: 17,
      accent_color: 0xff0000,
      components: [{ type: 10, content: "Pasted" }],
    },
  });
});

test("anything but a container is refused", () => {
  expect(() => replaceComponentEmbed({ type: 10, content: "Hi" })).toThrow();
  expect(componentEmbedPayload()).toEqual({
    component: { type: 17, components: [] },
  });
});
