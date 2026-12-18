import type { Message } from "./schema";

/**
 * Message variables like `{user.mention}`. This mirrors the server's scanner in
 * `actions/variables/scan.go`, so the editor marks the same placeholders the
 * server fills in.
 */

export interface Segment {
  /** The literal text with escapes removed, or the expression between the braces. */
  text: string;
  placeholder: boolean;
  /** Offsets in the scanned text, including the braces and the backslashes of escapes. */
  start: number;
  end: number;
}

/**
 * Splits text into literal text and placeholders. A placeholder starts at a
 * `{` directly followed by a letter or `_` and ends at the matching `}` on the
 * same line. `\{` is a literal `{`.
 */
export function scanVariables(text: string): Segment[] {
  const segments: Segment[] = [];
  let literal = "";
  let literalStart = 0;

  const flush = (end: number) => {
    if (literal) {
      segments.push({
        text: literal,
        placeholder: false,
        start: literalStart,
        end,
      });
      literal = "";
    }
  };

  let i = 0;
  while (i < text.length) {
    if (text[i] === "\\" && text[i + 1] === "{") {
      literal += "{";
      i += 2;
      continue;
    }

    if (text[i] === "{" && isPlaceholderStart(text[i + 1])) {
      const end = closingBrace(text, i);
      if (end !== null) {
        flush(i);
        segments.push({
          text: text.slice(i + 1, end),
          placeholder: true,
          start: i,
          end: end + 1,
        });
        i = end + 1;
        literalStart = i;
        continue;
      }
    }

    literal += text[i];
    i++;
  }
  flush(text.length);

  return segments;
}

function isPlaceholderStart(c: string | undefined) {
  return c !== undefined && /^[A-Za-z_]$/.test(c);
}

function closingBrace(text: string, start: number): number | null {
  let depth = 0;
  for (let i = start; i < text.length; i++) {
    const c = text[i];
    if (c === "\n") return null;
    if (c === "{") {
      depth++;
    } else if (c === "}") {
      depth--;
      if (depth === 0) return i;
    } else if (c === '"' || c === "'" || c === "`") {
      const end = closingQuote(text, i);
      if (end === null) return null;
      i = end;
    }
  }
  return null;
}

// Backslashes escape the next character, except in backtick strings.
function closingQuote(text: string, start: number): number | null {
  const quote = text[start];
  for (let i = start + 1; i < text.length; i++) {
    const c = text[i];
    if (c === "\n") return null;
    if (c === "\\") {
      if (quote !== "`") i++;
    } else if (c === quote) {
      return i;
    }
  }
  return null;
}

/**
 * The placeholder being typed at the cursor, from its `{` up to the cursor,
 * for suggesting variables. Null when the cursor isn't right after `{` and a
 * name.
 */
