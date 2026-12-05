const appName = "Embed Generator";

/** The title shown when a path has no entry below, same as index.html. */
export const defaultTitle = `${appName} | Discord embeds without the hassle`;

// Matched against the path without the base url, longest prefix first, so
// /editor/assistant gets its own title while the other /editor/* routes fall
// back to the editor's.
const titles: [prefix: string, title: string][] = [
  ["/editor/new", "Templates"],
  ["/editor/json", "JSON Editor"],
  ["/editor/assistant", "AI Assistant"],
  ["/editor/share", "Share Message"],
  ["/editor/settings", "Message Settings"],
  ["/editor/open", "Message Editor"],
  ["/editor", "Message Editor"],
  ["/messages", "Saved Messages"],
  ["/commands", "Custom Commands"],
  ["/forms", "Forms"],
  ["/scheduled", "Scheduled Messages"],
  ["/tools/colored-text", "Colored Text Generator"],
  ["/tools/webhook-info", "Webhook Info"],
  ["/tools/embed-links", "Embed Links"],
  ["/tools/timestamps", "Timestamp Generator"],
  ["/tools/snowflake", "Snowflake Decoder"],
  ["/tools", "Utility Tools"],
  ["/premium", "Premium"],
  ["/settings", "Server Settings"],
  ["/app-settings", "App Settings"],
];

function matches(pathname: string, prefix: string): boolean {
  return pathname === prefix || pathname.startsWith(`${prefix}/`);
}

/** The document title for a path inside the app, like `/tools/snowflake`. */
export function getPageTitle(pathname: string): string {
  const entry = titles.find(([prefix]) => matches(pathname, prefix));
  return entry ? `${entry[1]} | ${appName}` : defaultTitle;
}
