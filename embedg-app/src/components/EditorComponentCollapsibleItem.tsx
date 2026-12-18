import { NESTED_CARD } from "./editorCard";
import {
  type CollapsibleItemNode,
  type NodeId,
  useChildIds,
  useNode,
  useNodeActions,
  slotLimit,
  useDocumentStoreApi,
} from "../state/document";
import { nodeField, nodeScope, slotScope } from "../state/validationError";
import { AutoAnimate } from "../util/autoAnimate";
import CheckBox from "./CheckBox";
import Collapsable from "./Collapsable";
import EditorComponentAddDropdown from "./EditorComponentAddDropdown";
import EditorComponentCollapsable from "./EditorComponentCollapsable";
import EditorComponentEntry from "./EditorComponentEntry";
import EditorInput from "./EditorInput";

interface Props {
  id: NodeId;
  title?: string;
}

export default function EditorComponentCollapsibleItem({
  id,
  title = "Item",
}: Props) {
  const data = useNode<CollapsibleItemNode>(id);
  const childIds = useChildIds(id, "components");
  const actions = useNodeActions(id);
  const { update, removeChildren } = useDocumentStoreApi().getState();
  const limit = slotLimit("collapsibleItem", "components");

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
      <Collapsable
        id={`${id}.components`}
        validationPathPrefix={slotScope(id, "components")}
        title="Components"
        extra={
          <div className="text-sm italic font-light text-mist-400">
            {childIds.length} / {limit}
          </div>
        }
      >
        <AutoAnimate>
          {childIds.map((childId) => (
            <div className={NESTED_CARD} key={childId}>
              <EditorComponentEntry id={childId} />
            </div>
          ))}
          <div className="flex flex-wrap gap-3 mt-3 items-center">
            <EditorComponentAddDropdown
              context="collapsibleItem"
              parentId={id}
              disabled={childIds.length >= limit}
            />
            <button
              type="button"
              className="px-3 py-2 rounded-lg border-2 border-red/70 hover:bg-red hover:border-red transition-colors text-white whitespace-nowrap"
              onClick={() => removeChildren(id, "components")}
            >
              Clear Components
            </button>
          </div>
        </AutoAnimate>
      </Collapsable>
    </EditorComponentCollapsable>
  );
}
