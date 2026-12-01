import {
  act,
  fireEvent,
  render,
  renderHook,
  screen,
} from "@testing-library/react";
import { afterEach, expect, test } from "vitest";
import SettingsGeneral from "../components/SettingsGeneral";
import { type Theme, useSettingsStore } from "../state/settings";
import { useApplyTheme, useResolvedTheme } from "./theme";

afterEach(() => {
  useSettingsStore.setState({ theme: "ash" });
  delete document.documentElement.dataset.theme;
  document.documentElement.style.colorScheme = "";
});

function setTheme(theme: Theme) {
  act(() => useSettingsStore.setState({ theme }));
}

test("Ash is the default theme", () => {
  expect(useSettingsStore.getInitialState().theme).toBe("ash");
});

test("each theme is applied to the page", () => {
  renderHook(() => useApplyTheme());
  const root = document.documentElement;

  for (const theme of ["light", "ash", "dark", "onyx"] as const) {
    setTheme(theme);
    expect(root.dataset.theme).toBe(theme);
    expect(root.style.colorScheme).toBe(theme === "light" ? "light" : "dark");
  }
});

test("syncing with the computer picks Light or Dark", () => {
  const { result } = renderHook(() => useResolvedTheme());

  // The test environment reports a device that doesn't prefer dark.
  setTheme("system");
  expect(result.current).toBe("light");
});

test("an unknown stored theme falls back to Ash", () => {
  const { result } = renderHook(() => useResolvedTheme());

  setTheme("midnight" as Theme);
  expect(result.current).toBe("ash");
});

test("the settings page lists Discord's themes and switches between them", () => {
  render(<SettingsGeneral />);

  for (const name of ["Light", "Ash", "Dark", "Onyx", "Sync with computer"]) {
    expect(screen.getByRole("button", { name })).toBeInTheDocument();
  }
  expect(screen.getByRole("button", { name: "Ash" })).toHaveAttribute(
    "aria-pressed",
    "true",
  );

  fireEvent.click(screen.getByRole("button", { name: "Onyx" }));

  expect(useSettingsStore.getState().theme).toBe("onyx");
  expect(screen.getByRole("button", { name: "Onyx" })).toHaveAttribute(
    "aria-pressed",
    "true",
  );
});
