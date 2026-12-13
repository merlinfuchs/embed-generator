import { create } from "zustand";
import { persist } from "zustand/middleware";
import type {
  AssistantChatMessageWire,
  AssistantFieldWire,
  AssistantLinkWire,
} from "../api/wire";
import { localStorageJSON } from "./storage";

export interface AssistantChatEntry extends AssistantChatMessageWire {
  // A request the user can send to make the change the answer suggests.
  buildPrompt?: string;
  // What the assistant asks the user to fill in.
  fields?: AssistantFieldWire[];
  // Problems left with the assistant's message.
  issues?: string[];
  repaired?: boolean;
  // The pages the assistant read for the prompt.
  links?: AssistantLinkWire[];
  // The prompt failed, and content is the error.
  failed?: boolean;
}

/**
 * The chat with the assistant. Kept outside the panel, so closing it neither
 * loses the chat nor a prompt that is still running.
 */
export interface AssistantStore {
  /**
   * Whether the panel is open next to the editor. Apart from the editor's
   * dialogs, so checking the settings or the JSON doesn't close the chat.
   */
  open: boolean;
  // The server the chat is about, as it uses its roles and prompts.
  guildId: string | null;
  entries: AssistantChatEntry[];
  busy: boolean;
  /**
   * Whether the assistant reads the links in the user's prompts. Kept between
   * visits, like a setting.
   */
  readLinks: boolean;

  /** Starts a new chat if the server changed. */
  setGuildId: (guildId: string | null) => void;
  /** Adds the entry unless the chat moved on to another server since. */
  addEntry: (guildId: string, entry: AssistantChatEntry) => void;
  setOpen: (open: boolean) => void;
  setBusy: (busy: boolean) => void;
  setReadLinks: (readLinks: boolean) => void;
  clear: () => void;
}

export const useAssistantStore = create<AssistantStore>()(
  persist(
    (set) => ({
      open: false,
      guildId: null,
      entries: [],
      busy: false,
      readLinks: false,

      setGuildId: (guildId) =>
        set((s) => (s.guildId === guildId ? s : { guildId, entries: [] })),
      addEntry: (guildId, entry) =>
        set((s) =>
          s.guildId === guildId ? { entries: [...s.entries, entry] } : s,
        ),
      setOpen: (open) => set({ open }),
      setBusy: (busy) => set({ busy }),
      setReadLinks: (readLinks) => set({ readLinks }),
      clear: () => set({ entries: [] }),
    }),
    {
      name: "assistant",
      version: 0,
      storage: localStorageJSON,
      // Only the setting, as the chat is about one server and visit.
      partialize: (s) => ({ readLinks: s.readLinks }),
    },
  ),
);
