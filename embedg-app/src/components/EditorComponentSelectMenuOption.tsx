import {
  type SelectOptionNode,
  type NodeId,
  useNode,
  useNodeActions,
  useDocumentStoreApi,
} from "../state/document";
import { nodeField, nodeScope } from "../state/validationError";
import EditorComponentCollapsable from "./EditorComponentCollapsable";
import EditorInput from "./EditorInput";
import EditorActionSet from "./EditorActionSet";
import EditorComponentEmojiSelect from "./EditorComponentEmojiSelect";

interface Props {
  id: NodeId;
  title?: string;
  /** Off in a menu that picks more than one, which runs its own actions instead. */
  showActions?: boolean;
}

export default function EditorComponentSelectMenuOption({
  id,
  title = "Option",
  showActions = true,
}: Props) {
  const data = useNode<SelectOptionNode>(id);
  const actions = useNodeActions(id);
  const { update } = useDocumentStoreApi().getState();

  if (!data) return null;

  return (
    <EditorComponentCollapsable
      id={id}
      className="p-3 border-2 border-white/10 rounded-xl"
      validationPathPrefix={nodeScope<SelectOptionNode>(id)}
      title={title}
      subtitle={data.label}
      {...actions}
    >
      <div className="space-y-4">
        <div className="flex space-x-3">
          <EditorComponentEmojiSelect
            emoji={data.emoji ?? undefined}
            onChange={(v) => update<SelectOptionNode>(id, { emoji: v })}
          />
          <EditorInput
            label="Label"
            maxLength={80}
            value={data.label}
            onChange={(v) => update<SelectOptionNode>(id, { label: v })}
            className="flex-auto"
            validationPath={nodeField<SelectOptionNode>(id, "label")}
          />
        </div>
        <EditorInput
          label="Description"
          maxLength={100}
          value={data.description || ""}
          onChange={(v) =>
            update<SelectOptionNode>(id, { description: v || undefined })
          }
          className="flex-auto"
          validationPath={nodeField<SelectOptionNode>(id, "description")}
        />
        {showActions && <EditorActionSet setId={data.action_set_id} />}
      </div>
    </EditorComponentCollapsable>
  );
}
