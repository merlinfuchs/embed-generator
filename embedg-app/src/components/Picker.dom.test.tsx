import { act, fireEvent, render, screen } from "@testing-library/react";
import { useState } from "react";
import { afterEach, expect, test, vi } from "vitest";
import Picker, { PickerOption, pickerTriggerProps } from "./Picker";

afterEach(() => vi.useRealTimers());

const fruits = ["Apple", "Banana", "Blueberry", "Cherry", "Date"];

function Fruits({
  value = null,
  disabled = [],
  onPick = () => {},
  folder,
}: {
  value?: string | null;
  disabled?: string[];
  onPick?: (fruit: string) => void;
  folder?: { onExpand: (expand: boolean) => void };
}) {
  const [open, setOpen] = useState(false);
  return (
    <Picker open={open} onOpenChange={setOpen}>
      <button
        type="button"
        {...pickerTriggerProps}
        onClick={() => setOpen(!open)}
      >
        Pick a fruit
      </button>
      {open && (
        <div>
          {fruits.map((f) => (
            <PickerOption
              key={f}
              selected={f === value}
              disabled={disabled.includes(f)}
              onExpand={f === "Cherry" ? folder?.onExpand : undefined}
              onClick={() => {
                onPick(f);
                setOpen(false);
              }}
            >
              {f}
            </PickerOption>
          ))}
        </div>
      )}
    </Picker>
  );
}

const trigger = () => screen.getByText("Pick a fruit");
const key = (k: string, target: Element = trigger()) =>
  fireEvent.keyDown(target, { key: k });
const highlighted = () =>
  document.querySelector("[data-active]")?.textContent ?? null;

test("Arrow Down opens the picker on the first option", () => {
  render(<Fruits />);

  key("ArrowDown");

  expect(screen.getByText("Apple")).toBeInTheDocument();
  expect(highlighted()).toBe("Apple");
});

test("the picker opens on the option that is already picked", () => {
  render(<Fruits value="Cherry" />);

  key("ArrowDown");

  expect(highlighted()).toBe("Cherry");
});

test("the arrows wrap around and skip options that can't be picked", () => {
  render(<Fruits disabled={["Banana"]} />);
  key("ArrowDown");

  key("ArrowDown");
  expect(highlighted()).toBe("Blueberry");

  key("ArrowUp");
  key("ArrowUp");
  expect(highlighted()).toBe("Date");
});

test("Home and End jump to the ends of the list", () => {
  render(<Fruits />);
  key("ArrowDown");

  key("End");
  expect(highlighted()).toBe("Date");
  key("Home");
  expect(highlighted()).toBe("Apple");
});

test("Enter and Space pick the highlighted option like a click", () => {
  const onPick = vi.fn();
  render(<Fruits onPick={onPick} />);

  key("ArrowDown");
  key("ArrowDown");
  key("Enter");
  expect(onPick).toHaveBeenLastCalledWith("Banana");
  expect(screen.queryByText("Apple")).not.toBeInTheDocument();

  key("ArrowDown");
  key(" ");
  expect(onPick).toHaveBeenLastCalledWith("Apple");
});

test("typing jumps to the next option starting with the letters", () => {
  vi.useFakeTimers();
  render(<Fruits />);
  key("ArrowDown");

  key("b");
  expect(highlighted()).toBe("Banana");
  key("b");
  expect(highlighted()).toBe("Blueberry");

  // A pause starts a new search, quick letters add up to a word.
  vi.advanceTimersByTime(1000);
  key("b");
  key("a");
  expect(highlighted()).toBe("Banana");
  vi.advanceTimersByTime(1000);
  key("d");
  expect(highlighted()).toBe("Date");
});

test("the mouse moves the same highlight", () => {
  render(<Fruits />);
  key("ArrowDown");

  fireEvent.mouseMove(screen.getByText("Cherry"));
  expect(highlighted()).toBe("Cherry");
  key("ArrowDown");
  expect(highlighted()).toBe("Date");
});

test("Escape closes the picker, gives the focus back and doesn't reach a modal", () => {
  vi.useFakeTimers();
  const onDocumentEscape = vi.fn();
  const listener = (e: KeyboardEvent) => {
    if (e.key === "Escape") onDocumentEscape();
  };
  document.addEventListener("keydown", listener);
  render(<Fruits />);
  key("ArrowDown");

  key("Escape", screen.getByText("Apple"));
  act(() => {
    vi.runAllTimers();
  });

  expect(screen.queryByText("Apple")).not.toBeInTheDocument();
  expect(trigger()).toHaveFocus();
  expect(onDocumentEscape).not.toHaveBeenCalled();
  document.removeEventListener("keydown", listener);
});

test("Tab and a click outside close the picker", () => {
  render(<Fruits />);
  key("ArrowDown");
  key("Tab");
  expect(screen.queryByText("Apple")).not.toBeInTheDocument();

  key("ArrowDown");
  fireEvent.mouseDown(document.body);
  expect(screen.queryByText("Apple")).not.toBeInTheDocument();
});

test("Arrow Right and Left expand and collapse the highlighted option", () => {
  const onExpand = vi.fn();
  render(<Fruits value="Cherry" folder={{ onExpand }} />);
  key("ArrowDown");

  key("ArrowRight");
  expect(onExpand).toHaveBeenLastCalledWith(true);
  key("ArrowLeft");
  expect(onExpand).toHaveBeenLastCalledWith(false);

  // Options without anything under them leave the arrows alone.
  key("ArrowDown");
  key("ArrowRight");
  expect(onExpand).toHaveBeenCalledTimes(2);
});

test("Tab moves into a picker without a list instead of closing it", () => {
  function Popover() {
    const [open, setOpen] = useState(false);
    return (
      <Picker open={open} onOpenChange={setOpen}>
        <button
          type="button"
          {...pickerTriggerProps}
          onClick={() => setOpen(!open)}
        >
          Pick a color
        </button>
        {open && <input aria-label="Hex" />}
      </Picker>
    );
  }
  render(<Popover />);
  const button = screen.getByText("Pick a color");
  key("ArrowDown", button);
  key("Tab", button);
  expect(screen.getByLabelText("Hex")).toBeInTheDocument();
});

test("typing matches the label of an option that has one", () => {
  function Menu() {
    const [open, setOpen] = useState(false);
    return (
      <Picker open={open} onOpenChange={setOpen}>
        <button type="button" {...pickerTriggerProps}>
          Add Component
        </button>
        {open &&
          ["Button", "Section"].map((label) => (
            <PickerOption key={label} aria-label={label}>
              Add {label}
            </PickerOption>
          ))}
      </Picker>
    );
  }
  render(<Menu />);
  const button = screen.getByText("Add Component");
  key("ArrowDown", button);
  key("s", button);
  expect(highlighted()).toBe("Add Section");
});
