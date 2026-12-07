import { useState } from "react";
import JsonCodeModal from "./JsonCodeModal";
import { useToasts } from "../util/toasts";
import { op } from "../util/analytics";
import {
  type EmbedLinkFields,
  embedLinkToJson,
  parseEmbedLinkJson,
} from "../util/embedLinkJson";

interface Props {
  fields: EmbedLinkFields;
  /** Gets the parsed fields once the JSON has been checked. */
  onSave: (fields: EmbedLinkFields) => void;
  onClose: () => void;
}

/** The JSON code of an embed link, like the one of the message editor. */
export default function ToolsEmbedLinksJson({
  fields,
  onSave,
  onClose,
}: Props) {
  const createToast = useToasts((s) => s.create);

  const [raw, setRaw] = useState(() => embedLinkToJson(fields));
  // Saving without an edit is just closing the view, not an import.
  const [edited, setEdited] = useState(false);

  function save() {
    if (!edited) {
      onClose();
      return;
    }

    let parsed: EmbedLinkFields;
    try {
      parsed = parseEmbedLinkJson(raw);
    } catch (e) {
      console.error(e);
      createToast({
        type: "error",
        title: "Couldn't read the embed link",
        message:
          "Check the JSON for typos like a missing quote or comma. Colors need all six digits, like #ff0000.",
      });
      return;
    }

    try {
      onSave(parsed);
    } catch (e) {
      console.error(e);
      createToast({
        type: "error",
        title: "Couldn't load the custom component",
        message:
          'It has to be a container, with "type": 17, and every component inside it needs a valid type and fields.',
      });
      return;
    }

    op.track("embed_link_json_imported");
    onClose();
  }

  return (
    <JsonCodeModal
      value={raw}
      onChange={(v) => {
        setRaw(v);
        setEdited(true);
      }}
      onSave={save}
      onClose={onClose}
    />
  );
}
