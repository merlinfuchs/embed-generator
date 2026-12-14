import { type ReactNode, createContext, useContext, useMemo } from "react";
import { useVariablesQueries } from "../api/queries";
import type {
  CustomCommandParameterWire,
  VariableFunctionWire,
  VariableWire,
} from "../api/wire";

/** Where a text is sent from, which decides the variables it can use. */
export type VariablesScope =
  | "webhook"
  | "message"
  | "component"
  | "command"
  | "form";

export interface VariablesSettings {
  scope: VariablesScope;
  /** Whether the text is filled in with the new variables, as opposed to the legacy templates. */
  enabled: boolean;
  /** Where the message is sent, for the preview of the values. */
  guildId: string | null;
  channelId: string | null;
  /**
   * Fields only the editor knows, like the options of a command, by the name
   * of the variable they belong to.
   */
  fields?: Record<string, VariableWire[]>;
}

const VariablesContext = createContext<VariablesSettings | null>(null);
const VariablesInfoContext = createContext<VariablesInfo | null>(null);

/**
 * Set around the inputs whose text the server fills in. Without it, inputs
 * show no variables. The lists are loaded here once for all inputs below.
 */
export function VariablesSettingsProvider({
  value,
  children,
}: {
  value: VariablesSettings | null;
  children: ReactNode;
}) {
  const info = useVariablesInfo(value);
  return (
    <VariablesContext.Provider value={value}>
      <VariablesInfoContext.Provider value={info}>
        {children}
      </VariablesInfoContext.Provider>
    </VariablesContext.Provider>
  );
}

export function useVariablesSettings() {
  return useContext(VariablesContext);
}

/** The variables the inputs under the closest provider can use, null when they can't use any. */
export function useVariables() {
  return useContext(VariablesInfoContext);
}

const SCOPES: VariablesScope[] = [
  "webhook",
  "message",
  "component",
  "command",
  "form",
];

export interface VariablesInfo {
  settings: VariablesSettings;
  variables: VariableWire[];
  functions: VariableFunctionWire[];
  /** The scopes each top-level name is available in. */
  available: Map<string, VariablesScope[]>;
}

function useVariablesInfo(
  settings: VariablesSettings | null,
): VariablesInfo | null {
  // Five small lists, fetched once each, to tell which names are available elsewhere.
  const results = useVariablesQueries(SCOPES, !!settings?.enabled);
  const lists = results.map((r) => r.data);
  const scopeData = settings
    ? lists[SCOPES.indexOf(settings.scope)]
    : undefined;

  return useMemo(() => {
    if (!settings?.enabled || !scopeData?.success) return null;

    const available = new Map<string, VariablesScope[]>();
    lists.forEach((res, i) => {
      if (!res?.success) return;
      for (const v of res.data.variables) {
        available.set(v.name, [...(available.get(v.name) ?? []), SCOPES[i]]);
      }
    });

    const listed = scopeData.data.variables;
    const variables = listed.map((v) => {
      const fields = settings.fields?.[v.name];
      return fields
        ? { ...v, fields: fields.map((f) => resolveField(f, listed)) }
        : v;
    });
    return {
      settings,
      variables,
      functions: scopeData.data.functions,
      available,
    };
  }, [settings, ...lists]);
}

const ATTACHMENT_FIELDS: VariableWire[] = [
  { name: "id", description: "", type: "text", fields: [] },
  { name: "url", description: "", type: "text", fields: [] },
  { name: "filename", description: "", type: "text", fields: [] },
  { name: "size", description: "In bytes", type: "number", fields: [] },
];

/**
 * Fills in the fields of a field that holds a user, channel, role or file,
 * like a command option, from the variables the server lists.
 */
function resolveField(field: VariableWire, listed: VariableWire[]) {
  const fieldsOf = (name: string) =>
    listed.find((v) => v.name === name)?.fields ?? [];
  switch (field.type) {
    case "user":
      return { ...field, type: "object", fields: fieldsOf("user") };
    case "channel":
      return { ...field, type: "object", fields: fieldsOf("channel") };
    case "role":
      return {
        ...field,
        type: "object",
        fields: fieldsOf("user").find((f) => f.name === "roles")?.fields ?? [],
      };
    case "attachment":
      return { ...field, type: "object", fields: ATTACHMENT_FIELDS };
    default:
      return field;
  }
}

