import clsx from "clsx";
import {
  type ActionRowNode,
  type NodeId,
  useChildIds,
  useNodeActions,
  slotLimit,
  useDocumentStoreApi,
  useDocument,
} from "../state/document";
import { ENTITY_SELECT_NAMES } from "../discord/entitySelect";
import { useEditorCapabilities } from "../state/editorCapabilities";
import { addOverflowMenu, useCanAddOverflowMenu } from "../state/overflowMenu";
import { nodeScope } from "../state/validationError";
import { AutoAnimate } from "../util/autoAnimate";
import EditorComponentCollapsable from "./EditorComponentCollapsable";
import EditorComponentEntry from "./EditorComponentEntry";
import EditorSlotButtons from "./EditorSlotButtons";

interface Props {
  id: NodeId;
  title?: string;
}

export default function EditorComponentActionRow({
  id,
  title = "Action Row",
}: Props) {
  const childIds = useChildIds(id, "components");
  const actions = useNodeActions(id);
  const store = useDocumentStoreApi();
  const { insert, removeChildren } = store.getState();
  const { interactive } = useEditorCapabilities();
  const canAddMenu = useCanAddOverflowMenu();
  const canAdd = childIds.length < slotLimit("actionRow", "components");
  // A row holds either buttons or a single select menu, never both.
  const subtitle = useDocument((state) => {
    const first = state.nodes[childIds[0]];
    if (first?.type === "selectMenu") return "Select Menu";
    if (first?.type === "entitySelect")
      return ENTITY_SELECT_NAMES[first.selectType];
    return "Buttons";
  });
  const isButtonRow = subtitle === "Buttons";

  return (
    <EditorComponentCollapsable
      id={id}
      validationPathPrefix={nodeScope<ActionRowNode>(id)}
      title={title}
      size="large"
      {...actions}
      subtitle={subtitle}
    >
      <AutoAnimate>
        {childIds.map((childId) => (
          <EditorComponentEntry key={childId} id={childId} />
        ))}
        {isButtonRow && (
          <EditorSlotButtons
            addLabel="Add Button"
            clearLabel="Clear Buttons"
            canAdd={canAdd}
            onAdd={() =>
              insert(id, "components", "end", {
                type: "button",
                style: interactive ? 2 : 5,
                label: "",
              })
            }
            onClear={() => removeChildren(id, "components")}
          >
            {canAddMenu && (
              <button
                type="button"
                disabled={!canAdd}
                className={clsx(
                  "px-3 py-2 rounded-lg transition-colors whitespace-nowrap",
                  canAdd
                    ? "bg-ink-500 hover:bg-ink-600 text-white"
                    : "bg-ink-900 cursor-not-allowed text-mist-300",
                )}
                onClick={() =>
                  addOverflowMenu(
                    store.getState(),
                    id,
                    "components",
                    interactive,
                  )
                }
              >
                Add Overflow Menu
              </button>
            )}
          </EditorSlotButtons>
        )}
      </AutoAnimate>
    </EditorComponentCollapsable>
  );
}
