import { CARD } from "./editorCard";
import clsx from "clsx";
import type { MenuItemStyle } from "../discord/schema";
import {
  type MenuItemNode,
  type NodeId,
  useNode,
  useNodeActions,
  useDocumentStoreApi,
} from "../state/document";
import { useEditorCapabilities } from "../state/editorCapabilities";
import { nodeField, nodeScope } from "../state/validationError";
import CheckBox from "./CheckBox";
import EditorActionSet from "./EditorActionSet";
import EditorComponentCollapsable from "./EditorComponentCollapsable";
import EditorComponentEmojiSelect from "./EditorComponentEmojiSelect";
import EditorInput from "./EditorInput";

interface Props {
  id: NodeId;
  title?: string;
}

const itemBorderColors = {
  1: "border-ink-500",
  2: "border-red",
  3: "border-ink-500",
};

export default function EditorComponentMenuItem({ id, title = "Item" }: Props) {
  const data = useNode<MenuItemNode>(id);
  const actions = useNodeActions(id);
  const { update } = useDocumentStoreApi().getState();
  const { linkButtonsOnly } = useEditorCapabilities();

  if (!data) return null;

  return (
    <div className={clsx(CARD, "border-2", itemBorderColors[data.style])}>
      <EditorComponentCollapsable
        id={id}
        validationPathPrefix={nodeScope<MenuItemNode>(id)}
        title={title}
        subtitle={data.label}
        size="medium"
        {...actions}
      >
        <div className="space-y-4">
          <div className="flex space-x-3">
            <div className={clsx("flex-auto", linkButtonsOnly && "hidden")}>
              <div className="mb-1.5 flex">
                <div className="uppercase text-mist-300 text-sm font-medium">
                  Style
                </div>
              </div>
              <select
                aria-label="Style"
                className="bg-ink-900 rounded-lg p-2 w-full font-light cursor-pointer text-white"
                value={data.style.toString()}
                onChange={(v) =>
                  update<MenuItemNode>(id, {
                    style: parseInt(v.target.value, 10) as MenuItemStyle,
                  })
                }
              >
                <option value="1">Default</option>
                <option value="2">Red</option>
                <option value="3">Direct Link</option>
              </select>
            </div>
            <div className="flex-none">
              <div className="uppercase text-mist-300 text-sm font-medium mb-1.5">
                Disabled
              </div>
              <CheckBox
                label="Disabled"
                checked={data.disabled ?? false}
                onChange={(v) =>
                  update<MenuItemNode>(id, { disabled: v || undefined })
                }
              />
            </div>
          </div>
          <div className="flex space-x-3">
            <EditorComponentEmojiSelect
              emoji={data.emoji ?? undefined}
              onChange={(v) => update<MenuItemNode>(id, { emoji: v })}
            />
            <EditorInput
              label="Label"
              maxLength={80}
              value={data.label}
              onChange={(v) => update<MenuItemNode>(id, { label: v })}
              className="flex-auto"
              validationPath={nodeField<MenuItemNode>(id, "label")}
            />
          </div>
          <EditorInput
            label="Description"
            maxLength={100}
            value={data.description ?? ""}
            onChange={(v) =>
              update<MenuItemNode>(id, { description: v || undefined })
            }
            validationPath={nodeField<MenuItemNode>(id, "description")}
          />
          {linkButtonsOnly || data.style === 3 ? (
            <EditorInput
              label="URL"
              type="url"
              value={data.url ?? ""}
              onChange={(v) => update<MenuItemNode>(id, { url: v })}
              validationPath={nodeField<MenuItemNode>(id, "url")}
            />
          ) : (
            <EditorActionSet setId={data.action_set_id} />
          )}
        </div>
      </EditorComponentCollapsable>
    </div>
  );
}
