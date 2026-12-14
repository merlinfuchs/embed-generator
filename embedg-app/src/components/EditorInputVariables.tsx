import { ChevronRightIcon } from "@heroicons/react/20/solid";
import clsx from "clsx";
import { Braces } from "lucide-react";
import {
  type ReactNode,
  type RefObject,
  useMemo,
  useRef,
  useState,
} from "react";
import type { VariableWire } from "../api/wire";
import { placeholderAtCursor, scanVariables } from "../discord/variables";
import {
  checkPlaceholder,
  type PlaceholderProblem,
  placeholderProblemText,
  type VariablesInfo,
} from "../state/variables";
import Picker, { PickerOption, pickerTriggerProps } from "./Picker";

type InputElement = HTMLInputElement & HTMLTextAreaElement;

/** Replaces text from start to the cursor, or the selection, and puts the cursor after it. */
export function replaceAtCursor(
  input: InputElement,
  onChange: (value: string) => void,
  insert: string,
  from?: number,
) {
  const start = from ?? input.selectionStart ?? input.value.length;
  const end = input.selectionEnd ?? start;
  const value = input.value.slice(0, start) + insert + input.value.slice(end);
  onChange(value);

  const cursor = start + insert.length;
  requestAnimationFrame(() => {
    input.focus();
    input.setSelectionRange(cursor, cursor);
  });
}

export interface CheckedPlaceholder {
  start: number;
  end: number;
  problem: PlaceholderProblem | null;
}

/** The placeholders of a text with why each is sent as written, if it is. */
export function useCheckedPlaceholders(
  value: string,
  info: VariablesInfo | null,
): CheckedPlaceholder[] {
  return useMemo(
    () =>
      info
        ? scanVariables(value)
            .filter((s) => s.placeholder)
            .map((s) => ({
              start: s.start,
              end: s.end,
              problem: checkPlaceholder(s.text, info),
            }))
        : [],
    [value, info],
  );
}

/**
 * Sits behind the input with the same text in transparent letters, so marks
 * on the placeholders show through the input's transparent background.
 */
export function VariablesHighlight({
  value,
  placeholders,
  multiline,
  padRight,
  scroll,
}: {
  value: string;
  placeholders: CheckedPlaceholder[];
  multiline: boolean;
  /** Matches the input's room for the variables button. */
  padRight: boolean;
  scroll: { top: number; left: number };
}) {
  const parts = useMemo(() => {
    const res: ReactNode[] = [];
    let last = 0;
    for (const p of placeholders) {
      res.push(value.slice(last, p.start));
      res.push(
        <mark
          key={p.start}
          className={clsx(
            "rounded-sm text-transparent",
            p.problem ? "bg-mist-500/25" : "bg-azure-500/35",
          )}
        >
          {value.slice(p.start, p.end)}
        </mark>,
      );
      last = p.end;
    }
    res.push(value.slice(last));
    // A trailing newline in a textarea starts an empty line the div would drop.
    if (multiline) res.push("\u200b");
    return res;
  }, [value, placeholders, multiline]);

  return (
    <div
      aria-hidden
      className={clsx(
        "absolute inset-0 pl-3 py-2 overflow-hidden pointer-events-none text-transparent",
        padRight ? "pr-10" : "pr-3",
        multiline ? "whitespace-pre-wrap break-words" : "whitespace-pre",
      )}
    >
      <div
        style={{
          transform: `translate(${-scroll.left}px, ${-scroll.top}px)`,
        }}
      >
        {parts}
      </div>
    </div>
  );
}

/** Says why placeholders of the text are sent as written. */
export function VariablesProblems({
  placeholders,
  info,
}: {
  placeholders: CheckedPlaceholder[];
  info: VariablesInfo;
}) {
  const problems = useMemo(() => {
    const texts = placeholders.flatMap((p) =>
      p.problem ? [placeholderProblemText(p.problem)] : [],
    );
    return [...new Set(texts)];
  }, [placeholders, info]);

  if (!problems.length) return null;

  return (
    <div className="mt-1 space-y-0.5 text-sm text-mist-400">
      {problems.slice(0, 3).map((p) => (
        <div key={p}>{p}</div>
      ))}
      {problems.length > 3 && (
        <div>And {problems.length - 3} more sent as written.</div>
      )}
    </div>
  );
}

