import { matchPath } from "react-router-dom";

const appName = "Embed Generator";

/** The title shown when a path has no entry below, same as the built index.html. */
export const defaultTitle = appName;

// Pages that have their own HTML from pages.ts keep the title it's served
// with, because search engines index the title after the app has run. That
// includes /editor/new, which a first visit to /editor opens. pages.ts can't be
// imported here, it's part of the Vite config's project, so pages.test.ts
// checks these match.
export const servedTitles: [path: string, title: string][] = [
  ["/editor", "Discord Embed Builder | Embed Generator"],
  ["/scheduled", "Schedule Messages in a Discord Server | Embed Generator"],
  ["/tools", "Free Discord Tools | Embed Generator"],
  ["/tools/colored-text", "Discord Colored Text Generator | Embed Generator"],
  ["/tools/embed-links", "Discord Embed Link Generator | Embed Generator"],
  ["/tools/timestamps", "Discord Timestamp Generator | Embed Generator"],
  ["/tools/snowflake", "Discord Snowflake Decoder | Embed Generator"],
  ["/tools/webhook-info", "Discord Webhook Info Lookup | Embed Generator"],
];

// Served as shared.html for every /editor/share/<id>.
export const sharedTitle = "Shared Message | Embed Generator";

const names: [path: string, name: string][] = [
  ["/editor/json", "JSON Code"],
  ["/editor/assistant", "AI Assistant"],
  ["/editor/share", "Share Message"],
  ["/editor/settings", "Message Settings"],
  ["/messages", "Saved Messages"],
  ["/commands", "Commands"],
  ["/forms", "Forms"],
  ["/sticky", "Sticky Messages"],
  ["/events", "Event Triggers"],
  ["/premium", "Premium"],
  ["/settings", "Server Settings"],
  ["/app-settings", "App Settings"],
];

// Route patterns matched against the path without the base url, the routes
// below them included and longest first, so /editor/json gets its own title
// while the other /editor/* routes get the editor's.
const titles = [
  ...servedTitles,
  ["/editor/share/:sharedMessageId", sharedTitle],
  ...names.map(([path, name]) => [path, `${name} | ${appName}`]),
].sort((a, b) => b[0].length - a[0].length);

/** The document title for a path inside the app, like `/tools/snowflake`. */
export function getPageTitle(pathname: string): string {
  const entry = titles.find(([path]) =>
    matchPath({ path, end: false }, pathname),
  );
  return entry?.[1] ?? defaultTitle;
}
