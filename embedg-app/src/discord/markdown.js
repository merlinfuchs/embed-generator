import markdown from "simple-markdown";
import highlight from "highlight.js/lib/common";
import {
  formatTimestamp,
  isTimestampStyle,
  isValidTimestamp,
} from "../util/timestamp";
import { parseANSI } from "../util/ansi";
import { safeHref } from "../util/url";

// https://github.com/ItzDerock/discord-markdown-parser
// https://github.com/brussell98/discord-markdown

function htmlTag(tagName, content, attributes, isClosed = true, state = {}) {
  if (typeof isClosed === "object") {
    state = isClosed;
    isClosed = true;
  }

  if (!attributes) attributes = {};

  if (attributes.class && state.cssModuleNames)
    attributes.class = attributes.class
      .split(" ")
      .map((cl) => state.cssModuleNames[cl] || cl)
      .join(" ");

  let attributeString = "";
  for (const attr in attributes) {
    // Removes falsy attributes
    if (Object.hasOwn(attributes, attr) && attributes[attr])
      attributeString += ` ${markdown.sanitizeText(
        attr,
      )}="${markdown.sanitizeText(attributes[attr])}"`;
  }

  const unclosedTag = `<${tagName}${attributeString}>`;

  if (isClosed) return `${unclosedTag + content}</${tagName}>`;
  return unclosedTag;
}
markdown.htmlTag = htmlTag;

// One span per styled run of an ```ansi block, with a class per SGR code.
function ansiToHTML(content, state) {
  return parseANSI(content)
    .map(({ text, style }) => {
      const escaped = markdown.sanitizeText(text);
      const codes = [].concat(style.st ?? [], style.fg ?? [], style.bg ?? []);
      if (!codes.length) return escaped;
      const classes = codes.map((code) => `ansi-${code}`).join(" ");
      return htmlTag("span", escaped, { class: classes }, state);
    })
    .join("");
}

// A discord.com/channels/<server>/<channel>[/<message>] link, from any of Discord's domains.
const CHANNEL_LINK =
  /https:\/\/(?:(?:ptb|canary)\.)?discord(?:app)?\.com\/channels\/([0-9]+)\/([0-9]+)(?:\/([0-9]+))?/
    .source;
// A query or fragment keeps it a link, but a ? or # that ends a sentence doesn't.
const CHANNEL_LINK_RE = new RegExp(`^${CHANNEL_LINK}(?![\\w/]|[?#]\\S)`);
const CHANNEL_LINK_IN_BRACKETS_RE = new RegExp(`^<${CHANNEL_LINK}>`);

// The speech bubble Discord puts after the channel of a message link.
const MESSAGE_ICON =
  '<svg class="discord-channel-link-icon" aria-label="Message" role="img" viewBox="0 0 24 24" width="14" height="14"><path fill="currentColor" d="M12 3C6.48 3 2 6.94 2 11.8c0 2.48 1.17 4.72 3.05 6.32-.2 1.42-.86 2.62-1.86 3.55a.5.5 0 0 0 .37.86c2.04-.07 3.73-.7 4.96-1.6 1.1.32 2.27.5 3.48.5 5.52 0 10-3.94 10-8.8S17.52 3 12 3Z"/></svg>';

/**
 * Matches a mark of PREVIEW_MARK at the start of source, like a regex would:
 * the whole mark, then what's before split if there is one, then the rest up
 * to the end of the mark. Without a regex, as those can't hold control
 * characters.
 */
function matchMark(source, start, split) {
  if (source[0] !== start) return null;
  const end = source.indexOf("\u0003");
  if (end === -1) return null;
  const inner = source.slice(1, end);
  const capture = [source.slice(0, end + 1)];
  if (!split) return [...capture, inner];
  const at = inner.indexOf(split);
  if (at === -1) return null;
  return [...capture, inner.slice(0, at), inner.slice(at + 1)];
}

