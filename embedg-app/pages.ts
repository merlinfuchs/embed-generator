import type { Plugin } from "vite";

/**
 * App pages that people search for get their own HTML file with a title, description and a short
 * paragraph, so crawlers see more than an empty shell. Everything else is served the default
 * index.html, which is noindex: settings, saved messages and the like mean nothing to a visitor
 * from a search engine.
 *
 * The files are written to dist/pages and Caddy serves /app/<path> from pages/<path>.html, and
 * every shared message from pages/shared.html. The embedded server doesn't look for them,
 * self-hosted instances don't care about search.
 */

const ORIGIN = "https://message.style";
// azure-400 in the site's tailwind.config.js, the site's primary color.
const ACCENT_COLOR = 0x5a7dff;
// Discord's media proxy caches images by URL: bump the version whenever og.png is regenerated, here,
// in index.html and in the site's docusaurus.config.ts.
const OG_IMAGE = `${ORIGIN}/img/og.png?v=2`;
// Discord drops component embeds over 3,000 bytes, escape sequences counted at full length.
const COMPONENT_EMBED_MAX_BYTES = 3000;

interface Page {
  file: string;
  // The URL of an indexable page. Pages without one are noindex.
  path?: string;
  title: string;
  description: string;
  heading: string;
  text: string;
  // A link under the text, for a page on the site that explains the feature.
  link?: { label: string; href: string };
  // The Discord link preview, see componentEmbedScript.
  preview?: Preview;
}

interface Preview {
  byline: string;
  // Label of the button that opens the page.
  open: string;
  docs: string;
}

const toolPreview: Preview = {
  byline: "Embed Generator · Tools",
  open: "Open tool",
  docs: `${ORIGIN}/docs/tools`,
};