interface Suggestion {
  /** What the placeholder becomes, without the braces. */
  path: string;
  name: string;
  description: string;
  /** A function, inserted with an open parenthesis. */
  call?: boolean;
}

/** The variables and fields that complete what's typed after `{`, like `user.na`. */
function suggestionsFor(query: string, info: VariablesInfo): Suggestion[] {
  const parts = query.split(".");
  const prefix = parts.pop() ?? "";
  let fields: VariableWire[] = info.variables;
  for (const part of parts) {
    const next = fields.find((f) => f.name === part);
    // A list has no fields of its own, only its items do.
    if (!next?.fields?.length || next.type === "list") return [];
    fields = next.fields;
  }

  const base = parts.length ? `${parts.join(".")}.` : "";
  const res: Suggestion[] = fields
    .filter((f) => f.name.startsWith(prefix))
    .map((f) => ({
      path: base + f.name,
      name: f.name,
      description: f.description,
    }));
  if (!parts.length) {
    for (const fn of info.functions) {
      if (fn.name.startsWith(prefix)) {
        res.push({
          path: fn.name,
          name: fn.signature,
          description: fn.description,
          call: true,
        });
      }
    }
  }
  return res.slice(0, 8);
}

/** Suggests variables while `{` and a name are typed, and inserts the one picked. */
export function useVariableSuggestions(
  inputRef: RefObject<InputElement>,
  value: string,
  onChange: (value: string) => void,
  info: VariablesInfo | null,
) {
  const [cursor, setCursor] = useState<number | null>(null);
  const [active, setActive] = useState(0);
  const [dismissed, setDismissed] = useState<number | null>(null);

  // A webhook fills in nothing, so there's nothing to suggest.
  const typed =
    info && info.settings.scope !== "webhook" && cursor !== null
      ? placeholderAtCursor(value, cursor)
      : null;
  const suggestions = useMemo(
    () => (typed && info ? suggestionsFor(typed.query, info) : []),
    [typed?.query, info],
  );
  const open = !!typed && suggestions.length > 0 && dismissed !== typed.start;

  function track() {
    const input = inputRef.current;
    if (!input) return;
    setCursor(
      input.selectionStart === input.selectionEnd ? input.selectionStart : null,
    );
    setActive(0);
  }

  function accept(s: Suggestion) {
    const input = inputRef.current;
    if (!input || !typed) return;
    const after = input.value.slice(input.selectionEnd ?? 0);
    const insert = s.call
      ? `{${s.path}(`
      : `{${s.path}${after.startsWith("}") ? "" : "}"}`;
    replaceAtCursor(input, onChange, insert, typed.start);
    setCursor(null);
  }

  function onKeyDown(e: React.KeyboardEvent) {
    if (!open) return;
    if (e.key === "ArrowDown" || e.key === "ArrowUp") {
      e.preventDefault();
      const step = e.key === "ArrowDown" ? 1 : -1;
      setActive((a) => (a + step + suggestions.length) % suggestions.length);
    } else if (e.key === "Enter" || e.key === "Tab") {
      e.preventDefault();
      accept(suggestions[active] ?? suggestions[0]);
    } else if (e.key === "Escape") {
      e.preventDefault();
      setDismissed(typed?.start ?? null);
    }
  }

  const list = open ? (
    <div
      role="listbox"
      aria-label="Variables"
      className="absolute left-0 right-0 top-full mt-1 z-20 bg-ink-800 border border-ink-600 rounded-lg shadow-lg py-1 max-h-64 overflow-y-auto"
    >
      {suggestions.map((s, i) => (
        <div
          key={s.path + (s.call ? "()" : "")}
          role="option"
          aria-selected={i === active}
          className={clsx(
            "px-3 py-1.5 cursor-pointer",
            i === active ? "bg-ink-600" : "hover:bg-ink-700",
          )}
          // Keeps the focus in the input, which a click would move.
          onMouseDown={(e) => {
            e.preventDefault();
            accept(s);
          }}
        >
          <div className="font-mono text-sm text-white">{s.name}</div>
          {s.description && (
            <div className="text-xs text-mist-400 truncate">
              {s.description}
            </div>
          )}
        </div>
      ))}
    </div>
  ) : null;

  return {
    list,
    inputProps: {
      onKeyDown,
      onSelect: track,
      onKeyUp: track,
      onClick: track,
      onBlur: () => setCursor(null),
    },
  };
}