const titleRules = {
  newline: markdown.defaultRules.newline,
  escape: markdown.defaultRules.escape,
  em: Object.assign({}, markdown.defaultRules.em, {
    parse: (capture, parse, state) => {
      const parsed = markdown.defaultRules.em.parse(
        capture,
        parse,
        Object.assign({}, state, { inEmphasis: true }),
      );
      return state.inEmphasis ? parsed.content : parsed;
    },
  }),
  strong: markdown.defaultRules.strong,
  u: markdown.defaultRules.u,
  strike: Object.assign({}, markdown.defaultRules.del, {
    match: markdown.inlineRegex(/^~~([\s\S]+?)~~(?!_)/),
  }),
  inlineCode: Object.assign({}, markdown.defaultRules.inlineCode, {
    match: (source) =>
      markdown.defaultRules.inlineCode.match.regex.exec(source),
    html: (node, _output, state) =>
      htmlTag("code", markdown.sanitizeText(node.content), null, state),
  }),
  text: Object.assign({}, markdown.defaultRules.text, {
    match: (source) =>
      /^[\s\S]+?(?=[^0-9A-Za-z\s\u00c0-\uffff-]|\n\n|\n|\w+:\S|$)/.exec(source),
    html: (node, _output, state) => {
      if (state.escapeHTML) return markdown.sanitizeText(node.content);

      return node.content;
    },
  }),
  emoticon: {
    order: markdown.defaultRules.text.order,
    match: (source) => /^(¯\\_\(ツ\)_\/¯)/.exec(source),
    parse: (capture) => ({
      type: "text",
      content: capture[1],
    }),
    html: (node, output, state) => output(node.content, state),
  },
  br: Object.assign({}, markdown.defaultRules.br, {
    match: markdown.anyScopeRegex(/^\n/),
  }),
  spoiler: {
    order: 0,
    match: (source) => /^\|\|([\s\S]+?)\|\|/.exec(source),
    parse: (capture, parse, state) => ({
      content: parse(capture[1], state),
    }),
    html: (node, output, state) =>
      htmlTag(
        "span",
        output(node.content, state),
        { class: "discord-spoiler" },
        state,
      ),
  },

  discordEmoji: {
    order: markdown.defaultRules.strong.order,
    match: (source) => /^<(a?):(\w+):(\d+)>/.exec(source),
    parse: (capture) => ({
      animated: capture[1] === "a",
      name: capture[2],
      id: capture[3],
    }),
    html: (node, _output, state) =>
      htmlTag(
        "div",
        htmlTag(
          "img",
          "",
          {
            class: "discord-custom-emoji-image",
            src: `https://cdn.discordapp.com/emojis/${node.id}.${
              node.animated ? "gif" : "png"
            }`,
            title: `:${node.name}:`,
            alt: `:${node.name}:`,
          },
          false,
          state,
        ),
        {
          class: "discord-custom-emoji",
        },
        state,
      ),
  },

  // A placeholder the preview couldn't fill in, see PREVIEW_MARK.
  previewWritten: {
    order: 0,
    match: (source) => matchMark(source, "\u0001", "\u0002"),
    parse: (capture, parse, state) => ({
      title: capture[1],
      content: parse(capture[2], state),
    }),
    html: (node, output, state) =>
      htmlTag(
        "span",
        output(node.content, state),
        { class: "preview-variable-written", title: node.title },
        state,
      ),
  },

  // A value that stands in for one only known when the message is sent.
  previewStandIn: {
    order: 0,
    match: (source) => matchMark(source, "\u0004"),
    parse: (capture) => ({ name: capture[1] }),
    html: (node, _output, state) =>
      htmlTag(
        "span",
        markdown.sanitizeText(node.name),
        {
          class: "preview-variable-stand-in",
          title: "Filled in when the message is sent",
        },
        state,
      ),
  },

  messageVariable: {
    order: markdown.defaultRules.strong.order,
    match: (source) => /^\{\{([^}]+)\}\}/.exec(source),
    parse: (capture, parse, state) => ({
      content: parse(capture[1], state),
    }),
    html: (node, output, state) =>
      htmlTag(
        "span",
        output(node.content, state),
        { class: "message-variable" },
        state,
      ),
  },
};

