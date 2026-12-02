import { useEffect, useSyncExternalStore } from "react";
import { type Theme, useSettingsStore } from "../state/settings";

export type ResolvedTheme = Exclude<Theme, "system">;

const themes: ResolvedTheme[] = ["light", "ash", "dark", "onyx"];

// The browser's top bar on mobile, the same as ink-900. index.html sets it before the app loads.
const barColors: Record<ResolvedTheme, string> = {
  light: "#ebedef",
  ash: "#1e1f22",
  dark: "#0c0c0f",
  onyx: "#000000",
};

const darkQuery = "(prefers-color-scheme: dark)";

function subscribeSystemTheme(onChange: () => void) {
  const media = window.matchMedia?.(darkQuery);
  media?.addEventListener("change", onChange);
  return () => media?.removeEventListener("change", onChange);
}

function systemPrefersLight() {
  return window.matchMedia?.(darkQuery).matches === false;
}

/** Whether a theme is one of the light ones, which the browser draws its own controls for. */
export function isLightTheme(theme: ResolvedTheme) {
  return theme === "light";
}

/**
 * The theme actually shown, with "system" resolved to Light or Dark like Discord's
 * "Sync with computer". An unknown stored value falls back to Ash.
 */
export function useResolvedTheme(): ResolvedTheme {
  const theme = useSettingsStore((s) => s.theme);
  const prefersLight = useSyncExternalStore(
    subscribeSystemTheme,
    systemPrefersLight,
  );
  if (theme === "system") return prefersLight ? "light" : "dark";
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
    root.style.colorScheme = isLightTheme(resolved) ? "light" : "dark";
    document
      .querySelector('meta[name="theme-color"]')
      ?.setAttribute("content", barColors[resolved]);
  }, [resolved]);
}
