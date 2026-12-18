import {
  type MenuGroupNode,
  type NodeId,
  useChildIds,
  useNode,
  useNodeActions,
  useDocumentStoreApi,
  useDocument,
  menuItemCount,
} from "../state/document";
import { useEditorCapabilities } from "../state/editorCapabilities";
import { addMenuItem } from "../state/overflowMenu";
import { nodeField, nodeScope } from "../state/validationError";
import { AutoAnimate } from "../util/autoAnimate";
import { OVERFLOW_MENU_ITEMS_LIMIT } from "../discord/schema";
import EditorComponentCollapsable from "./EditorComponentCollapsable";
import EditorComponentMenuItem from "./EditorComponentMenuItem";
import EditorInput from "./EditorInput";
import EditorSlotButtons from "./EditorSlotButtons";

interface Props {
  id: NodeId;
  title?: string;
}

export default function EditorComponentMenuGroup({
  id,
  title = "Group",
}: Props) {
  const data = useNode<MenuGroupNode>(id);
  const childIds = useChildIds(id, "components");
  const actions = useNodeActions(id);
  const store = useDocumentStoreApi();
  const { interactive } = useEditorCapabilities();
  const items = useDocument((state) =>
    data?.parentId ? menuItemCount(state, data.parentId) : 0,
  );

  if (!data) return null;

  return (
    <EditorComponentCollapsable
      id={id}
      validationPathPrefix={nodeScope<MenuGroupNode>(id)}
      title={title}
      subtitle={data.label}
      size="medium"
      {...actions}
    >
      <div className="mb-4">
        <EditorInput
          label="Heading"
          maxLength={80}
          value={data.label ?? ""}
          onChange={(v) =>
            store
              .getState()
              .update<MenuGroupNode>(id, { label: v || undefined })
          }
          validationPath={nodeField<MenuGroupNode>(id, "label")}
        />
      </div>
      <AutoAnimate>
        {childIds.map((childId) => (
          <EditorComponentMenuItem key={childId} id={childId} />
        ))}
        <EditorSlotButtons
          addLabel="Add Item"
          clearLabel="Clear Items"
          canAdd={items < OVERFLOW_MENU_ITEMS_LIMIT}
          onAdd={() => addMenuItem(store.getState(), id, interactive)}
          onClear={() => store.getState().removeChildren(id, "components")}
        />
      </AutoAnimate>
    </EditorComponentCollapsable>
  );
}