export const pages: Page[] = [
  {
    file: "editor",
    path: "/editor",
    title: "Discord Embed Builder | Embed Generator",
    description:
      "Build Discord embeds, buttons and select menus in a visual editor with a live preview, then send them through a webhook or bot. Free, no account needed.",
    heading: "Discord Embed Builder",
    preview: {
      byline: "Embed Generator",
      open: "Open Editor",
      docs: `${ORIGIN}/docs`,
    },
    text: "Write the message, add embeds with a title, description, fields, images and a color, and watch the preview update as you type. Paste a webhook URL to send it, or log in with Discord to send it through the bot with buttons and select menus that hand out roles or reply.",
  },
  {
    file: "scheduled",
    path: "/scheduled",
    title: "Schedule Messages in a Discord Server | Embed Generator",
    description:
      "Schedule a message in your Discord server with the free Embed Generator bot. Send once, on up to 100 dates, or on repeat. 5 schedules free per server.",
    heading: "Schedule Messages in a Discord Server",
    preview: {
      byline: "Embed Generator",
      open: "Schedule a message",
      docs: `${ORIGIN}/docs/guides/scheduled-messages`,
    },
    text: "You can schedule messages in a Discord server with a bot. Embed Generator is a free one, used in 280,000+ servers. Pick a saved message, a channel and a time, and the bot posts it once, on up to 100 dates, or on repeat as often as every minute. 5 scheduled messages per server are free, one of them repeating. Premium allows 25, all of them repeating. It posts to server channels, not DMs.",
    link: {
      label: "How scheduled messages work",
      href: `${ORIGIN}/features/scheduled-messages`,
    },
  },
  {
    file: "tools",
    path: "/tools",
    title: "Free Discord Tools | Embed Generator",
    description:
      "Free Discord tools: a colored text generator, a timestamp generator, embed links that unfurl into rich previews, a snowflake decoder and a webhook info lookup. No account needed.",
    heading: "Free Discord Tools",
    preview: {
      byline: "Embed Generator · Tools",
      open: "All tools",
      docs: `${ORIGIN}/docs/tools`,
    },
    text: "Besides the message editor, Embed Generator has a few small tools: a colored text generator for ANSI code blocks, a timestamp generator for times that show in everyone's own timezone, embed links that turn into a rich preview when posted, a decoder that shows when a Discord ID was created, and a lookup that shows who created a webhook.",
  },
  {
    file: "tools/colored-text",
    path: "/tools/colored-text",
    title: "Discord Colored Text Generator | Embed Generator",
    description:
      "Make colored text for Discord: pick text and background colors per word, add bold, italic, underline or strikethrough, then copy the ANSI code block into any message.",
    heading: "Discord Colored Text Generator",
    preview: toolPreview,
    text: "Discord renders ANSI color codes inside code blocks. Type your text, pick foreground and background colors for each part, and copy the code block into any Discord message.",
  },
  {
    file: "tools/embed-links",
    path: "/tools/embed-links",
    title: "Discord Embed Link Generator | Embed Generator",
    description:
      "Turn a title, description, image and color into a link that unfurls into a rich embed in Discord, without a webhook or bot.",
    heading: "Discord Embed Link Generator",
    preview: toolPreview,
    text: "An embed link is a URL that Discord shows as an embed when it's posted. Set a title, description, image and color, or a Components V2 layout, and share the link anywhere in Discord, no webhook or bot required.",
  },
  {
    file: "tools/timestamps",
    path: "/tools/timestamps",
    title: "Discord Timestamp Generator | Embed Generator",
    description:
      'Make Discord timestamps: pick a date, time and timezone, then copy the code for any format, including relative times like "in 3 hours".',
    heading: "Discord Timestamp Generator",
    preview: toolPreview,
    text: "A Discord timestamp shows the same moment in every reader's own timezone and language. Pick a date, time and timezone, and copy the format you want into any Discord message.",
  },
  {
    file: "tools/snowflake",
    path: "/tools/snowflake",
    title: "Discord Snowflake Decoder | Embed Generator",
    description:
      "Paste a Discord ID to see when the user, server, channel or message was created, or turn a date into an ID. Works in your browser, no account needed.",
    heading: "Discord Snowflake Decoder",
    preview: toolPreview,
    text: "Every Discord ID holds the moment it was created. Paste a user, server, channel, role or message ID to see its creation date, or pick a date to get the first ID from that time.",
  },
  {
    file: "tools/webhook-info",
    path: "/tools/webhook-info",
    title: "Discord Webhook Info Lookup | Embed Generator",
    description:
      "Paste a Discord webhook URL to see the webhook's name, avatar, server and who created it.",
    heading: "Discord Webhook Info",
    preview: toolPreview,
    text: "Found an old webhook URL and don't remember what it's for? Paste it here to see the webhook's name, avatar and who created it.",
  },
  {
    // Every /editor/share/<id>. Shares expire after a week, so they aren't worth indexing.
    file: "shared",
    title: "Shared Message | Embed Generator",
    description:
      "A Discord message shared from Embed Generator. Open it to view and edit it in the editor.",
    heading: "Shared Message",
    text: "Someone shared a Discord message built with Embed Generator. It opens in the editor, where you can change it and send it through a webhook or bot.",
  },
];

