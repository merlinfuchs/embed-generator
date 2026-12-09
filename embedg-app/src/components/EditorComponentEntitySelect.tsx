import {
  type EntitySelectNode,
  type NodeId,
  useNode,
  useDocumentStoreApi,
} from "../state/document";
import { nodeField } from "../state/validationError";
import { useVariablesSettings } from "../state/variables";
import type { ActionUserSource } from "./Action";
import EditorActionSet from "./EditorActionSet";
import EditorInput from "./EditorInput";
import EditorSelectMenuSettings from "./EditorSelectMenuSettings";

interface Props {
  id: NodeId;
}

/** User and mentionable selects can give roles to the members picked in them. */
const pickedMemberSources: ActionUserSource[] = [
  { ref: { source: "selected" }, label: "Who was picked" },
];

/** An empty or unusable number input leaves the value to Discord's default. */
function toCount(value: string): number | undefined {
  const count = parseInt(value, 10);
  return Number.isNaN(count) ? undefined : count;
}

export default function EditorComponentEntitySelect({ id }: Props) {
  const data = useNode<EntitySelectNode>(id);
  const { update } = useDocumentStoreApi().getState();
  const selected = useVariablesSettings()?.enabled
    ? "{selected}"
    : "{{.Selected}}";

  if (!data) return null;

  return (
    <div className="space-y-4">
      <div className="text-sm text-mist-300">
        Members pick from your server, so there are no options to set up. Use{" "}
        <code>{selected}</code> in an action to mention what they picked.
      </div>
      <EditorSelectMenuSettings id={id} />
      <div className="flex gap-3">
        <EditorInput
          label="Min Choices"
          type="text"
          props={{ inputMode: "numeric", placeholder: "1" }}
          value={data.min_values?.toString() ?? ""}
          onChange={(v) =>
            update<EntitySelectNode>(id, { min_values: toCount(v) })
          }
          className="flex-1"
          variables={false}
          validationPath={nodeField<EntitySelectNode>(id, "min_values")}
        />
        <EditorInput
          label="Max Choices"
          type="text"
          props={{ inputMode: "numeric", placeholder: "1" }}
          value={data.max_values?.toString() ?? ""}
          onChange={(v) =>
            update<EntitySelectNode>(id, { max_values: toCount(v) })
          }
          className="flex-1"
          variables={false}
          validationPath={nodeField<EntitySelectNode>(id, "max_values")}
        />
      </div>
      <EditorActionSet
        setId={data.action_set_id}
        userSources={
          data.selectType === 5 || data.selectType === 7
            ? pickedMemberSources
            : undefined
        }
      />
    </div>
  );
}
