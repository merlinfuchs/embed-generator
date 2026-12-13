import {
  type ButtonHTMLAttributes,
  createContext,
  type KeyboardEvent,
  type ReactNode,
  useContext,
  useEffect,
  useId,
  useRef,
  useState,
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
 * - Escape closes the dropdown and Tab moves on and closes it.
 *
 * Options are marked with `usePickerOption` or `PickerOption`. Picking one clicks it, so options
 * keep their own click handlers and the mouse and the keyboard can't do different things.
 */

interface OptionHandlers {
  onExpand?: (expand: boolean) => void;
}

interface PickerContextValue {
  active: string | null;
  setActive: (id: string, scroll?: boolean) => void;
  register: (id: string, handlers: OptionHandlers) => () => void;
}

const PickerContext = createContext<PickerContextValue | null>(null);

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
  const [active, setActiveState] = useState<string | null>(null);
  // Set right away, so effects that run in the same commit see each other's changes.
  const activeRef = useRef<string | null>(null);
  const scrollNext = useRef(false);
  const handlers = useRef(new Map<string, OptionHandlers>());
  const typeahead = useRef({ text: "", at: 0 });

  // Read when a click lands, so callers don't have to memoize it.
  const onOpenChangeRef = useRef(onOpenChange);
  onOpenChangeRef.current = onOpenChange;

  useEffect(() => {
    if (!open) return;
    function onMouseDown(e: MouseEvent) {
      if (ref.current && !ref.current.contains(e.target as Node)) {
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

  function setActive(id: string | null, scroll = false) {
    scrollNext.current = scroll;
    activeRef.current = id;
    setActiveState(id);
  }

  // Opening starts at the picked option, like a native select, or else the first one. A new
  // search starts at the best match, which is the first one.
  const resetRef = useRef<unknown>(resetKey);
  useEffect(() => {
    if (!open) {
      setActive(null);
      return;
    }
    const all = options();
    const searched = resetRef.current !== resetKey;
    resetRef.current = resetKey;
    const selected = searched
      ? undefined
      : all.find((el) => el.hasAttribute("data-picker-selected"));
    setActive(optionId(selected ?? all[0]), true);
  }, [open, resetKey]);

  // Options can come and go while the dropdown is open, like when the list loads or a forum's
  // posts are hidden. The highlight stays on its option while that is still there.
  useEffect(() => {
    if (!open) return;
    const all = options();
    const current = activeRef.current;
    if (current && all.some((el) => optionId(el) === current)) return;
    const first = optionId(all[0]);
    if (first !== current) setActive(first);
  });

  useEffect(() => {
    if (!scrollNext.current || !active || !ref.current) return;
    scrollNext.current = false;
    ref.current
      .querySelector<HTMLElement>(`[${OPTION}="${CSS.escape(active)}"]`)
      ?.scrollIntoView?.({ block: "nearest" });
  }, [active]);

  function move(
    e: KeyboardEvent,
    to: (index: number, count: number) => number,
  ) {
    const all = options();
    // Leaves the keys to what is inside, like the color picker, when there is no list.
    if (!all.length) return;
    e.preventDefault();
    const index = all.findIndex((el) => optionId(el) === active);
    setActive(optionId(all[to(index, all.length)]), true);
  }

  function activeElement() {
    return options().find((el) => optionId(el) === active);
  }

  function close() {
    onOpenChange(false);
    // The search input of some pickers hides when they close, which would drop the focus.
    setTimeout(() => {
      const trigger = ref.current?.querySelector<HTMLElement>(`[${TRIGGER}]`);
      if (
        trigger &&
        (!document.activeElement ||
          document.activeElement === document.body ||
          ref.current?.contains(document.activeElement))
      ) {
        trigger.focus();
      }
    }, 0);
  }

  function jumpToText(char: string) {
    const now = Date.now();
    const state = typeahead.current;
    state.text = now - state.at > 700 ? char : state.text + char;
    state.at = now;

    // Pressing the same letter again cycles through the options that start with it.
    const repeated = [...state.text].every((c) => c === char);
    const search = repeated ? char : state.text;

    const all = options();
    const start = all.findIndex((el) => optionId(el) === active);
    // A single letter looks past the highlighted option, a word can match it.
    const offset = search.length === 1 ? 1 : 0;
    for (let i = 0; i < all.length; i++) {
      const el = all[(start + offset + i + all.length) % all.length];
      const text = el.textContent?.trim().toLowerCase() ?? "";
      if (text.startsWith(search)) {
        setActive(optionId(el), true);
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
        const onExpand = active ? handlers.current.get(active)?.onExpand : null;
        if (!onExpand) return;
        e.preventDefault();
        onExpand(e.key === "ArrowRight");
        return;
      }
      case "Enter":
      case " ": {
        if (e.key === " " && inInput) return;
        const el = activeElement();
        if (!el) return;
        e.preventDefault();
        el.click();
        return;
      }
      case "Escape":
        // A modal around the picker would close as well otherwise.
        e.preventDefault();
        e.stopPropagation();
        close();
        return;
      case "Tab":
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

  const context: PickerContextValue = {
    active,
    setActive,
    register(id, h) {
      handlers.current.set(id, h);
      return () => {
        handlers.current.delete(id);
      };
    },
  };

  return (
    <PickerContext.Provider value={context}>
      {/* The keys bubble up here from the trigger, the search input and the options. */}
      <div ref={ref} className={className} onKeyDown={onKeyDown}>
        {children}
      </div>
    </PickerContext.Provider>
  );
}

interface OptionOptions {
  /** Shown as unavailable and skipped by the keyboard. */
  disabled?: boolean;
  /**
   * Whether the keyboard can land on it, which is when it isn't disabled by default. A disabled
   * option can still be a folder for the options under it.
   */
  navigable?: boolean;
  /** The current value. The dropdown opens with it highlighted. */
  selected?: boolean;
  /** Arrow Right and Left call this to show or hide the options under it. */
  onExpand?: (expand: boolean) => void;
}

/** Props to spread on an option of a `Picker`, for options that aren't plain buttons. */
export function usePickerOption({
  disabled,
  navigable = !disabled,
  selected,
  onExpand,
}: OptionOptions = {}) {
  const ctx = useContext(PickerContext);
  if (!ctx) throw new Error("usePickerOption is used outside of a Picker");

  const id = useId();

  const onExpandRef = useRef(onExpand);
  onExpandRef.current = onExpand;
  const expandable = !!onExpand;
  useEffect(
    () =>
      ctx.register(id, {
        onExpand: expandable ? (e) => onExpandRef.current?.(e) : undefined,
      }),
    [id, expandable],
  );

  const active = ctx.active === id;

  return {
    [OPTION]: id,
    "data-picker-skip": navigable ? undefined : "",
    "data-picker-selected": selected ? "" : undefined,
    // Styled with data-[active]: so the mouse and the keyboard share one highlight.
    "data-active": active ? "" : undefined,
    "aria-disabled": disabled,
    onMouseMove: navigable && !active ? () => ctx.setActive(id) : undefined,
  };
}

/** Props for the button that opens a `Picker`, which gets the focus back when it closes. */
export const pickerTriggerProps = { [TRIGGER]: "" };

type PickerOptionProps = OptionOptions &
  Omit<ButtonHTMLAttributes<HTMLButtonElement>, "disabled" | "type">;

/** A button option of a `Picker`. */
export function PickerOption({
  disabled,
  navigable,
  selected,
  onExpand,
  children,
  ...props
}: PickerOptionProps) {
  const optionProps = usePickerOption({
    disabled,
    navigable,
    selected,
    onExpand,
  });
  return (
    // Not disabled: a disabled button swallows the hover a tooltip on it needs.
    <button type="button" tabIndex={-1} {...props} {...optionProps}>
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
