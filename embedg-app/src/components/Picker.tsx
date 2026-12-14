import {
  type ButtonHTMLAttributes,
  createContext,
  type KeyboardEvent,
  type ReactNode,
  useCallback,
  useContext,
  useEffect,
  useId,
  useRef,
  useState,
  useSyncExternalStore,
} from "react";

/**
 * The shared shell of every dropdown picker: it closes the dropdown on a click outside of it and
 * gives all of them the same keyboard controls.
 *
 * - Arrow Down or Up on the closed picker opens it.
 * - Arrow Down and Up move the highlight, Home and End jump to the first and last option.
 * - Enter, or Space outside of a search input, picks the highlighted option, the same as a click.
 * - Arrow Right and Left show or hide the options under the highlighted one, where it has any.
 * - Typing a letter outside of a search input jumps to the next option that starts with it.
 * - Escape closes the dropdown and Tab moves on and closes it, where it has a list.
 *
 * Options are marked with `PickerOption`, or `PickerItem` for options that aren't buttons. Picking
 * one clicks it, so options keep their own click handlers and the mouse and the keyboard can't do
 * different things.
 */

/**
 * The highlight is kept outside of React state, so moving it only re-renders the two options it
 * moves between, not the whole list.
 */
function createPickerState() {
  let active: string | null = null;
  const listeners = new Map<string, Set<() => void>>();

  function notify(id: string | null) {
    if (!id) return;
    for (const listener of listeners.get(id) ?? []) listener();
  }

  return {
    /** What Arrow Right and Left call, by option. */
    expanders: new Map<string, (expand: boolean) => void>(),
    active: () => active,
    setActive(id: string | null) {
      if (id === active) return;
      const previous = active;
      active = id;
      notify(previous);
      notify(id);
    },
    subscribe(id: string, listener: () => void) {
      const set = listeners.get(id) ?? new Set<() => void>();
      listeners.set(id, set);
      set.add(listener);
      return () => {
        set.delete(listener);
        if (!set.size) listeners.delete(id);
      };
    },
  };
}

const PickerContext = createContext<ReturnType<
  typeof createPickerState
> | null>(null);

const OPTION = "data-picker-option";
const TRIGGER = "data-picker-trigger";

interface Props {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  /** The highlight goes back to the first option when this changes, like the search text. */
  resetKey?: unknown;
  className?: string;
  children: ReactNode;
}

