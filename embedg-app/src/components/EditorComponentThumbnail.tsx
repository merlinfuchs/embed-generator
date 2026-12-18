import {
  type ThumbnailNode,
  type NodeId,
  useNode,
  useNodeActions,
  useDocumentStoreApi,
} from "../state/document";
import type { ThumbnailSize } from "../discord/schema";
import { nodeField, nodeScope } from "../state/validationError";
import CheckBox from "./CheckBox";
import EditorComponentCollapsable from "./EditorComponentCollapsable";
import EditorInput from "./EditorInput";

interface Props {
  id: NodeId;
  title?: string;
  size?: "medium" | "large";
}

export default function EditorComponentThumbnail({
  id,
  title = "Thumbnail",
  size = "medium",
}: Props) {
  const data = useNode<ThumbnailNode>(id);
  const actions = useNodeActions(id);
  const { update } = useDocumentStoreApi().getState();

  if (!data) return null;

  return (
    <EditorComponentCollapsable
      id={id}
      validationPathPrefix={nodeScope<ThumbnailNode>(id)}
      title={title}
      size={size}
      {...actions}
      subtitle={data.description}
    >
      <div className="space-y-4">
        <div className="flex space-x-3">
          <EditorInput
            label="File URL"
            value={data.media.url}
            onChange={(v) =>
              update<ThumbnailNode>(id, {
                media: {
                  url: v,
                },
              })
            }
            className="flex-auto"
            imageUpload={true}
            validationPath={nodeField<ThumbnailNode>(id, "media.url")}
          />
          <div className="flex-none">
            <div className="uppercase text-mist-300 text-sm font-medium mb-1.5">
              Spoiler
            </div>
            <CheckBox
              label="Spoiler"
              checked={data.spoiler ?? false}
              onChange={(v) =>
                update<ThumbnailNode>(id, {
                  spoiler: v,
                })
              }
            />
          </div>
        </div>
        <EditorInput
          label="Description"
          maxLength={80}
          value={data.description ?? ""}
          onChange={(v) =>
            update<ThumbnailNode>(id, {
              description: v,
            })
          }
          className="flex-auto"
          validationPath={nodeField<ThumbnailNode>(id, "description")}
        />
        <div>
          <div className="uppercase text-mist-300 text-sm font-medium mb-1.5">
            Size
          </div>
          <select
            aria-label="Size"
            className="bg-ink-900 rounded-lg p-2 w-full font-light cursor-pointer text-white"
            value={(data.size ?? 0).toString()}
            onChange={(v) =>
              update<ThumbnailNode>(id, {
                size: parseInt(v.target.value, 10) as ThumbnailSize,
              })
            }
          >
            <option value="0">Large, smaller on narrow screens</option>
            <option value="1">Large</option>
            <option value="2">Medium, smaller on narrow screens</option>
            <option value="3">Medium</option>
            <option value="4">Small</option>
          </select>
        </div>
      </div>
    </EditorComponentCollapsable>
  );
}