export function placeholderAtCursor(
  text: string,
  cursor: number,
): { start: number; query: string } | null {
  const before = text.slice(0, cursor);
  const match = /(?:^|[^\\])\{([A-Za-z_][A-Za-z0-9_.]*)$/.exec(before);
  if (!match) return null;
  const query = match[1];
  return { start: cursor - query.length - 1, query };
}

/**
 * Calls `fn` with every text of the message that variables can be used in and
 * puts back what it returns, like `RenderText` on the server, which walks the
 * same fields in the same order.
 */
export function mapMessageTexts(
  msg: Message,
  fn: (text: string, markdown: boolean) => string,
): Message {
  const res = structuredClone(msg);
  visitMessageTexts(res, fn);
  return res;
}

/**
 * Walks the texts of mapMessageTexts in place. A text is only written when fn
 * changes it, so reading them doesn't need a copy.
 */
function visitMessageTexts(
  res: Message,
  fn: (text: string, markdown: boolean) => string,
) {
  // Markdown is the texts the preview renders as markdown.
  const map = <T extends Record<string, any>>(
    obj: T,
    keys: (keyof T)[],
    markdown: (keyof T)[] = [],
  ) => {
    for (const key of keys) {
      if (typeof obj[key] !== "string") continue;
      const text = fn(obj[key], markdown.includes(key));
      if (text !== obj[key]) obj[key] = text as T[keyof T];
    }
  };

  map(res, ["content", "username", "avatar_url"], ["content"]);
  for (const embed of res.embeds) {
    map(embed, ["title", "description", "url"], ["title", "description"]);
    if (embed.author) map(embed.author, ["name", "url", "icon_url"]);
    if (embed.footer) map(embed.footer, ["text", "icon_url"]);
    if (embed.image) map(embed.image, ["url"]);
    if (embed.thumbnail) map(embed.thumbnail, ["url"]);
    for (const field of embed.fields ?? []) {
      map(field, ["name", "value"], ["name", "value"]);
    }
  }
  if (res.poll) {
    map(res.poll.question, ["text"]);
    for (const answer of res.poll.answers) map(answer.poll_media, ["text"]);
  }

  const component = (c: Record<string, any>) => {
    map(
      c,
      ["label", "url", "placeholder", "content", "description"],
      ["content"],
    );
    for (const option of c.options ?? []) map(option, ["label", "description"]);
    for (const media of [c.media, c.file]) if (media) map(media, ["url"]);
    for (const item of c.items ?? []) {
      if (item.media) map(item.media, ["url"]);
      map(item, ["description", "label"]);
      for (const child of item.components ?? []) component(child);
    }
    if (c.accessory) component(c.accessory);
    for (const group of c.groups ?? []) {
      map(group, ["label"]);
      for (const child of group.components ?? []) component(child);
    }
    for (const child of c.components ?? []) component(child);
  };
  for (const c of res.components) component(c);
}

/** Every text of the message that variables can be used in, in the server's order. */
export function messageTexts(msg: Message): string[] {
  const texts: string[] = [];
  visitMessageTexts(msg, (text) => {
    texts.push(text);
    return text;
  });
  return texts;
}

/**
 * Whether something saved before the new variables existed comes out the same
 * with them, so it can switch without anyone noticing: it has no `{{` of the
 * old syntax, no placeholder and no `\{` escape anywhere, including its
 * actions.
 */
export function sendsSameWithVariables(value: unknown): boolean {
  const json = JSON.stringify(value);
  // In JSON a backslash is written as two, so `\{` is `\\{`.
  return !/\{\{|\{[A-Za-z_]|\\\\\{/.test(json);
}

/** Whether something saved before the new variables existed uses the old `{{ }}` syntax. */
export function usesLegacyTemplates(value: unknown): boolean {
  return JSON.stringify(value).includes("{{");
}

/** What a placeholder of a text is filled in with, null when it's sent as written. */
export interface PlaceholderValue {
  start: number;
  end: number;
  value: string | null;
  /** The value only stands in for one that's known when the message is sent, like [args.reason]. */
  stand_in?: boolean;
  reason?: string;
  detail?: string;
}

/**
 * Control characters around a placeholder in the preview, which the markdown
 * renderer turns into a mark. They can't be typed into a text, so they don't
 * clash with what's written.
 */
export const PREVIEW_MARK = {
  /** Starts a placeholder sent as written, followed by why and then SPLIT. */
  written: "\u0001",
  split: "\u0002",
  /** Starts a stand-in, followed by the variable it stands in for. */
  standIn: "\u0004",
  end: "\u0003",
};

/** Why the preview couldn't fill in a placeholder, from the reason it gives. */
export function sentAsWrittenText(p: PlaceholderValue) {
  switch (p.reason) {
    case "unknown":
      return `{${p.detail}} isn't a variable, so this is sent as written.`;
    case "unavailable":
      return `{${p.detail}} doesn't work here, so this is sent as written.`;
    case "invalid":
      return "This has a typo, like a missing quote or bracket, so it's sent as written.";
    case "empty":
      return "This has no value, so it's sent as written.";
    case "too_long":
      return "Variables can add at most 4000 characters to a text, so this is sent as written.";
    default:
      return "This couldn't be filled in, so it's sent as written.";
  }
}

/**
 * The message with the placeholders the preview filled in replaced by their
 * values. With mark, the texts rendered as markdown get the placeholders sent
 * as written and the stand-ins wrapped in PREVIEW_MARK, so they stand out.
 */
export function applyVariablesPreview(
  msg: Message,
  texts: PlaceholderValue[][],
  mark = false,
): Message {
  let i = 0;
  return mapMessageTexts(msg, (text, markdown) => {
    const placeholders = texts[i++] ?? [];
    let res = text;
    // From the end, so the offsets of the ones before stay valid.
    for (const p of [...placeholders].reverse()) {
      const written = res.slice(p.start, p.end);
      let replaced = p.value;
      if (mark && markdown) {
        const marks = Object.values(PREVIEW_MARK);
        const clean = (s: string) =>
          [...s].filter((c) => !marks.includes(c)).join("");
        if (p.value === null) {
          replaced =
            PREVIEW_MARK.written +
            clean(sentAsWrittenText(p)) +
            PREVIEW_MARK.split +
            clean(written) +
            PREVIEW_MARK.end;
        } else if (p.stand_in) {
          replaced =
            PREVIEW_MARK.standIn +
            clean(p.value.replace(/^\[(.*)\]$/, "$1")) +
            PREVIEW_MARK.end;
        }
      }
      if (replaced === null) continue;
      res = res.slice(0, p.start) + replaced + res.slice(p.end);
    }
    return res;
  });
}
