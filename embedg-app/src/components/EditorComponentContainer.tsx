import { ACCENT_CARD } from "./editorCard";
import { useMemo } from "react";
import {
  type ContainerNode,
  type NodeId,
  useNode,
  useNodeActions,
  slotLimit,
  useDocumentStoreApi,
} from "../state/document";
import { nodeField, nodeScope } from "../state/validationError";
import { colorIntToHex } from "../util/discord";
import CheckBox from "./CheckBox";
import ColorPicker from "./ColorPicker";
import EditorComponentCollapsable from "./EditorComponentCollapsable";
import ValidationError from "./ValidationError";
import EditorNestedComponents from "./EditorNestedComponents";

interface Props {
  id: NodeId;
  title?: string;
  /** The container is the whole document, so it can't be moved or removed. */
  fixed?: boolean;
}

export default function EditorComponentContainer({
  id,
  title = "Container",
  fixed,
}: Props) {
  const data = useNode<ContainerNode>(id);
  const nodeActions = useNodeActions(id);
  const actions = fixed ? {} : nodeActions;
  const { update } = useDocumentStoreApi().getState();

  const hexColor = useMemo(
    () =>
      data?.accent_color !== undefined
        ? colorIntToHex(data.accent_color)
        : "#1f2225",
    [data?.accent_color],
  );

  if (!data) return null;

  return (
    <div className={ACCENT_CARD} style={{ borderColor: hexColor }}>
      <EditorComponentCollapsable
        id={id}
        validationPathPrefix={nodeScope<ContainerNode>(id)}
        title={title}
        size="large"
        {...actions}
        subtitle="Text"
      >
        <div className="space-y-4 mb-4">
          <div className="flex space-x-3">
            <div className="flex-auto">
              <div className="uppercase text-mist-300 text-sm font-medium mb-1.5">
                Color
              </div>
              <ColorPicker
                value={data.accent_color}
                onChange={(v) => update<ContainerNode>(id, { accent_color: v })}
              />
              <ValidationError
                target={nodeField<ContainerNode>(id, "accent_color")}
              />
            </div>
            <div className="flex-none">
              <div className="uppercase text-mist-300 text-sm font-medium mb-1.5">
                Spoiler
              </div>
              <CheckBox
                label="Spoiler"
                checked={data.spoiler ?? false}
                onChange={(v) => update<ContainerNode>(id, { spoiler: v })}
              />
            </div>
          </div>
        </div>

        <EditorNestedComponents
          parentId={id}
          context="container"
          limit={slotLimit("container", "components")}
        />
      </EditorComponentCollapsable>
    </div>
  );
}
