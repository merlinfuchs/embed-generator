export function colorIntToHex(color: number) {
  return `#${color.toString(16).padStart(6, "0")}`;
}

/** undefined clears the color, null means the text isn't a color (yet). */
export function parseHexColor(text: string): number | undefined | null {
  if (!text.trim()) return undefined;
  const raw = text.trim().replace(/^#/, "");
  if (!/^[0-9a-f]{6}$/i.test(raw)) return null;
  return parseInt(raw, 16);
}
