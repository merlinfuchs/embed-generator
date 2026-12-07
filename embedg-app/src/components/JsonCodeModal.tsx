import ReactCodeMirror from "@uiw/react-codemirror";
import { json, jsonParseLinter } from "@codemirror/lang-json";
import { githubDark } from "@uiw/codemirror-theme-github";
import { linter, lintGutter } from "@codemirror/lint";
import Modal from "./Modal";

const basicSetup = {
  lineNumbers: false,
  foldGutter: false,
  indentOnInput: true,
};

// Built once, a new array on every keystroke would reconfigure the editor.
const extensions = [lintGutter(), json(), linter(jsonParseLinter())];

interface Props {
  value: string;
  onChange: (value: string) => void;
  onSave: () => void;
  onClose: () => void;
}

/** A full height JSON editor with Cancel and Save buttons. */
export default function JsonCodeModal({
  value,
  onChange,
  onSave,
  onClose,
}: Props) {
  return (
    <Modal height="full" onClose={onClose}>
      <div className="h-full flex flex-col p-1.5 md:p-3">
        <ReactCodeMirror
          className="flex-1 rounded-lg overflow-hidden"
          height="100%"
          width="100%"
          value={value}
          basicSetup={basicSetup}
          extensions={extensions}
          theme={githubDark}
          onChange={onChange}
        />
        <div className="mt-3 flex justify-end space-x-2">
          <button
            className="border-2 border-white/15 hover:bg-white/5 hover:border-white/30 transition-colors px-3 py-2 rounded-lg text-white"
            onClick={onClose}
          >
            Cancel
          </button>
          <button
            className="bg-azure-500 hover:bg-azure-400 px-3 py-2 rounded-lg text-white"
            onClick={onSave}
          >
            Save
          </button>
        </div>
      </div>
    </Modal>
  );
}