export default function Picker({
  open,
  onOpenChange,
  resetKey,
  className,
  children,
}: Props) {
  const ref = useRef<HTMLDivElement>(null);
  const [state] = useState(createPickerState);
  const typeahead = useRef({ text: "", at: 0 });
  // Whether the search has changed since opening, after which the best match goes first.
  const searched = useRef(false);
  // A click outside or Tab already moves the focus where the user wants it.
  const restoreFocus = useRef(true);

  // Read when a click lands, so callers don't have to memoize it.
  const onOpenChangeRef = useRef(onOpenChange);
  onOpenChangeRef.current = onOpenChange;

  useEffect(() => {
    if (!open) return;
    function onMouseDown(e: MouseEvent) {
      if (ref.current && !ref.current.contains(e.target as Node)) {
        restoreFocus.current = false;
        onOpenChangeRef.current(false);
      }
    }
    document.addEventListener("mousedown", onMouseDown);
    return () => document.removeEventListener("mousedown", onMouseDown);
  }, [open]);

  /** The options the highlight can land on, in the order they are shown. */
  function options() {
    if (!ref.current) return [];
    return Array.from(
      ref.current.querySelectorAll<HTMLElement>(
        `[${OPTION}]:not([data-picker-skip])`,
      ),
    );
  }

  function optionId(el: HTMLElement | undefined) {
    return el?.getAttribute(OPTION) ?? null;
  }

  function activeIndex(all: HTMLElement[]) {
    const active = state.active();
    return all.findIndex((el) => optionId(el) === active);
  }

  function highlight(el: HTMLElement | undefined, scroll = false) {
    state.setActive(optionId(el));
    if (scroll) el?.scrollIntoView?.({ block: "nearest" });
  }

  /** The picked option, like a native select, or else the first one, the best match of a search. */
  function startOption(all: HTMLElement[]) {
    const selected = searched.current
      ? undefined
      : all.find((el) => el.hasAttribute("data-picker-selected"));
    return selected ?? all[0];
  }

  // Choosing an option closes most pickers and some hide their search input when they do, which
  // drops the focus. It goes back to the button that opens the picker.
  function focusTrigger() {
    const focused = document.activeElement;
    if (
      focused &&
      focused !== document.body &&
      !ref.current?.contains(focused)
    ) {
      return;
    }
    ref.current?.querySelector<HTMLElement>(`[${TRIGGER}]`)?.focus();
  }

  const wasOpen = useRef(false);
  useEffect(() => {
    const opened = open && !wasOpen.current;
    const closed = !open && wasOpen.current;
    wasOpen.current = open;
    if (!open) {
      state.setActive(null);
      if (closed && restoreFocus.current) setTimeout(focusTrigger, 0);
      return;
    }
    if (opened) restoreFocus.current = true;
    // Runs again while open only when the search changes.
    searched.current = !opened;
    highlight(startOption(options()), true);
  }, [open, resetKey]);

  // Options can come and go while the dropdown is open, like when the list loads or a forum's
  // posts are hidden. The highlight stays on its option while that is still there.
  useEffect(() => {
    if (!open) return;
    const all = options();
    if (activeIndex(all) < 0) highlight(startOption(all));
  });

  function move(
    e: KeyboardEvent,
    to: (index: number, count: number) => number,
  ) {
    const all = options();
    // Leaves the keys to what is inside, like the color picker, when there is no list.
    if (!all.length) return;
    e.preventDefault();
    highlight(all[to(activeIndex(all), all.length)], true);
  }

  function jumpToText(char: string) {
    const now = Date.now();
    const typed = typeahead.current;
    typed.text = now - typed.at > 700 ? char : typed.text + char;
    typed.at = now;

    // Pressing the same letter again cycles through the options that start with it.
    const repeated = [...typed.text].every((c) => c === char);
    const search = repeated ? char : typed.text;

    const all = options();
    const start = activeIndex(all);
    // A single letter looks past the highlighted option, a word can match it.
    const offset = search.length === 1 ? 1 : 0;
    for (let i = 0; i < all.length; i++) {
      const el = all[(start + offset + i + all.length) % all.length];
      // The label, where the text has more, like "Add Button" in the Add Component menu.
      const text = (el.getAttribute("aria-label") ?? el.textContent ?? "")
        .trim()
        .toLowerCase();
      if (text.startsWith(search)) {
        highlight(el, true);
        return;
      }
    }
  }

  function onKeyDown(e: KeyboardEvent<HTMLDivElement>) {
    if (e.defaultPrevented || e.nativeEvent.isComposing) return;

    if (!open) {
      if (e.key === "ArrowDown" || e.key === "ArrowUp") {
        e.preventDefault();
        onOpenChange(true);
      }
      return;
    }

    const target = e.target as HTMLElement;
    // Keys that edit text stay with a search input.
    const inInput =
      target instanceof HTMLInputElement ||
      target instanceof HTMLTextAreaElement ||
      target.isContentEditable;

    switch (e.key) {
      case "ArrowDown":
        move(e, (i, n) => (i < 0 ? 0 : (i + 1) % n));
        return;
      case "ArrowUp":
        move(e, (i, n) => (i < 0 ? n - 1 : (i - 1 + n) % n));
        return;
      case "Home":
      case "End":
        if (inInput) return;
        move(e, (_, n) => (e.key === "Home" ? 0 : n - 1));
        return;
      case "ArrowRight":
      case "ArrowLeft": {
        const id = state.active();
        const expand = id ? state.expanders.get(id) : undefined;
        if (!expand) return;
        e.preventDefault();
        expand(e.key === "ArrowRight");
        return;
      }
      case "Enter":
      case " ": {
        if (e.key === " " && inInput) return;
        const all = options();
        const el = all[activeIndex(all)];
        if (!el) return;
        e.preventDefault();
        el.click();
        return;
      }
      case "Escape":
        // A modal around the picker would close as well otherwise.
        e.preventDefault();
        e.stopPropagation();
        onOpenChange(false);
        return;
      case "Tab":
        // What's inside a picker without a list, like the color picker, is reached with Tab.
        if (!options().length) return;
        restoreFocus.current = false;
        onOpenChange(false);
        return;
    }

    if (
      !inInput &&
      e.key.length === 1 &&
      !e.ctrlKey &&
      !e.metaKey &&
      !e.altKey
    ) {
      jumpToText(e.key.toLowerCase());
    }
  }

  return (
    <PickerContext.Provider value={state}>
      {/* The keys bubble up here from the trigger, the search input and the options. */}
      <div ref={ref} className={className} onKeyDown={onKeyDown}>
        {children}
      </div>
    </PickerContext.Provider>
  );
}

