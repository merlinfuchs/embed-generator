import {
  type EntitySelectNode,
  type NodeId,
  type SelectMenuNode,
  useDocumentStoreApi,
  useNode,
} from "../state/document";
import { isMultiSelect } from "../state/documentConvert";
import { nodeField } from "../state/validationError";
import { getUniqueId } from "../util";
import CheckBox from "./CheckBox";
import EditorInput from "./EditorInput";

type SelectNode = SelectMenuNode | EntitySelectNode;

interface Props {
  id: NodeId;
}

/** An empty or unusable number input leaves the value to Discord's default. */
function toCount(value: string): number | undefined {
  const count = parseInt(value, 10);
  return Number.isNaN(count) ? undefined : count;
}

/**
 * The placeholder, disabled, clear after use and choice count settings every
 * select menu has.
 */
export default function EditorSelectMenuSettings({ id }: Props) {
  const data = useNode<SelectNode>(id);
  const store = useDocumentStoreApi();
  const { update, setActionSet } = store.getState();

  if (!data) return null;

  function setMaxValues(max: number | undefined) {
    update<SelectNode>(id, { max_values: max });
    // Menus from before they had actions of their own get them once they need
    // them. Some only have the ID, without a set behind it.
    if (
      data?.type === "selectMenu" &&
      isMultiSelect({ max_values: max }) &&
      !(data.action_set_id && store.getState().actions[data.action_set_id])
    ) {
      const actionSetId = data.action_set_id || getUniqueId().toString();
      setActionSet(actionSetId, { actions: [] });
      update<SelectMenuNode>(id, { action_set_id: actionSetId });
    }
  }

  return (
    <div className="space-y-4">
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
      <div className="flex gap-3">
        <EditorInput
          label="Min Choices"
          type="text"
          props={{ inputMode: "numeric", placeholder: "1" }}
          value={data.min_values?.toString() ?? ""}
          onChange={(v) => update<SelectNode>(id, { min_values: toCount(v) })}
          className="flex-1"
          validationPath={nodeField<SelectNode>(id, "min_values")}
        />
        <EditorInput
          label="Max Choices"
          type="text"
          props={{ inputMode: "numeric", placeholder: "1" }}
          value={data.max_values?.toString() ?? ""}
          onChange={(v) => setMaxValues(toCount(v))}
          className="flex-1"
          validationPath={nodeField<SelectNode>(id, "max_values")}
        />
      </div>
    </div>
  );
}
