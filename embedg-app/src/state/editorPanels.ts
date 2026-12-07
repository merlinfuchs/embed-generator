import { useCallback } from "react";
import { useLocation, useNavigate } from "react-router-dom";
import { create } from "zustand";

/** The dialogs the editor opens on top of the message. */
export type EditorDialog = "new" | "json" | "share" | "settings";

interface EditorPanelsStore {
  /**
   * The AI assistant next to the editor. Kept apart from the dialogs, so
   * checking the settings or the JSON doesn't close the chat.
   */
  assistantOpen: boolean;
  setAssistantOpen: (open: boolean) => void;
}

/** Not persisted, so a reload starts without the assistant. */
export const useEditorPanelsStore = create<EditorPanelsStore>()((set) => ({
  assistantOpen: false,
  setAssistantOpen: (assistantOpen) => set({ assistantOpen }),
}));

export const setAssistantOpen = (open: boolean) =>
  useEditorPanelsStore.getState().setAssistantOpen(open);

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

  const openDialog = useCallback(
    (editorDialog: EditorDialog) => {
      // Swapping one dialog for another keeps the entry.
      const state: EditorDialogState = {
        editorDialog,
        pushed: current ? current.pushed : true,
      };
      navigate(location, { replace: !!current, state });
    },
    [navigate, location, current],
  );

  const closeDialog = useCallback(() => {
    if (!current) return;
    if (current.pushed) navigate(-1);
    else navigate(location, { replace: true, state: null });
  }, [navigate, location, current]);

  return { dialog: current?.editorDialog ?? null, openDialog, closeDialog };
}
