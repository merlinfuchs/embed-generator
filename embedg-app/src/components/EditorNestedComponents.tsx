import { NESTED_CARD } from "./editorCard";
import {
  type NodeId,
  useChildIds,
  useDocumentStoreApi,
} from "../state/document";
import { slotScope } from "../state/validationError";
import { AutoAnimate } from "../util/autoAnimate";
import Collapsable from "./Collapsable";
import EditorComponentAddDropdown from "./EditorComponentAddDropdown";
import EditorComponentEntry from "./EditorComponentEntry";

interface Props {
  parentId: NodeId;
  context: "container" | "collapsibleItem";
  limit: number;
}

/** The components of a container or collapsible item, with buttons to add and clear them. */
export default function EditorNestedComponents({
  parentId,
  context,
  limit,
}: Props) {
  const childIds = useChildIds(parentId, "components");
  const { removeChildren } = useDocumentStoreApi().getState();

  return (
    <Collapsable
      id={`${parentId}.components`}
      validationPathPrefix={slotScope(parentId, "components")}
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
            context={context}
            parentId={parentId}
            disabled={childIds.length >= limit}
          />
          <button
            type="button"
            className="px-3 py-2 rounded-lg border-2 border-red/70 hover:bg-red hover:border-red transition-colors text-white whitespace-nowrap"
            onClick={() => removeChildren(parentId, "components")}
          >
            Clear Components
          </button>
        </div>
      </AutoAnimate>
    </Collapsable>
  );
}