/** The smallest width of the variables list in px, its min-w-72. */
const LIST_WIDTH = 288;

/** The braces button inside an input, which lists the variables to insert. */
function Chevron({ open }: { open: boolean }) {
  return (
    <div className="p-1 mt-1 flex-none text-mist-400">
      <ChevronRightIcon
        className={clsx("h-4 w-4 transition-transform", open && "rotate-90")}
      />
    </div>
  );
}

export function VariablesPicker({
  info,
  multiline,
  onInsert,
}: {
  info: VariablesInfo;
  /** Puts the button in the top corner of a textarea instead of centering it. */
  multiline: boolean;
  onInsert: (placeholder: string) => void;
}) {
  const [open, setOpen] = useState(false);
  // Opens the list to the left when the input is too close to the right edge for it.
  const [alignRight, setAlignRight] = useState(false);
  const [search, setSearch] = useState("");
  const [expanded, setExpanded] = useState<Set<string>>(new Set());
  const [functionsOpen, setFunctionsOpen] = useState(false);
  const trigger = useRef<HTMLButtonElement>(null);

  function setPickerOpen(next: boolean) {
    if (next && trigger.current) {
      const box = (
        trigger.current.offsetParent ?? trigger.current
      ).getBoundingClientRect();
      setAlignRight(box.left + LIST_WIDTH > window.innerWidth - 16);
    }
    setOpen(next);
  }

  function insert(text: string) {
    onInsert(text);
    setOpen(false);
    setSearch("");
  }

  function toggle(path: string, show = !expanded.has(path)) {
    setExpanded((e) => {
      const next = new Set(e);
      if (show) next.add(path);
      else next.delete(path);
      return next;
    });
  }

  const query = search.trim().toLowerCase();

  /**
   * The rows of variables and their fields. Fields of a list are read from
   * each item with map, since the list itself has no fields.
   */
  function rows(
    vars: VariableWire[],
    prefix: string,
    depth: number,
    list: string | null,
  ): ReactNode[] {
    return vars.flatMap((v) => {
      const path = prefix ? `${prefix}.${v.name}` : v.name;
      const placeholder = list
        ? `map(${list}, .${path.slice(list.length + 1)})`
        : path;
      const matches =
        !query ||
        path.toLowerCase().includes(query) ||
        v.description.toLowerCase().includes(query);
      const children = v.fields?.length
        ? rows(v.fields, path, depth + 1, v.type === "list" ? path : list)
        : [];
      if (!matches && !children.length) return [];

      const show = expanded.has(path) || (!!query && children.length > 0);
      // An object is opened instead of inserted, since what it's sent as isn't clear from its name.
      const group = v.type === "object" && children.length > 0;
      const label = (
        <>
          <div className="font-mono text-sm text-white">{v.name}</div>
          {v.description && (
            <div className="text-xs text-mist-400">{v.description}</div>
          )}
        </>
      );

      return [
        <div
          key={path}
          className="flex items-start"
          style={{ paddingLeft: `${depth * 12}px` }}
        >
          {group ? (
            <PickerOption
              aria-expanded={show}
              className="flex flex-auto items-start text-left rounded-md data-[active]:bg-ink-700 min-w-0"
              onExpand={(expand) => toggle(path, expand)}
              onClick={() => toggle(path)}
            >
              <Chevron open={show} />
              <div className="flex-auto px-2 py-1 min-w-0">{label}</div>
            </PickerOption>
          ) : (
            <>
              {children.length ? (
                <button
                  type="button"
                  aria-label={
                    show ? `Hide fields of ${path}` : `Show fields of ${path}`
                  }
                  // Arrow Right and Left on the variable open its fields from the keyboard.
                  tabIndex={-1}
                  className="rounded-md hover:bg-ink-700"
                  onClick={() => toggle(path)}
                >
                  <Chevron open={show} />
                </button>
              ) : (
                <div className="w-6 flex-none" />
              )}
              <PickerOption
                title={`{${placeholder}}`}
                className="flex-auto text-left px-2 py-1 rounded-md data-[active]:bg-ink-700 min-w-0"
                onExpand={
                  children.length ? (expand) => toggle(path, expand) : undefined
                }
                onClick={() => insert(`{${placeholder}}`)}
              >
                {label}
              </PickerOption>
            </>
          )}
        </div>,
        ...(show ? children : []),
      ];
    });
  }

  const functions = info.functions.filter(
    (f) =>
      !query ||
      f.name.includes(query) ||
      f.description.toLowerCase().includes(query),
  );
  const showFunctions = functionsOpen || (!!query && functions.length > 0);

  return (
    <Picker
      open={open}
      onOpenChange={setPickerOpen}
      resetKey={search}
      // The list opens under the whole input, so it's positioned by the input's box.
      className="contents"
    >
      <button
        ref={trigger}
        type="button"
        {...pickerTriggerProps}
        aria-label="Insert variable"
        title="Insert variable"
        aria-expanded={open}
        className={clsx(
          "absolute right-1.5 h-7 w-7 flex items-center justify-center rounded-md cursor-pointer hover:text-white hover:bg-ink-700",
          multiline ? "top-1.5" : "top-1/2 -translate-y-1/2",
          open ? "text-white bg-ink-700" : "text-mist-400",
        )}
        onClick={() => setPickerOpen(!open)}
      >
        <Braces className="h-4 w-4" />
      </button>
      {open && (
        <div
          className={clsx(
            "absolute top-full mt-1 z-30 w-full min-w-72 max-w-[calc(100vw-2rem)] bg-ink-800 border border-ink-600 rounded-lg shadow-lg",
            alignRight ? "right-0" : "left-0",
          )}
        >
          <div className="p-2 border-b border-ink-600">
            <input
              type="text"
              aria-label="Search variables"
              placeholder="Search variables"
              className="bg-ink-900 px-3 py-1.5 rounded-md w-full text-white text-sm focus:outline-none"
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              // biome-ignore lint/a11y/noAutofocus: the picker opens to search it
              autoFocus
            />
          </div>
          <div className="max-h-[40vh] md:max-h-80 overflow-y-auto p-1">
            {rows(info.variables, "", 0, null)}
            {functions.length > 0 && (
              <>
                <PickerOption
                  aria-expanded={showFunctions}
                  className="flex w-full items-center mt-1 pt-1 border-t border-ink-700 text-left rounded-md data-[active]:bg-ink-700"
                  onExpand={setFunctionsOpen}
                  onClick={() => setFunctionsOpen(!functionsOpen)}
                >
                  <Chevron open={showFunctions} />
                  <span className="px-2 py-1 text-sm text-mist-400">
                    Functions
                  </span>
                </PickerOption>
                {showFunctions &&
                  functions.map((f) => (
                    <PickerOption
                      key={f.name}
                      className="block w-full text-left px-2 py-1 pl-8 rounded-md data-[active]:bg-ink-700"
                      onClick={() => insert(`{${f.signature}}`)}
                    >
                      <div className="font-mono text-sm text-white">
                        {f.signature}
                      </div>
                      <div className="text-xs text-mist-400">
                        {f.description}
                      </div>
                    </PickerOption>
                  ))}
              </>
            )}
          </div>
          <div className="px-3 py-2 border-t border-ink-600 text-xs text-mist-400">
            Type <span className="font-mono">{"\\{"}</span> for a brace that
            isn't a variable.
          </div>
        </div>
      )}
    </Picker>
  );
}
