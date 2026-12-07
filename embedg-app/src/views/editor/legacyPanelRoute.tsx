import { useEffect } from "react";
import { Navigate } from "react-router-dom";
import { useAssistantStore } from "../../state/assistant";
import type { EditorDialog, EditorDialogState } from "../../state/editorPanels";

/**
 * The editor's panels used to have their own URLs, like /editor/settings.
 * Old links and bookmarks still open them, then land on the plain editor URL.
 */
export default function LegacyPanelRoute({
  panel,
}: {
  panel: EditorDialog | "assistant";
}) {
  useEffect(() => {
    if (panel === "assistant") useAssistantStore.getState().setOpen(true);
  }, [panel]);

  // Replaced instead of pushed, so closing it can't go back out of the editor.
  const state: EditorDialogState | null =
    panel === "assistant" ? null : { editorDialog: panel, pushed: false };

  return (
    <Navigate
      replace
      to={{ pathname: "/editor", search: location.search }}
      state={state}
    />
  );
}
