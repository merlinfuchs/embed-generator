import { useRef } from "react";
import { useLocation, useNavigate } from "react-router-dom";

/** The dialogs the editor opens on top of the message. */
export type EditorDialog = "new" | "json" | "share" | "settings";

export interface EditorDialogState {
  editorDialog: EditorDialog;
  /** Whether opening the dialog pushed the entry, so closing can go back. */
  pushed: boolean;
}

function dialogState(state: unknown): EditorDialogState | null {
  return state && typeof state === "object" && "editorDialog" in state
    ? (state as EditorDialogState)
    : null;
}

/**
 * The open dialog lives in the history entry instead of the URL. Opening one
 * pushes an entry, so the back button closes it like it did when each dialog
 * had its own URL. Closing goes back too, so no stale entry is left.
 */
export function useEditorDialog() {
  const location = useLocation();
  const navigate = useNavigate();
  const current = dialogState(location.state);
  // The entry already being closed, so a double click doesn't go back twice
  // before the closed dialog renders.
  const closing = useRef<string | null>(null);

  function openDialog(editorDialog: EditorDialog) {
    // Swapping one dialog for another keeps the entry.
    const state: EditorDialogState = {
      editorDialog,
      pushed: current ? current.pushed : true,
    };
    navigate(location, { replace: !!current, state });
  }

  function closeDialog() {
    if (!current || closing.current === location.key) return;
    closing.current = location.key;
    if (current.pushed) navigate(-1);
    else navigate(location, { replace: true, state: null });
  }

  return { dialog: current?.editorDialog ?? null, openDialog, closeDialog };
}
