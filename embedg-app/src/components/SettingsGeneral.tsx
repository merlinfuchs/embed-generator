import { useState } from "react";
import { useShallow } from "zustand/react/shallow";
import { type Theme, useSettingsStore } from "../state/settings";
import CheckBox from "./CheckBox";
import ConfirmModal from "./ConfirmModal";
import SegmentedControl from "./SegmentedControl";

// Discord's own names and order, lightest to darkest.
const themeOptions: { value: Theme; label: string }[] = [
  { value: "light", label: "Light" },
  { value: "ash", label: "Ash" },
  { value: "dark", label: "Dark" },
  { value: "onyx", label: "Onyx" },
  { value: "system", label: "Sync with computer" },
];

export default function SettingsGeneral() {
  const [theme, setTheme] = useSettingsStore(
    useShallow((s) => [s.theme, s.setTheme]),
  );
  const [editHistoryEnabled, setEditHistoryEnabled] = useSettingsStore(
    useShallow((s) => [s.editHistoryEnabled, s.setEditHistoryEnabled]),
  );
  const [alwaysCollapseSidebar, setAlwaysCollapseSidebar] = useSettingsStore(
    useShallow((s) => [s.alwaysCollapseSidebar, s.setAlwaysCollapseSidebar]),
  );
  const [confirmOnExit, setConfirmOnExit] = useSettingsStore(
    useShallow((s) => [s.confirmOnExit, s.setConfirmOnExit]),
  );

  const [clearModal, setClearModal] = useState(false);

  function clearAll() {
    localStorage.clear();
    window.location.reload();
  }

  return (
    <div className="bg-ink-700 rounded-lg p-5">
      <div className="space-y-6 mb-10">
        <div className="flex flex-col gap-3">
          <div>
            <div className="text-white font-medium text-lg">Theme</div>
            <div className="text-mist-400 font-light text-sm">
              The same themes as Discord. Sync with computer uses Light or Dark
              depending on your device.
            </div>
          </div>
          <SegmentedControl
            options={themeOptions}
            value={theme}
            onChange={setTheme}
          />
        </div>
        <div className="flex items-center">
          <CheckBox
            checked={editHistoryEnabled}
            onChange={setEditHistoryEnabled}
            label="Edit History"
          />
          <div>
            <div className="text-white font-medium text-lg ml-3">
              Edit History
            </div>
            <div className="text-mist-400 font-light text-sm ml-3">
              Edit history allows you undo and redo the last 10 changes to a
              message. Disabling this may reduce the memory usage of the app.
            </div>
          </div>
        </div>
        <div className="flex items-center">
          <CheckBox
            checked={alwaysCollapseSidebar}
            onChange={setAlwaysCollapseSidebar}
            label="Keep Sidebar Collapsed"
          />
          <div>
            <div className="text-white font-medium text-lg ml-3">
              Keep Sidebar Collapsed
            </div>
            <div className="text-mist-400 font-light text-sm ml-3">
              Start every page with the sidebar collapsed, even on large
              screens.
            </div>
          </div>
        </div>
        <div className="flex items-center">
          <CheckBox
            checked={confirmOnExit}
            onChange={setConfirmOnExit}
            label="Confirm On Exit"
          />
          <div>
            <div className="text-white font-medium text-lg ml-3">
              Confirm On Exit
            </div>
            <div className="text-mist-400 font-light text-sm ml-3">
              This will show a confirmation dialog when you try to leave the
              app.
            </div>
          </div>
        </div>
      </div>

      <div className="flex justify-end">
        <button
          className="px-3 py-2 rounded-lg text-white border-2 border-red/70 hover:bg-red hover:border-red transition-colors"
          onClick={() => setClearModal(true)}
        >
          Clear Local Data
        </button>
      </div>
      {clearModal && (
        <ConfirmModal
          title="Are you sure that you want to clear all local data?"
          subTitle="The message editor and all your app settings will be cleared."
          onClose={() => setClearModal(false)}
          onConfirm={clearAll}
        >
          Your saved messages, scheduled messages and custom commands are stored
          on the server and are not affected.
        </ConfirmModal>
      )}
    </div>
  );
}
