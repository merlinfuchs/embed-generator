import {
  type ReactNode,
  createContext,
  useContext,
  useEffect,
  useMemo,
  useRef,
} from "react";
import type { VariableWire } from "../api/wire";
import {
  sendsSameWithVariables,
  usesLegacyTemplates,
} from "../discord/variables";
import { useDebouncedDocument } from "../state/currentMessage";
import { toMessage } from "../state/documentConvert";
import {
  type DocumentStoreApi,
  type MessageNode,
  useDocument,
  useDocumentStoreApi,
} from "../state/document";
import { useSendSettingsStore } from "../state/sendSettings";
import {
  type VariablesScope,
  type VariablesSettings,
  VariablesSettingsProvider,
  useVariablesSettings,
} from "../state/variables";
import Notice from "./Notice";

const LEGACY_DOCS_URL = "https://message.style/docs/guides/legacy-variables";

/**
 * Switches something saved before the new variables existed over to them when
 * it's loaded, if that changes nothing about what it sends. A message without
 * any braces is sent the same either way, so only those with old templates or
 * text in braces stay behind and get the notice. It's only checked once per
 * load, keyed by `key`, as text in the middle of an edit can briefly have no
 * braces. `read` returns the value, or undefined while it isn't loaded.
 */
function useUpgradeOnLoad(
  key: string,
  read: () => unknown,
  legacy: boolean,
  upgrade: () => void,
) {
  const checked = useRef<string | null>(null);
  useEffect(() => {
    if (checked.current === key) return;
    const value = read();
    if (value === undefined) return;
    checked.current = key;
    if (legacy && sendsSameWithVariables(value)) upgrade();
  });
}

/** The message in the editor once typing settles, for the notice below the provider. */
const DebouncedMessageContext = createContext<unknown>(undefined);

function enableVariables(store: DocumentStoreApi) {
  const { rootId, update } = store.getState();
  update<MessageNode>(rootId, { variables: "expr" });
}

/** The variables of the message in the editor, which also covers the actions of its components. */
export function MessageVariablesProvider({
  children,
}: {
  children: ReactNode;
}) {
  const store = useDocumentStoreApi();
  const variables = useDocument((s) => {
    const root = s.nodes[s.rootId];
    return root?.type === "message" ? root.variables : undefined;
  });
  // A new root on every load, like restoring or importing a message.
  const rootId = useDocument((s) => s.rootId);
  const message = useDebouncedDocument(store, 500)?.message;
  const { mode, guildId, channelId } = useSendSettingsStore();

  useUpgradeOnLoad(
    rootId,
    () => toMessage(store.getState()).message,
    variables !== "expr",
    () => enableVariables(store),
  );

  const settings = useMemo<VariablesSettings>(
    () => ({
      scope: mode === "webhook" ? "webhook" : "message",
      enabled: variables === "expr",
      guildId: mode === "channel" ? guildId : null,
      channelId: mode === "channel" ? channelId : null,
    }),
    [mode, guildId, channelId, variables],
  );

  return (
    <DebouncedMessageContext.Provider value={message}>
      <VariablesSettingsProvider value={settings}>
        {children}
      </VariablesSettingsProvider>
    </DebouncedMessageContext.Provider>
  );
}

/** Inputs below are filled in for another scope than the message, like the actions of a button. */
export function ScopedVariables({
  scope,
  children,
}: {
  scope: VariablesScope;
  children: ReactNode;
}) {
  const parent = useVariablesSettings();
  const settings = useMemo(
    () => (parent ? { ...parent, scope } : null),
    [parent, scope],
  );

  return (
    <VariablesSettingsProvider value={settings}>
      {children}
    </VariablesSettingsProvider>
  );
}

/** The variables of the actions of a command or form, which are saved on their own. */
export function ActionSetVariablesProvider({
  scope,
  loadKey,
  read,
  variables,
  setVariables,
  fields,
  children,
}: {
  scope: "command" | "form";
  /** Changes when another set is loaded, like the id of the command. */
  loadKey: string;
  /** The set right now, undefined while it isn't loaded. */
  read: () => unknown;
  /** The engine of the set right now. */
  variables: "expr" | undefined;
  setVariables: () => void;
  fields?: Record<string, VariableWire[]>;
  children: ReactNode;
}) {
  const guildId = useSendSettingsStore((s) => s.guildId);
  const enabled = variables === "expr";

  useUpgradeOnLoad(loadKey, read, !enabled, setVariables);

  const settings = useMemo<VariablesSettings>(
    () => ({ scope, enabled, guildId, channelId: null, fields }),
    [scope, enabled, guildId, fields],
  );

  return (
    <VariablesSettingsProvider value={settings}>
      {children}
    </VariablesSettingsProvider>
  );
}

/**
 * Shown for something saved before the new variables existed that still has
 * old templates or text in braces, which the new ones would change.
 */
export function LegacyVariablesNotice({
  value,
  what,
  onEnable,
}: {
  value: unknown;
  /** Like "message" or "command". */
  what: string;
  onEnable: () => void;
}) {
  const settings = useVariablesSettings();
  if (!settings || settings.enabled || value === undefined) return null;

  if (usesLegacyTemplates(value)) {
    return (
      <Notice
        tone="warning"
        action={
          <a
            href={LEGACY_DOCS_URL}
            target="_blank"
            rel="noreferrer"
            className="underline hover:text-white whitespace-nowrap"
          >
            Old variables
          </a>
        }
      >
        This {what} uses the old variables, like{" "}
        <code>{"{{ .Server.Name }}"}</code>. They keep working, but the new ones
        like <code>{"{server.name}"}</code> are off for it.
      </Notice>
    );
  }

  return (
    <Notice
      tone="warning"
      action={
        <button
          type="button"
          className="px-3 py-1.5 rounded-lg bg-azure-500 hover:bg-azure-400 text-white whitespace-nowrap"
          onClick={onEnable}
        >
          Turn on variables
        </button>
      }
    >
      This {what} was made before variables like <code>{"{server.name}"}</code>,
      so text in braces is sent as written. Turn them on to fill it in.
    </Notice>
  );
}

/** The notice for the message in the editor, inside MessageVariablesProvider. */
export function MessageVariablesNotice() {
  const store = useDocumentStoreApi();
  const message = useContext(DebouncedMessageContext);

  return (
    <LegacyVariablesNotice
      value={message}
      what="message"
      onEnable={() => enableVariables(store)}
    />
  );
}