/** Option types of a command by what their value is in args. */
const ARG_TYPES: Record<number, string> = {
  3: "text",
  4: "number",
  5: "boolean",
  6: "user",
  7: "channel",
  8: "role",
  9: "user",
  10: "number",
  11: "attachment",
};

/** The options of a command as fields of args, for the variables in its actions. */
export function commandArgFields(
  parameters: CustomCommandParameterWire[],
): Record<string, VariableWire[]> {
  return {
    args: parameters
      .filter((p) => p.name)
      .map((p) => ({
        name: p.name,
        description: p.description,
        type: ARG_TYPES[p.type] ?? "text",
        fields: [],
      })),
  };
}

/** Why a placeholder is sent as written, or null when it's filled in. */
export type PlaceholderProblem =
  | { kind: "unknown"; name: string }
  | { kind: "unavailable"; name: string; scopes: VariablesScope[] }
  | { kind: "field"; name: string; field: string }
  // A field read from a list instead of from each of its items.
  | { kind: "list"; name: string; field: string }
  // A webhook message, which is sent as written with every placeholder in it.
  | { kind: "webhook" };

const KEYWORDS = new Set([
  "true",
  "false",
  "nil",
  "and",
  "or",
  "not",
  "in",
  "matches",
  "contains",
  "startsWith",
  "endsWith",
  "let",
  "if",
  "else",
]);

/**
 * Checks the names an expression reads against the variables. Only what can
 * be told without running it: a name that doesn't exist here, or a field that
 * a variable doesn't have. The preview of the values tells the rest.
 */
export function checkPlaceholder(
  expression: string,
  info: VariablesInfo,
): PlaceholderProblem | null {
  if (info.settings.scope === "webhook") return { kind: "webhook" };

  // Strings can contain anything, so they're left out.
  const code = expression.replace(
    /"(?:[^"\\]|\\.)*"|'(?:[^'\\]|\\.)*'|`[^`]*`/g,
    '""',
  );
  const declared = new Set(
    [...code.matchAll(/\blet\s+([A-Za-z_]\w*)/g)].map((m) => m[1]),
  );

  // A name not after a dot, with its chain of fields, unless it's called.
  const chain = /(^|[^.\w#])([A-Za-z_]\w*)((?:\.[A-Za-z_]\w*)*)(\s*\()?/g;
  for (const m of code.matchAll(chain)) {
    const [, , name, fields, call] = m;
    if (call || KEYWORDS.has(name) || declared.has(name)) continue;

    const variable = info.variables.find((v) => v.name === name);
    if (!variable) {
      const scopes = info.available.get(name);
      return scopes
        ? { kind: "unavailable", name, scopes }
        : { kind: "unknown", name };
    }

    let current: VariableWire = variable;
    let path = name;
    for (const field of fields.split(".").slice(1)) {
      // Fields of objects without a known shape, like the options of a command, can't be checked.
      if (!current.fields?.length) break;
      if (current.type === "list") return { kind: "list", name: path, field };
      const next = current.fields.find((f) => f.name === field);
      if (!next) return { kind: "field", name: path, field };
      current = next;
      path = `${path}.${field}`;
    }
  }
  return null;
}

const SCOPE_NAMES: Record<VariablesScope, string> = {
  webhook: "messages sent through a webhook",
  message: "messages sent to a channel",
  component: "replies to buttons and select menus",
  command: "replies to custom commands",
  form: "replies to forms",
};

/** What the editor shows for a placeholder that's sent as written. */
export function placeholderProblemText(problem: PlaceholderProblem) {
  switch (problem.kind) {
    case "unknown":
      return `{${problem.name}} isn't a variable, so it's sent as written.`;
    case "field":
      return `{${problem.name}} has no ${problem.field}, so it's sent as written.`;
    case "list":
      return `{${problem.name}} is a list, so it has no ${problem.field}. Use {map(${problem.name}, .${problem.field})} for the ${problem.field} of each.`;
    case "webhook":
      return "Variables are only filled in when you send to a channel. Here they're sent as written.";
    case "unavailable": {
      const where = problem.scopes
        .filter((s) => s !== "webhook")
        .map((s) => SCOPE_NAMES[s]);
      return `{${problem.name}} only works in ${joinList(where)}, so it's sent as written here.`;
    }
  }
}

function joinList(items: string[]) {
  if (items.length <= 2) return items.join(" and ");
  return `${items.slice(0, -1).join(", ")}, and ${items[items.length - 1]}`;
}