const bodyRules = {
  ...titleRules,
  blockQuote: Object.assign({}, markdown.defaultRules.blockQuote, {
    match: (source, state, prevSource) =>
      !/^$|\n *$/.test(prevSource) || state.inQuote
        ? null
        : /^( *>>> ([\s\S]*))|^( *> [^\n]*(\n *> [^\n]*)*\n?)/.exec(source),
    parse: (capture, parse, state) => {
      const all = capture[0];
      const isBlock = Boolean(/^ *>>> ?/.exec(all));
      const removeSyntaxRegex = isBlock ? /^ *>>> ?/ : /^ *> ?/gm;
      // The newline that ends the quote ends the block too, it isn't a line inside it.
      const content = all.replace(removeSyntaxRegex, "").replace(/\n$/, "");

      return {
        content: parse(content, Object.assign({}, state, { inQuote: true })),
      };
    },
    html: (node, output, state) => {
      return htmlTag(
        "div",
        htmlTag("div", "", { class: "discord-quote-divider" }, state) +
          htmlTag("blockquote", output(node.content, state), {}, state),
        { class: "discord-quote-container" },
        state,
      );
    },
  }),
  codeBlock: Object.assign({}, markdown.defaultRules.codeBlock, {
    // Discord swallows a single newline directly after the closing fence
    match: markdown.inlineRegex(
      /^```(([a-z0-9-]+?)\n+)?\n*([\s\S]+?)\n*```\n?/i,
    ),
    parse: (capture, _parse, state) => ({
      lang: (capture[2] || "").trim(),
      content: capture[3] || "",
      inQuote: state.inQuote || false,
    }),
    html: (node, _output, state) => {
      if (node.lang.toLowerCase() === "ansi")
        return htmlTag(
          "pre",
          htmlTag(
            "code",
            ansiToHTML(node.content, state),
            { class: "hljs ansi" },
            state,
          ),
          null,
          state,
        );

      let code;
      if (node.lang && highlight.getLanguage(node.lang))
        code = highlight.highlight(node.content, {
          language: node.lang,
          ignoreIllegals: true,
        }); // Discord seems to set ignoreIllegals: true

      if (code && state.cssModuleNames)
        // Replace classes in hljs output
        code.value = code.value.replace(
          /<span class="([a-z0-9-_ ]+)">/gi,
          (str, m) =>
            str.replace(
              m,
              m
                .split(" ")
                .map((cl) => state.cssModuleNames[cl] || cl)
                .join(" "),
            ),
        );

      return htmlTag(
        "pre",
        htmlTag(
          "code",
          code ? code.value : markdown.sanitizeText(node.content),
          { class: `hljs${code ? ` ${code.language}` : ""}` },
          state,
        ),
        null,
        state,
      );
    },
  }),
  link: Object.assign({}, markdown.defaultRules.link, {
    // Discord only makes a masked link of an http(s) target and some text. Anything else, like an
    // empty label, an empty target or a javascript: one, stays the text that was typed.
    match: (source, state, prevCapture) => {
      const capture = markdown.defaultRules.link.match(
        source,
        state,
        prevCapture,
      );
      if (!capture) return null;
      if (!capture[1].trim() || !safeHref(markdown.unescapeUrl(capture[2])))
        return null;
      return capture;
    },
    parse: (capture, parse, state) => {
      // A URL as the text could hide where the link goes, so Discord doesn't mask it and shows
      // what was typed. It's one text node, so the URL rule can't make a link of
      // "https://a.com](https://b.com".
      if (/https?:\/\//i.test(capture[1]))
        return { type: "text", content: capture[0] };
      return markdown.defaultRules.link.parse(capture, parse, state);
    },
    html: (node, output, state) => {
      var attributes = {
        href: markdown.sanitizeUrl(node.target),
        title: node.title,
        target: "_blank",
      };

      return htmlTag("a", output(node.content, state), attributes, state);
    },
  }),
  autolink: Object.assign({}, markdown.defaultRules.autolink, {
    parse: (capture) => {
      return {
        content: [
          {
            type: "text",
            content: capture[1],
          },
        ],
        target: capture[1],
      };
    },
    html: (node, output, state) => {
      return htmlTag(
        "a",
        output(node.content, state),
        { href: markdown.sanitizeUrl(node.target), target: "_blank" },
        state,
      );
    },
  }),
  url: Object.assign({}, markdown.defaultRules.url, {
    parse: (capture) => {
      return {
        content: [
          {
            type: "text",
            content: capture[1],
          },
        ],
        target: capture[1],
      };
    },
    html: (node, output, state) => {
      return htmlTag(
        "a",
        output(node.content, state),
        { href: markdown.sanitizeUrl(node.target), target: "_blank" },
        state,
      );
    },
  }),
  heading: Object.assign({}, markdown.defaultRules.heading, {
    match: (source, state) => {
      if (
        state.prevCapture === null ||
        state.prevCapture[state.prevCapture.length - 1] === "\n"
      ) {
        const re = /^(#{1,3}) +([^\n]+?)(\n|$)/;
        return re.exec(source);
      }
      return null;
    },
  }),
  subtext: {
    order: markdown.defaultRules.heading.order,
    match: (source, state) =>
      state.prevCapture === null ||
      state.prevCapture[state.prevCapture.length - 1] === "\n"
        ? /^ *-# +((?!(-#)+)[^\n]+?) *(\n|$)/.exec(source)
        : null,
    // Parse the content instead of keeping the raw string: every other rule reaches the text rule,
    // which escapes, and emitting node.content straight into the tag put unescaped HTML on the
    // page. Inline formatting inside a subtext now works as a side effect.
    parse: (capture, parse, state) => ({
      content: parse(capture[1].trim(), state),
    }),
    html: (node, output, state) =>
      htmlTag("small", output(node.content, state), null, state),
  },
  list: Object.assign({}, markdown.defaultRules.list, {
    match: (source, state, prevCapture) => {
      state._list = true;
      return markdown.defaultRules.list.match(source, state, prevCapture);
    },
  }),

  // A link to a channel or a message in a server, which Discord shows as a channel mention instead
  // of the URL, with a speech bubble after it for a message. Taken before autolink and url, which
  // would make it a plain link, and with or without the <> that only stop a link preview.
  discordChannelLink: {
    order: markdown.defaultRules.autolink.order - 0.5,
    match: (source) =>
      CHANNEL_LINK_IN_BRACKETS_RE.exec(source) || CHANNEL_LINK_RE.exec(source),
    parse: (capture) => ({
      guildId: capture[1],
      id: capture[2],
      messageId: capture[3],
    }),
    html: (node, _output, state) => {
      let content = state.discordCallback.channel(node);
      if (node.messageId) {
        content += `<span class="discord-channel-link-separator">›</span>${MESSAGE_ICON}`;
      }
      return htmlTag(
        "span",
        content,
        { class: "discord-mention discord-channel-link" },
        state,
      );
    },
  },
  discordUser: {
    order: markdown.defaultRules.strong.order,
    match: (source) => /^<@!?([0-9]*)>/.exec(source),
    parse: (capture) => ({
      id: capture[1],
    }),
    html: (node, _output, state) =>
      htmlTag(
        "span",
        state.discordCallback.user(node),
        { class: "discord-mention discord-user-mention" },
        state,
      ),
  },
  // A slash command mention, </name:id>. Discord shows it as a clickable /name, with up to a
  // subcommand group and a subcommand after the name: </config roles add:id>.
  discordCommand: {
    order: markdown.defaultRules.strong.order,
    match: (source) =>
      /^<\/([-_\p{L}\p{N}\p{sc=Deva}\p{sc=Thai}]{1,32}(?: [-_\p{L}\p{N}\p{sc=Deva}\p{sc=Thai}]{1,32}){0,2}):([0-9]+)>/u.exec(
        source,
      ),
    parse: (capture) => ({
      name: capture[1],
      id: capture[2],
    }),
    html: (node, _output, state) =>
      htmlTag(
        "span",
        state.discordCallback.command(node),
        { class: "discord-mention discord-command-mention" },
        state,
      ),
  },
  // A link to a tab of the server, <id:customize>. A linked role adds its ID, <id:linked-roles:id>.
  discordGuildNavigation: {
    order: markdown.defaultRules.strong.order,
    match: (source) =>
      /^<id:(?:(customize|browse|guide)|(linked-roles)(?::([0-9]+))?)>/.exec(
        source,
      ),
    parse: (capture) => ({
      target: capture[1] || capture[2],
      id: capture[3],
    }),
    html: (node, _output, state) =>
      htmlTag(
        "span",
        state.discordCallback.guildNavigation(node),
        { class: "discord-mention discord-guild-navigation-mention" },
        state,
      ),
  },
  discordChannel: {
    order: markdown.defaultRules.strong.order,
    match: (source) => /^<#?([0-9]*)>/.exec(source),
    parse: (capture) => ({
      id: capture[1],
    }),
    html: (node, _output, state) =>
      htmlTag(
        "span",
        state.discordCallback.channel(node),
        { class: "discord-mention" },
        state,
      ),
  },
  discordRole: {
    order: markdown.defaultRules.strong.order,
    match: (source) => /^<@&([0-9]*)>/.exec(source),
    parse: (capture) => ({
      id: capture[1],
    }),
    html: (node, _output, state) =>
      htmlTag(
        "span",
        state.discordCallback.role(node),
        { class: "discord-mention discord-role-mention" },
        state,
      ),
  },
  discordEveryone: {
    order: markdown.defaultRules.strong.order,
    match: (source) => /^@everyone/.exec(source),
    parse: () => ({}),
    html: (node, _output, state) =>
      htmlTag(
        "span",
        state.discordCallback.everyone(node),
        { class: "discord-mention discord-role-mention" },
        state,
      ),
  },
  discordHere: {
    order: markdown.defaultRules.strong.order,
    match: (source) => /^@here/.exec(source),
    parse: () => ({}),
    html: (node, _output, state) =>
      htmlTag(
        "span",
        state.discordCallback.here(node),
        { class: "discord-mention discord-role-mention" },
        state,
      ),
  },
  // <t:unix> or <t:unix:style>. Discord only takes its own styles and a time it can show, the
  // rest stays the text that was typed.
  discordTimestamp: {
    order: markdown.defaultRules.strong.order,
    match: (source) => {
      const capture = /^<t:(-?\d{1,17})(?::([a-zA-Z]))?>/.exec(source);
      if (!capture) return null;
      if (capture[2] && !isTimestampStyle(capture[2])) return null;
      if (!isValidTimestamp(Number(capture[1]))) return null;
      return capture;
    },
    parse: (capture) => ({
      timestamp: parseInt(capture[1], 10),
      format: capture[2] || "f",
    }),
    html: (node, _output, state) => {
      const formattedDate = formatTimestamp(
        node.timestamp,
        node.format,
        Math.floor(Date.now() / 1000),
      );
      return htmlTag(
        "span",
        markdown.sanitizeText(formattedDate),
        {
          class: "discord-timestamp",
          // The full date, which Discord shows when hovering any of them.
          title: formatTimestamp(node.timestamp, "F", 0),
        },
        state,
      );
    },
  },
};

// What Discord calls each tab in the chip. A linked role shows its role there, which the preview
// doesn't know, so it shows the tab.
const guildNavigationNames = {
  customize: "Channels & Roles",
  browse: "Browse Channels",
  guide: "Server Guide",
  "linked-roles": "Linked Roles",
};

const discordCallbackDefaults = {
  user: (node) => `@${markdown.sanitizeText(node.id)}`,
  channel: (node) => `#${markdown.sanitizeText(node.id)}`,
  command: (node) => `/${markdown.sanitizeText(node.name)}`,
  guildNavigation: (node) =>
    markdown.sanitizeText(guildNavigationNames[node.target]),
  role: (node) => `@${markdown.sanitizeText(node.id)}`,
  everyone: () => "@everyone",
  here: () => "@here",
};

const parserTitle = markdown.parserFor(titleRules);
const htmlOutputTitle = markdown.outputFor(titleRules, "html");

const parseBody = markdown.parserFor(bodyRules);
const htmlOutputBody = markdown.outputFor(bodyRules, "html");

/**
 * Parse markdown and return the HTML output
 * @param {String} source Source markdown content
 * @param {Object} [options] Options for the parser
 * @param {Boolean} [options.isTitle=false] Parse as embed content
 * @param {Object} [options.cssModuleNames] An object mapping css classes to css module classes
 */
/**
 * The preview re-renders on a debounce, and every embed title, description and
 * field is parsed again each time. Parsing is a pure function of the source and
 * whether it is a title, so results are cached; the cache is bounded because a
 * long editing session would otherwise hold every intermediate string.
 */
const CACHE_LIMIT = 500;
const htmlCache = new Map();

export function toHTML(source, options) {
  source = source.trim();
  const cacheable = !options?.discordCallback && !options?.cssModuleNames;
  const cacheKey = cacheable
    ? `${options?.isTitle ? "t" : "b"}\u0000${source}`
    : null;

  if (cacheKey !== null) {
    const cached = htmlCache.get(cacheKey);
    if (cached !== undefined) return cached;
  }

  const html = renderHTML(source, options);

  if (cacheKey !== null) {
    if (htmlCache.size >= CACHE_LIMIT) {
      htmlCache.clear();
    }
    htmlCache.set(cacheKey, html);
  }

  return html;
}

function renderHTML(source, options) {
  options = Object.assign(
    {
      isTitle: false,
      discordCallback: {},
    },
    options || {},
  );

  let _parser = parseBody;
  let _htmlOutput = htmlOutputBody;
  if (options.isTitle) {
    _parser = parserTitle;
    _htmlOutput = htmlOutputTitle;
  }

  const state = {
    inline: true,
    inQuote: false,
    inEmphasis: false,
    escapeHTML: true,
    cssModuleNames: options.cssModuleNames || null,
    discordCallback: Object.assign(
      {},
      discordCallbackDefaults,
      options.discordCallback,
    ),
  };

  return _htmlOutput(_parser(source, state), state);
}
