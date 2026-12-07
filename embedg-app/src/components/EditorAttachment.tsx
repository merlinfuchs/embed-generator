import { useShallow } from "zustand/react/shallow";
import clsx from "clsx";
import {
  attachmentNames,
  isInlineImage,
  isSpoilerName,
  useCurrentAttachmentsStore,
} from "../state/attachments";
import { type DocumentData, useDocument } from "../state/document";
import { TrashIcon } from "@heroicons/react/20/solid";
import { DocumentIcon, EyeSlashIcon } from "@heroicons/react/24/outline";

/** Whether an attachment:// URL anywhere in the message points to the file. */
export function isAttachmentUsed(nodes: DocumentData["nodes"], name: string) {
  const visit = (value: unknown): boolean => {
    if (typeof value === "string") {
      return !!attachmentNames(value)?.includes(name);
    }
    if (value && typeof value === "object") {
      return Object.values(value).some(visit);
    }
    return false;
  };
  return visit(nodes);
}

interface Props {
  index: number;
  id: number;
  /** Whether files can be marked as spoilers, which a Components V2 message does per component. */
  spoilerToggle?: boolean;
}

export default function EditorAttachment({ index, spoilerToggle }: Props) {
  const [name, dataUrl] = useCurrentAttachmentsStore(
    useShallow((state) => [
      state.attachments[index].name,
      state.attachments[index].data_url,
    ]),
  );

  const [removeAttachment, setAttachmentSpoiler] = useCurrentAttachmentsStore(
    useShallow((state) => [state.removeAttachment, state.setAttachmentSpoiler]),
  );

  const isImage = isInlineImage(dataUrl);
  const spoiler = isSpoilerName(name);

  // Discord only hides a file that shows below the message, and marking one renames it. A file the
  // message uses, like an embed's image, is shown there either way and would lose its link.
  const used = useDocument((state) => isAttachmentUsed(state.nodes, name));

  return (
    <div className="bg-ink-700 w-56 mr-3 mb-3 rounded-lg space-y-2 p-2 overflow-none">
      <div className="flex items-center space-x-2">
        <input
          type="text"
          value={name}
          readOnly
          className="bg-ink-900 w-full rounded-lg py-1 px-2 flex-auto text-white focus:outline-none"
        />
        {spoilerToggle && isImage && (
          <button
            type="button"
            aria-pressed={spoiler}
            aria-label={spoiler ? "Unmark as spoiler" : "Mark as spoiler"}
            title={
              used
                ? "The message uses this file, and renaming it would break that"
                : spoiler
                  ? "Unmark as spoiler"
                  : "Mark as spoiler"
            }
            disabled={used}
            onClick={() => setAttachmentSpoiler(index, !spoiler)}
            className={clsx(
              "flex-none rounded p-0.5",
              spoiler ? "bg-azure-500 text-white" : "text-mist-300",
              used ? "opacity-40 cursor-not-allowed" : "hover:text-white",
            )}
          >
            <EyeSlashIcon className="w-5 h-5" />
          </button>
        )}
        <TrashIcon
          className="w-5 h-5 flex-none cursor-pointer text-mist-300"
          onClick={() => removeAttachment(index)}
        />
      </div>
      <div className="flex justify-center">
        {isImage ? (
          <div className="relative w-full">
            <img
              src={dataUrl}
              className={clsx(
                "rounded-lg h-full w-full max-h-56",
                spoiler && "blur-sm",
              )}
              alt=""
            />
            {spoiler && (
              <span className="absolute top-2 left-2 rounded-full bg-black/60 px-2 py-0.5 text-xs font-semibold uppercase text-white">
                Spoiler
              </span>
            )}
          </div>
        ) : (
          <DocumentIcon className="text-ink-500" />
        )}
      </div>
    </div>
  );
}
