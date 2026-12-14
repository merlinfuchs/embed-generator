import {
  type ReactNode,
  createContext,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import { convertVariables, useVariablesConvertQuery } from "../api/queries";
import type { VariableWire, VariablesConvertRequestWire } from "../api/wire";
import { parseMessageWithAction } from "../discord/importSchema";
import { toMessage } from "../state/documentConvert";
import { useToasts } from "../util/toasts";
import {
  sendsSameWithVariables,
  usesLegacyTemplates,
} from "../discord/variables";
import { useDebouncedDocument } from "../state/currentMessage";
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
  kind,
  current,
  onEnable,
  onConvert,
}: {
  value: unknown;
  /** Like "message" or "command". */
  what: string;
  kind: "message" | "action_set";
  /** The value right now, which the debounced value can lag behind. */
  current: () => unknown;
  onEnable: () => void;
  /** Takes the converted value, which sends the same with the new variables. */
  onConvert: (converted: unknown) => void;
}) {
  const settings = useVariablesSettings();
  const createToast = useToasts((s) => s.create);
  const [converting, setConverting] = useState(false);

  const legacy =
    settings && !settings.enabled && value !== undefined
      ? usesLegacyTemplates(value)
      : false;
  const check = useVariablesConvertQuery(
    legacy ? convertRequest(kind, value) : null,
  );
  const convertible = !!(check.data?.success && check.data.data.convertible);

  if (!settings || settings.enabled || value === undefined) return null;

  async function convert() {
    setConverting(true);
    try {
      const res = await convertVariables(convertRequest(kind, current()));
      const converted = res.success ? res.data[kind] : null;
      if (!res.success || !res.data.convertible || !converted) {
        createToast({
          title: "Couldn't convert the variables",
          message: `This ${what} uses if, range, or functions, which only work with the old variables.`,
          type: "error",
        });
        return;
      }
      onConvert(converted);
    } finally {
      setConverting(false);
    }
  }

  if (legacy) {
    return (
      <Notice
        tone="warning"
        action={
          convertible ? (
            <button
              type="button"
              className="px-3 py-1.5 rounded-lg bg-azure-500 hover:bg-azure-400 text-white whitespace-nowrap disabled:opacity-50"
              onClick={convert}
              disabled={converting}
            >
              Convert
            </button>
          ) : (
            <a
              href={LEGACY_DOCS_URL}
              target="_blank"
              rel="noreferrer"
              className="underline hover:text-white whitespace-nowrap"
            >
              Old variables
            </a>
          )
        }
      >
        {convertible ? (
          <>
            This {what} uses the old variables, like{" "}
            <code>{"{{ .Server.Name }}"}</code>. Convert it to the new ones,
            like <code>{"{server.name}"}</code>. It sends the same as before.
          </>
        ) : (
          <>
            This {what} uses old variables with if, range, or functions, so it
            can't be converted. They keep working. New variables like{" "}
            <code>{"{server.name}"}</code> are sent as written in it.
          </>
        )}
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

function convertRequest(
  kind: "message" | "action_set",
  value: unknown,
): VariablesConvertRequestWire {
  const raw = value as Record<string, any>;
  return kind === "message"
    ? { message: raw, action_set: null }
    : { message: null, action_set: raw };
}

/** The notice for the message in the editor, inside MessageVariablesProvider. */
export function MessageVariablesNotice() {
  const store = useDocumentStoreApi();
  const message = useContext(DebouncedMessageContext);

  return (
    <LegacyVariablesNotice
      value={message}
      what="message"
      kind="message"
      current={() => toMessage(store.getState()).message}
      onEnable={() => enableVariables(store)}
      onConvert={(converted) => {
        store.getState().replaceAll(parseMessageWithAction(converted));
      }}
    />
  );
}
