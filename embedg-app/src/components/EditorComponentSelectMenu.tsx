import {
  type NodeId,
  type SelectMenuNode,
  useChildIds,
  useNode,
  slotLimit,
  useDocumentStoreApi,
} from "../state/document";
import { slotScope } from "../state/validationError";
import { AutoAnimate } from "../util/autoAnimate";
import Collapsable from "./Collapsable";
import EditorSlotButtons from "./EditorSlotButtons";
import EditorComponentSelectMenuOption from "./EditorComponentSelectMenuOption";
import EditorSelectMenuSettings from "./EditorSelectMenuSettings";

interface Props {
  id: NodeId;
}

export default function EditorComponentSelectMenu({ id }: Props) {
  const data = useNode<SelectMenuNode>(id);
  const optionIds = useChildIds(id, "options");
  const { insert, removeChildren } = useDocumentStoreApi().getState();

  if (!data) return null;

  return (
    <div className="space-y-4">
      <EditorSelectMenuSettings id={id} />
      <Collapsable
        id={`${id}.options`}
        validationPathPrefix={slotScope(id, "options")}
        title="Options"
      >
        <AutoAnimate className="space-y-2">
          {optionIds.map((optionId, i) => (
            <div key={optionId}>
              <EditorComponentSelectMenuOption
                id={optionId}
                title={`Option ${i + 1}`}
              />
            </div>
          ))}
        </AutoAnimate>
        <EditorSlotButtons
          addLabel="Add Option"
          clearLabel="Clear Options"
          canAdd={optionIds.length < slotLimit("selectMenu", "options")}
          onAdd={() =>
            insert(id, "options", "end", { type: "selectOption", label: "" })
          }
          onClear={() => removeChildren(id, "options")}
        />
      </Collapsable>
    </div>
  );
}
