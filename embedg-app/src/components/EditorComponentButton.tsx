import { CARD } from "./editorCard";
import clsx from "clsx";
import {
  type ButtonNode,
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

type ButtonLikeNode = ButtonNode | MenuItemNode;
type ButtonLikeStyle = ButtonLikeNode["style"];

interface ButtonStyleOption {
  label: string;
  border: string;
}

/** The styles to pick from, by style number, and the one that makes it a link. */
interface ButtonKind {
  styles: Partial<Record<ButtonLikeStyle, ButtonStyleOption>>;
  linkStyle: ButtonLikeStyle;
}

export const BUTTON_KIND: ButtonKind = {
  styles: {
    1: { label: "Blurple", border: "border-azure-500" },
    2: { label: "Grey", border: "border-ink-500" },
    3: { label: "Green", border: "border-green" },
    4: { label: "Red", border: "border-red" },
    5: { label: "Direct Link", border: "border-ink-500" },
  },
  linkStyle: 5,
};

export const MENU_ITEM_KIND: ButtonKind = {
  styles: {
    1: { label: "Default", border: "border-ink-500" },
    2: { label: "Red", border: "border-red" },
    3: { label: "Direct Link", border: "border-ink-500" },
  },
  linkStyle: 3,
};

interface Props {
  id: NodeId;
  title?: string;
  size?: "medium" | "large";
  kind?: ButtonKind;
}

/** The editor of a button, or of an overflow menu item, which has the same fields. */
export default function EditorComponentButton({
  id,
  title = "Button",
  size = "medium",
  kind = BUTTON_KIND,
}: Props) {
  const data = useNode<ButtonLikeNode>(id);
  const actions = useNodeActions(id);
  const { update } = useDocumentStoreApi().getState();
  const { linkButtonsOnly } = useEditorCapabilities();

  if (!data) return null;

  return (
    <div className={clsx(CARD, "border-2", kind.styles[data.style]?.border)}>
      <EditorComponentCollapsable
        id={id}
        validationPathPrefix={nodeScope<ButtonLikeNode>(id)}
        title={title}
        subtitle={data.label}
        size={size}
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
                  update<ButtonLikeNode>(id, {
                    style: parseInt(v.target.value, 10) as ButtonLikeStyle,
                  })
                }
              >
                {Object.entries(kind.styles).map(([value, style]) => (
                  <option key={value} value={value}>
                    {style.label}
                  </option>
                ))}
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
                  update<ButtonLikeNode>(id, {
                    disabled: v,
                  })
                }
              />
            </div>
          </div>
          <div className="flex space-x-3">
            <EditorComponentEmojiSelect
              emoji={data.emoji ?? undefined}
              onChange={(v) =>
                update<ButtonLikeNode>(id, {
                  emoji: v,
                })
              }
            />
            <EditorInput
              label="Label"
              maxLength={80}
              value={data.label}
              onChange={(v) =>
                update<ButtonLikeNode>(id, {
                  label: v,
                })
              }
              className="flex-auto"
              validationPath={nodeField<ButtonLikeNode>(id, "label")}
            />
          </div>
          {data.type === "menuItem" && (
            <EditorInput
              label="Description"
              maxLength={100}
              value={data.description ?? ""}
              onChange={(v) =>
                update<MenuItemNode>(id, { description: v || undefined })
              }
              validationPath={nodeField<MenuItemNode>(id, "description")}
            />
          )}
          {linkButtonsOnly || data.style === kind.linkStyle ? (
            <EditorInput
              label="URL"
              type="url"
              value={data.url ?? ""}
              onChange={(v) =>
                update<ButtonLikeNode>(id, {
                  url: v,
                })
              }
              validationPath={nodeField<ButtonLikeNode>(id, "url")}
            />
          ) : (
            <EditorActionSet setId={data.action_set_id} />
          )}
        </div>
      </EditorComponentCollapsable>
    </div>
  );
}
