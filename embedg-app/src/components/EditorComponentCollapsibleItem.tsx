import {
  type CollapsibleItemNode,
  type NodeId,
  useNode,
  useNodeActions,
  slotLimit,
  useDocumentStoreApi,
} from "../state/document";
import { nodeField, nodeScope } from "../state/validationError";
import CheckBox from "./CheckBox";
import EditorComponentCollapsable from "./EditorComponentCollapsable";
import EditorInput from "./EditorInput";
import EditorNestedComponents from "./EditorNestedComponents";

interface Props {
  id: NodeId;
  title?: string;
}

export default function EditorComponentCollapsibleItem({
  id,
  title = "Item",
}: Props) {
  const data = useNode<CollapsibleItemNode>(id);
  const actions = useNodeActions(id);
  const { update } = useDocumentStoreApi().getState();

  if (!data) return null;

  return (
    <EditorComponentCollapsable
      id={id}
      validationPathPrefix={nodeScope<CollapsibleItemNode>(id)}
      title={title}
      subtitle={data.label}
      size="medium"
      {...actions}
    >
      <div className="space-y-4 mb-4">
        <div className="flex space-x-3">
          <EditorInput
            label="Label"
            maxLength={100}
            value={data.label}
            onChange={(v) => update<CollapsibleItemNode>(id, { label: v })}
            className="flex-auto"
            validationPath={nodeField<CollapsibleItemNode>(id, "label")}
          />
          <div className="flex-none">
            <div className="uppercase text-mist-300 text-sm font-medium mb-1.5">
              Open by Default
            </div>
            <CheckBox
              label="Open by Default"
              checked={data.expanded ?? false}
              onChange={(v) =>
                update<CollapsibleItemNode>(id, { expanded: v || undefined })
              }
            />
          </div>
        </div>
        <EditorInput
          label="Description"
          maxLength={100}
          value={data.description ?? ""}
          onChange={(v) =>
            update<CollapsibleItemNode>(id, { description: v || undefined })
          }
          validationPath={nodeField<CollapsibleItemNode>(id, "description")}
        />
      </div>
      <EditorNestedComponents
        parentId={id}
        context="collapsibleItem"
        limit={slotLimit("collapsibleItem", "components")}
      />
    </EditorComponentCollapsable>
  );
}
