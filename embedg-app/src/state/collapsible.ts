import type { DocumentStore, NodeId } from "./document";

/** Adds an item with a text display in it, as an item can't be empty. */
export function addCollapsibleItem(
  { insert }: Pick<DocumentStore, "insert">,
  collapsibleId: NodeId,
) {
  const itemId = insert(collapsibleId, "items", "end", {
    type: "collapsibleItem",
    label: "",
  });
  insert(itemId, "components", "end", { type: "textDisplay", content: "" });
  return itemId;
}
