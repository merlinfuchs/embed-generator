import { useShallow } from "zustand/react/shallow";
import clsx from "clsx";
import {
  MAX_ATTACHMENTS,
  MAX_TOTAL_ATTACHMENT_BYTES,
  formatFileSize,
  formatMB,
  keptAttachmentCount,
  useCurrentAttachmentsStore,
} from "../state/attachments";
import { AutoAnimate } from "../util/autoAnimate";
import Collapsable from "./Collapsable";
import { type ChangeEvent, useRef } from "react";
import EditorAttachment from "./EditorAttachment";
import { useComponentsV2Enabled } from "../state/document";
import { addAttachments } from "../util/addAttachments";
import { TrashIcon } from "@heroicons/react/20/solid";
import { CloudIcon } from "@heroicons/react/24/outline";

export default function EditorAttachments() {
  const attachments = useCurrentAttachmentsStore(
    useShallow((state) => state.attachments.map((a) => a.id)),
  );

  const kept = useCurrentAttachmentsStore((state) => state.kept);
  const removeKeptAttachment = useCurrentAttachmentsStore(
    (state) => state.removeKeptAttachment,
  );
  // Kept files take slots of the message too.
  const count = useCurrentAttachmentsStore(
    (state) => state.attachments.length + keptAttachmentCount(state),
  );

  const componentsV2Enabled = useComponentsV2Enabled();

  const totalBytes = useCurrentAttachmentsStore((state) =>
    state.attachments.reduce((acc, curr) => acc + curr.size, 0),
  );

  const clearAttachments = useCurrentAttachmentsStore(
    (state) => state.clearAttachments,
  );

  const inputRef = useRef<HTMLInputElement>(null);

  function handleAddAttachment() {
    if (count >= MAX_ATTACHMENTS) return;
    inputRef.current?.click();
  }

  function handleFileSelected(e: ChangeEvent<HTMLInputElement>) {
    const input = e.target;
    if (!input.files) return;

    const files = [...input.files];
    // Reset, or picking the same file again after an error does nothing.
    input.value = "";

    addAttachments(files);
  }

  return (
    <Collapsable
      id="attachments"
      title="Attachments"
      size="large"
      defaultCollapsed={true}
      validationPathPrefix="attachments"
      extra={
        <div className="flex space-x-2">
          <div className="text-sm italic font-light text-mist-400">
            {count} / {MAX_ATTACHMENTS}
          </div>
          <div
            className={clsx(
              "text-sm italic font-light",
              totalBytes <= MAX_TOTAL_ATTACHMENT_BYTES
                ? "text-mist-400"
                : "text-red",
            )}
          >
            {formatMB(totalBytes)} / {formatMB(MAX_TOTAL_ATTACHMENT_BYTES)}
          </div>
        </div>
      }
    >
      <div className="text-mist-400 mb-3">
        {componentsV2Enabled
          ? "These files are sent with the message. They only show up where a File or an image in the message uses them."
          : "These files are sent with the message. Discord shows them above the embeds, except the ones an embed uses as an image."}
      </div>
      <AutoAnimate className="flex flex-wrap">
        {attachments.map((id, i) => (
          <EditorAttachment
            index={i}
            id={id}
            key={id}
            spoilerToggle={!componentsV2Enabled}
          />
        ))}
      </AutoAnimate>
      {kept && kept.attachments.length > 0 && (
        <div className="mb-3">
          <div className="text-mist-400 text-sm mb-2">
            These files of the restored message couldn't be loaded into the
            editor, so they stay on Discord. Editing the message keeps them and
            a new message goes without. Remove one to delete it from the message
            with the next edit.
          </div>
          <div className="flex flex-wrap">
            {kept.attachments.map((a, i) => (
              <div
                key={a.id}
                className="bg-ink-700 w-56 mr-3 mb-3 rounded-lg p-2 flex items-center space-x-2"
              >
                <CloudIcon className="w-5 h-5 flex-none text-mist-400" />
                <div className="flex-auto min-w-0">
                  <div className="text-white truncate" title={a.name}>
                    {a.name}
                  </div>
                  <div className="text-xs text-mist-500">
                    {formatFileSize(a.size)}
                  </div>
                </div>
                <TrashIcon
                  className="w-5 h-5 flex-none cursor-pointer text-mist-300"
                  aria-label={`Remove ${a.name}`}
                  onClick={() => removeKeptAttachment(i)}
                />
              </div>
            ))}
          </div>
        </div>
      )}
      <div className="space-x-3">
        <button
          className={clsx(
            "px-3 py-2 rounded-lg text-white",
            count < MAX_ATTACHMENTS
              ? "bg-azure-500 hover:bg-azure-400"
              : "bg-ink-700 cursor-not-allowed",
          )}
          disabled={count >= MAX_ATTACHMENTS}
          onClick={handleAddAttachment}
        >
          Add Attachment
        </button>
        <button
          className="px-3 py-2 rounded-lg text-white border-2 border-red/70 hover:bg-red hover:border-red transition-colors"
          onClick={clearAttachments}
        >
          Clear Attachments
        </button>
      </div>

      <input
        type="file"
        className="hidden"
        ref={inputRef}
        onChange={handleFileSelected}
        multiple={count < MAX_ATTACHMENTS - 1}
      />
    </Collapsable>
  );
}