function escapeHtml(text: string): string {
  return text
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

const META_START = "<!-- page-meta -->";
const META_END = "<!-- /page-meta -->";
const ROOT = '<div id="root"></div>';

// Text Display content is Discord markdown. Page text is plain text.
function escapeMarkdown(text: string): string {
  return text.replace(/[\\*_~`|[\]<>]/g, "\\$&").replace(/^[#>-]/, "\\$&");
}

/**
 * The Components V2 layout Discord shows instead of the Open Graph card when the link is posted:
 * https://discord.com/developers/docs/link-previews/component-embeds
 * Kept in line with the site's, see embedg-site/plugins/component-embeds.ts.
 */
export function componentEmbedScript(
  page: Page,
  preview: Preview,
  url: string,
): string {
  const embed = {
    component: {
      type: 17,
      accent_color: ACCENT_COLOR,
      components: [
        { type: 10, content: `-# ${preview.byline}` },
        {
          type: 10,
          content: `## [${escapeMarkdown(page.heading)}](${url})\n${escapeMarkdown(page.description)}`,
        },
        { type: 12, items: [{ media: { url: OG_IMAGE } }] },
        { type: 14, divider: false, spacing: 1 },
        {
          type: 1,
          components: [
            { label: preview.open, url },
            { label: "Docs", url: preview.docs },
            { label: "Add to Discord", url: `${ORIGIN}/invite` },
          ].map((b) => ({ type: 2, style: 5, ...b })),
        },
      ],
    },
  };

  // Nothing in the payload may close the script element.
  const json = JSON.stringify(embed).replace(
    /[<>&]/g,
    (c) => `\\u${c.charCodeAt(0).toString(16).padStart(4, "0")}`,
  );
  const size = new TextEncoder().encode(json).length;
  if (size > COMPONENT_EMBED_MAX_BYTES) {
    throw new Error(
      `component embed for ${url} is ${size} bytes, Discord allows ${COMPONENT_EMBED_MAX_BYTES}`,
    );
  }
  return `<script id="discord:component-embed" type="application/json">${json}</script>`;
}

function pageMeta(page: Page): string {
  const tags = [
    `<title>${escapeHtml(page.title)}</title>`,
    `<meta name="description" content="${escapeHtml(page.description)}" />`,
    `<meta property="og:title" content="${escapeHtml(page.title)}" />`,
    `<meta property="og:description" content="${escapeHtml(page.description)}" />`,
  ];
  if (page.path) {
    const url = `${ORIGIN}/app${page.path}`;
    tags.push(
      `<link rel="canonical" href="${url}" />`,
      `<meta property="og:url" content="${url}" />`,
    );
    if (page.preview) {
      tags.push(componentEmbedScript(page, page.preview, url));
    }
  } else {
    tags.push('<meta name="robots" content="noindex" />');
  }
  return tags.join("\n    ");
}

/** Replaces the page-meta block of index.html and, if given, the content of #root. */
export function renderPage(html: string, meta: string, body?: string): string {
  const start = html.indexOf(META_START);
  const end = html.indexOf(META_END);
  if (start === -1 || end === -1 || !html.includes(ROOT)) {
    throw new Error("index.html is missing the page-meta block or #root");
  }

  const out = `${html.slice(0, start + META_START.length)}\n    ${meta}\n    ${html.slice(end)}`;
  return body === undefined
    ? out
    : out.replace(ROOT, `<div id="root">${body}</div>`);
}

export function renderPageHtml(html: string, page: Page): string {
  const link = page.link
    ? `<p><a href="${escapeHtml(page.link.href)}">${escapeHtml(page.link.label)}</a></p>`
    : "";
  return renderPage(
    html,
    pageMeta(page),
    `<main><h1>${escapeHtml(page.heading)}</h1><p>${escapeHtml(page.text)}</p>${link}</main>`,
  );
}

export function renderSitemap(): string {
  const urls = pages
    .filter((p) => p.path)
    .map((p) => `  <url><loc>${ORIGIN}/app${p.path}</loc></url>`);
  return `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${urls.join("\n")}\n</urlset>\n`;
}

export function pagesPlugin(): Plugin {
  return {
    name: "embedg-pages",
    apply: "build",
    enforce: "post",
    generateBundle(_, bundle) {
      const index = bundle["index.html"];
      if (index?.type !== "asset" || typeof index.source !== "string") {
        throw new Error("no index.html in the bundle");
      }
      const html = index.source;

      for (const page of pages) {
        this.emitFile({
          type: "asset",
          fileName: `pages/${page.file}.html`,
          source: renderPageHtml(html, page),
        });
      }
      this.emitFile({
        type: "asset",
        fileName: "sitemap.xml",
        source: renderSitemap(),
      });

      index.source = renderPage(
        html,
        [
          "<title>Embed Generator</title>",
          '<meta name="description" content="Create and send Discord messages with embeds, buttons and select menus." />',
          '<meta name="robots" content="noindex" />',
        ].join("\n    "),
      );
    },
  };
}
