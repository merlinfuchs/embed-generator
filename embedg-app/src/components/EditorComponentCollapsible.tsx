import { NESTED_CARD } from "./editorCard";
import {
  type NodeId,
  useChildIds,
  useNodeActions,
  slotLimit,
  useDocumentStoreApi,
} from "../state/document";
import { slotScope } from "../state/validationError";
import { AutoAnimate } from "../util/autoAnimate";
import EditorComponentCollapsable from "./EditorComponentCollapsable";
import { addCollapsibleItem } from "../state/collapsible";
import EditorComponentCollapsibleItem from "./EditorComponentCollapsibleItem";
import EditorSlotButtons from "./EditorSlotButtons";

interface Props {
  id: NodeId;
  title?: string;
}

export default function EditorComponentCollapsible({
  id,
  title = "Collapsible",
}: Props) {
  const itemIds = useChildIds(id, "items");
  const actions = useNodeActions(id);
  const store = useDocumentStoreApi();

  return (
    <EditorComponentCollapsable
      id={id}
      validationPathPrefix={slotScope(id, "items")}
      title={title}
      size="large"
      {...actions}
    >
      <AutoAnimate>
        {itemIds.map((itemId) => (
          <div className={NESTED_CARD} key={itemId}>
            <EditorComponentCollapsibleItem id={itemId} />
          </div>
        ))}
        <EditorSlotButtons
          addLabel="Add Item"
          clearLabel="Clear Items"
          canAdd={itemIds.length < slotLimit("collapsible", "items")}
          onAdd={() => addCollapsibleItem(store.getState(), id)}
          onClear={() => store.getState().removeChildren(id, "items")}
        />
      </AutoAnimate>
    </EditorComponentCollapsable>
  );
}
