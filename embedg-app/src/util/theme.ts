import { useEffect } from "react";
import { type Theme, useSettingsStore } from "../state/settings";

const themes: Theme[] = ["light", "ash", "dark", "onyx"];

// The browser's top bar on mobile, the same as the server rail. index.html sets it before the app loads.
const barColors: Record<Theme, string> = {
  light: "#f3f3f4",
  ash: "#1e1f22",
  dark: "#121214",
  onyx: "#000000",
};

/** The theme actually shown. An unknown stored value falls back to Ash. */
export function useResolvedTheme(): Theme {
  const theme = useSettingsStore((s) => s.theme);
  return themes.includes(theme) ? theme : "ash";
}

/**
 * Keeps `data-theme` on <html> in sync with the setting. index.html sets it
 * before the app loads so a light page doesn't flash dark first.
 */
export function useApplyTheme() {
  const resolved = useResolvedTheme();
  useEffect(() => {
    const root = document.documentElement;
    root.dataset.theme = resolved;
    root.style.colorScheme = resolved === "light" ? "light" : "dark";
    document
      .querySelector('meta[name="theme-color"]')
      ?.setAttribute("content", barColors[resolved]);
  }, [resolved]);
}
