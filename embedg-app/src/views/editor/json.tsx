import { useEffect, useState } from "react";
import { op } from "../../util/analytics";
import JsonCodeModal from "../../components/JsonCodeModal";
import {
  setCurrentMessage,
  useDebouncedCurrentDocument,
} from "../../state/currentMessage";
import { parseMessageWithAction } from "../../discord/importSchema";
import { exportMessage } from "../../discord/exportMessage";
import { useEditorDialog } from "../../state/editorPanels";
import { useToasts } from "../../util/toasts";

export default function JsonView() {
  const { closeDialog } = useEditorDialog();
  const createToast = useToasts((s) => s.create);

  const msg = useDebouncedCurrentDocument(250)?.message;

  const [raw, setRaw] = useState("{}");
  // Saving without an edit is just closing the view, not an import.
  const [edited, setEdited] = useState(false);

  useEffect(() => {
    setRaw(msg ? JSON.stringify(exportMessage(msg), null, 2) : "{}");
  }, [msg]);

  function save() {
    try {
      const data = JSON.parse(raw);
      const parsedData = parseMessageWithAction(data);

      setCurrentMessage(parsedData);
      if (edited) op.track("json_imported");
      closeDialog();
    } catch (e) {
      console.error(e);
      createToast({
        type: "error",
        title: "Failed to parse message",
        message:
          "The message you entered is not a valid Discord webhook message. Please check for mistakes in your message and try again.",
      });
    }
  }

  return (
    <JsonCodeModal
      value={raw}
      onChange={(v) => {
        setRaw(v);
        setEdited(true);
      }}
      onSave={save}
      onClose={closeDialog}
    />
  );
}
