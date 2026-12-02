import {
  type EntitySelectNode,
  type NodeId,
  type SelectMenuNode,
  useDocumentStoreApi,
  useNode,
} from "../state/document";
import { nodeField } from "../state/validationError";
import CheckBox from "./CheckBox";
import EditorInput from "./EditorInput";

type SelectNode = SelectMenuNode | EntitySelectNode;

interface Props {
  id: NodeId;
}

/** The placeholder, disabled and clear after use settings every select menu has. */
export default function EditorSelectMenuSettings({ id }: Props) {
  const data = useNode<SelectNode>(id);
  const { update } = useDocumentStoreApi().getState();

  if (!data) return null;

  return (
    <div className="flex flex-wrap gap-3">
      <EditorInput
        label="Placeholder"
        maxLength={150}
        value={data.placeholder || ""}
        onChange={(v) =>
          update<SelectNode>(id, { placeholder: v || undefined })
        }
        className="flex-auto basis-56"
        validationPath={nodeField<SelectNode>(id, "placeholder")}
      />
      <div className="flex-none">
        <div className="uppercase text-mist-300 text-sm font-medium mb-1.5">
          Disabled
        </div>
        <CheckBox
          label="Disabled"
          checked={data.disabled ?? false}
          onChange={(v) => update<SelectNode>(id, { disabled: v })}
        />
      </div>
      <div className="flex-none">
        <div className="uppercase text-mist-300 text-sm font-medium mb-1.5 whitespace-nowrap">
          Clear after use
        </div>
        <CheckBox
          label="Show the placeholder again after each pick"
          checked={data.reset_selection ?? false}
          onChange={(v) =>
            update<SelectNode>(id, { reset_selection: v || undefined })
          }
        />
      </div>
    </div>
  );
}
