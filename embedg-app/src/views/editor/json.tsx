import ReactCodeMirror from "@uiw/react-codemirror";
import { useEffect, useState } from "react";
import { op } from "../../util/analytics";
import Modal from "../../components/Modal";
import {
  setCurrentMessage,
  useDebouncedCurrentDocument,
} from "../../state/currentMessage";
import { json, jsonParseLinter } from "@codemirror/lang-json";
import { githubDark, githubLight } from "@uiw/codemirror-theme-github";
import { isLightTheme, useResolvedTheme } from "../../util/theme";
import { linter, lintGutter } from "@codemirror/lint";
import { parseMessageWithAction } from "../../discord/importSchema";
import { exportMessage } from "../../discord/exportMessage";
import { useNavigate } from "react-router-dom";
import { useToasts } from "../../util/toasts";

export default function JsonView() {
  const resolvedTheme = useResolvedTheme();
  const navigate = useNavigate();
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
      navigate("/editor");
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
    <Modal height="full" onClose={() => navigate("/editor")}>
      <div className="h-full flex flex-col p-1.5 md:p-3">
        <ReactCodeMirror
          className="flex-1 rounded-lg overflow-hidden"
          height="100%"
          width="100%"
          value={raw}
          basicSetup={{
            lineNumbers: false,
            foldGutter: false,
            indentOnInput: true,
          }}
          extensions={[lintGutter(), json(), linter(jsonParseLinter())]}
          theme={isLightTheme(resolvedTheme) ? githubLight : githubDark}
          onChange={(v) => {
            setRaw(v);
            setEdited(true);
          }}
        />
        <div className="mt-3 flex justify-end space-x-2">
          <button
            className="border-2 border-white/15 hover:bg-white/5 hover:border-white/30 transition-colors px-3 py-2 rounded-lg text-white"
            onClick={() => navigate("/editor")}
          >
            Cancel
          </button>
          <button
            className="bg-azure-500 hover:bg-azure-400 px-3 py-2 rounded-lg text-white"
            onClick={save}
          >
            Save
          </button>
        </div>
      </div>
    </Modal>
  );
}
