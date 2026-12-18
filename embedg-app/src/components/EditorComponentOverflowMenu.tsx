import { CARD, NESTED_CARD } from "./editorCard";
import clsx from "clsx";
import {
  type NodeId,
  type OverflowMenuNode,
  useChildIds,
  useNodeActions,
  slotLimit,
  useDocumentStoreApi,
  useDocument,
  menuItemCount,
} from "../state/document";
import { useEditorCapabilities } from "../state/editorCapabilities";
import { addMenuGroup } from "../state/overflowMenu";
import { nodeScope } from "../state/validationError";
import { AutoAnimate } from "../util/autoAnimate";
import { OVERFLOW_MENU_ITEMS_LIMIT } from "../discord/schema";
import EditorComponentCollapsable from "./EditorComponentCollapsable";
import EditorComponentMenuGroup from "./EditorComponentMenuGroup";
import EditorSlotButtons from "./EditorSlotButtons";

interface Props {
  id: NodeId;
  title?: string;
  size?: "medium" | "large";
}

export default function EditorComponentOverflowMenu({
  id,
  title = "Overflow Menu",
  size = "medium",
}: Props) {
  const groupIds = useChildIds(id, "groups");
  const items = useDocument((state) => menuItemCount(state, id));
  const actions = useNodeActions(id);
  const store = useDocumentStoreApi();
  const { interactive } = useEditorCapabilities();
  const canAdd =
    groupIds.length < slotLimit("overflowMenu", "groups") &&
    items < OVERFLOW_MENU_ITEMS_LIMIT;

  return (
    <div className={clsx(CARD, "border-2 border-ink-500")}>
      <EditorComponentCollapsable
        id={id}
        validationPathPrefix={nodeScope<OverflowMenuNode>(id)}
        title={title}
        subtitle={`${items} / ${OVERFLOW_MENU_ITEMS_LIMIT} items`}
        size={size}
        {...actions}
      >
        <AutoAnimate>
          {groupIds.map((groupId) => (
            <div className={NESTED_CARD} key={groupId}>
              <EditorComponentMenuGroup id={groupId} />
            </div>
          ))}
          <EditorSlotButtons
            addLabel="Add Group"
            clearLabel="Clear Groups"
            canAdd={canAdd}
            onAdd={() => addMenuGroup(store.getState(), id, interactive)}
            onClear={() => store.getState().removeChildren(id, "groups")}
          />
        </AutoAnimate>
      </EditorComponentCollapsable>
    </div>
  );
}