interface OptionOptions {
  /**
   * Shown as unavailable and skipped by the keyboard, unless it has options under it to show
   * with Arrow Right.
   */
  disabled?: boolean;
  /** The current value. The dropdown opens with it highlighted. */
  selected?: boolean;
  /** Arrow Right and Left call this to show or hide the options under it. */
  onExpand?: (expand: boolean) => void;
}

function usePickerOption({ disabled, selected, onExpand }: OptionOptions) {
  const state = useContext(PickerContext);
  if (!state) throw new Error("A picker option is used outside of a Picker");

  const id = useId();

  const onExpandRef = useRef(onExpand);
  onExpandRef.current = onExpand;
  const expandable = !!onExpand;
  useEffect(() => {
    if (!expandable) return;
    state.expanders.set(id, (expand) => onExpandRef.current?.(expand));
    return () => {
      state.expanders.delete(id);
    };
  }, [state, id, expandable]);

  const subscribe = useCallback(
    (listener: () => void) => state.subscribe(id, listener),
    [state, id],
  );
  const active = useSyncExternalStore(subscribe, () => state.active() === id);
  const navigable = !disabled || expandable;

  return {
    [OPTION]: id,
    "data-picker-skip": navigable ? undefined : "",
    "data-picker-selected": selected ? "" : undefined,
    // Styled with data-[active]: so the mouse and the keyboard share one highlight.
    "data-active": active ? "" : undefined,
    "aria-disabled": disabled,
    // Options are reached with the arrows, not with Tab.
    tabIndex: -1,
    onMouseMove: navigable && !active ? () => state.setActive(id) : undefined,
  };
}

/** Props for the button that opens a `Picker`, which gets the focus back when it closes. */
export const pickerTriggerProps = { [TRIGGER]: "" };

type PickerOptionProps = OptionOptions &
  Omit<ButtonHTMLAttributes<HTMLButtonElement>, "disabled" | "type">;

/** A button option of a `Picker`. */
export function PickerOption({
  disabled,
  selected,
  onExpand,
  children,
  ...props
}: PickerOptionProps) {
  const optionProps = usePickerOption({ disabled, selected, onExpand });
  return (
    // Not disabled: a disabled button swallows the hover a tooltip on it needs.
    <button type="button" {...props} {...optionProps}>
      {children}
    </button>
  );
}

/**
 * An option of a `Picker` that isn't a button, like a link. It gets the option props to spread on
 * whatever it renders.
 */
export function PickerItem({
  children,
  ...options
}: OptionOptions & {
  children: (props: ReturnType<typeof usePickerOption>) => ReactNode;
}) {
  return <>{children(usePickerOption(options))}</>;
}
