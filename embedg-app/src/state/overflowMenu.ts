import type { ChildSlot } from "./documentConvert";
import type { DocumentStore, NodeId } from "./document";
import { useComponentsV2Enabled } from "./document";
import { useEditorCapabilities } from "./editorCapabilities";

type Store = Pick<DocumentStore, "insert">;

/** Adds an item that runs actions, or one that opens a link where actions can't run. */
export function addMenuItem(
  { insert }: Store,
  groupId: NodeId,
  interactive: boolean,
) {
  return insert(groupId, "components", "end", {
    type: "menuItem",
    style: interactive ? 1 : 3,
    label: "",
  });
}

/** Adds a group with an item in it, as a group can't be empty. */
export function addMenuGroup(
  store: Store,
  menuId: NodeId,
  interactive: boolean,
) {
  const groupId = store.insert(menuId, "groups", "end", { type: "menuGroup" });
  addMenuItem(store, groupId, interactive);
  return groupId;
}

/** Adds an overflow menu with one group and one item, the least Discord accepts. */
export function addOverflowMenu(
  store: Store,
  parentId: NodeId,
  slot: ChildSlot,
  interactive: boolean,
) {
  const menuId = store.insert(parentId, slot, "end", { type: "overflowMenu" });
  addMenuGroup(store, menuId, interactive);
  return menuId;
}

/**
 * Whether overflow menus can be added here. They're only offered in Components V2 messages, the
 * only kind Discord documents them for.
 */
export function useCanAddOverflowMenu() {
  const componentsV2 = useComponentsV2Enabled();
  const { componentTypes } = useEditorCapabilities();
  return componentsV2 && (!componentTypes || componentTypes.includes(25));
}
