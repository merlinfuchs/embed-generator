import {
  type NodeId,
  type SelectMenuNode,
  useChildIds,
  useNode,
  slotLimit,
  useDocumentStoreApi,
} from "../state/document";
import { isMultiSelect } from "../state/documentConvert";
import { slotScope } from "../state/validationError";
import { AutoAnimate } from "../util/autoAnimate";
import Collapsable from "./Collapsable";
import EditorActionSet from "./EditorActionSet";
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

  const multi = isMultiSelect(data);

  return (
    <div className="space-y-4">
      <EditorSelectMenuSettings id={id} />
      {multi && (
        <div className="text-sm text-mist-300">
          Members can pick more than one option, so the actions below run once
          for all of their picks instead of each option's own actions. Use{" "}
          <code>{"{{.Selected}}"}</code> in an action for the labels of what
          they picked.
        </div>
      )}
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
                showActions={!multi}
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
      {multi && data.action_set_id && (
        <EditorActionSet setId={data.action_set_id} />
      )}
    </div>
  );
}
