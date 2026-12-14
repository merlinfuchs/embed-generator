import { describe, expect, it } from "vitest";
// @ts-expect-error - markdown.js is untyped
import { toHTML } from "./markdown";
import { formatTimestamp } from "../util/timestamp";

describe("toHTML", () => {
  it("escapes HTML in subtext", () => {
    const html = toHTML('-# <img src=x onerror="alert(1)">');

    expect(html).not.toContain("<img");
    expect(html).toContain("&lt;img");
  });

  it("still renders inline formatting inside subtext", () => {
    expect(toHTML("-# **bold**")).toContain("<strong>bold</strong>");
  });

  it("escapes HTML in normal text", () => {
    expect(toHTML("<script>alert(1)</script>")).not.toContain("<script>");
  });

  it("doesn't link javascript: links", () => {
    const html = toHTML("[click](javascript:alert(1))");
    expect(html).not.toContain("<a");
    expect(html).toBe("[click](javascript:alert(1))");
  });

  it("keeps spaces inside inline code", () => {
    expect(toHTML("` a `")).toContain("<code> a </code>");
  });

  it("does not add a line break after a code block", () => {
    const html = toHTML("```\naaa\n```\nafter");

    expect(html).toContain("</pre>after");
    expect(html).not.toContain("</pre><br>");
  });

  it("keeps an empty line after a code block followed by a blank line", () => {
    expect(toHTML("```\naaa\n```\n\nafter")).toContain("</pre><br>after");
  });

  it("does not hard-code styles on code blocks", () => {
    expect(toHTML("```js\nconst x = 1;\n```")).not.toContain("style=");
  });

  it("renders ansi code blocks with colors, bold and underline", () => {
    const html = toHTML(
      "```ansi\n\x1b[1;31mhi\x1b[0m \x1b[4mu\x1b[0m \x1b[42mbg\x1b[0m plain\n```",
    );

    expect(html).toContain('<span class="ansi-1 ansi-31">hi</span>');
    expect(html).toContain('<span class="ansi-4">u</span>');
    expect(html).toContain('<span class="ansi-42">bg</span>');
    expect(html).toContain(" plain");
    expect(html).not.toContain("\x1b");
  });

  it("renders combined ansi styles, italic and strikethrough", () => {
    const html = toHTML("```ansi\n\x1b[1;3;4;9;31mall\x1b[0m\n```");

    expect(html).toContain(
      '<span class="ansi-1 ansi-3 ansi-4 ansi-9 ansi-31">all</span>',
    );
  });

  it("escapes HTML inside ansi code blocks", () => {
    const html = toHTML("```ansi\n\x1b[31m<img src=x>\x1b[0m\n```");

    expect(html).not.toContain("<img");
    expect(html).toContain("&lt;img");
  });

  it("trims spaces around the whole text", () => {
    expect(toHTML("  hello  ")).toBe("hello");
  });

  it("shows timestamps like the timestamp generator, f when the style is missing", () => {
    const unix = 1794291300;
    const shown = (markdown: string) =>
      toHTML(markdown).match(
        /<span class="discord-timestamp"[^>]*>(.*)<\/span>/,
      )?.[1];

    for (const style of ["d", "D", "t", "T", "f", "F", "s", "S"] as const) {
      expect(shown(`<t:${unix}:${style}>`)).toBe(
        formatTimestamp(unix, style, unix),
      );
    }
    expect(shown(`<t:${unix}>`)).toBe(formatTimestamp(unix, "f", unix));
  });
});

describe("timestamps", () => {
  it("leaves a time a date can't hold as text instead of crashing", () => {
    expect(toHTML("<t:99999999999999:R>")).toBe("&lt;t:99999999999999:R&gt;");
    expect(toHTML("<t:99999999999999999999:R>")).not.toContain(
      "discord-timestamp",
    );
  });

  it("leaves a style Discord doesn't have as text", () => {
    expect(toHTML("<t:1700000000:X>")).toBe("&lt;t:1700000000:X&gt;");
  });

  it("takes times before 1970", () => {
    expect(toHTML("<t:-100:D>")).toContain("discord-timestamp");
  });

  it("has the full date as a tooltip", () => {
    expect(toHTML("<t:1700000000:R>")).toContain(
      `title="${formatTimestamp(1700000000, "F", 0)}"`,
    );
  });
});

describe("masked links", () => {
  it("links some text to an http(s) URL", () => {
    expect(toHTML("[docs](https://a.com)")).toBe(
      '<a href="https://a.com" target="_blank">docs</a>',
    );
  });

  it("doesn't mask a URL behind another URL", () => {
    const html = toHTML("[https://a.com](https://b.com)");
    expect(html).not.toContain("<a");
    expect(html).toBe("[https://a.com](https://b.com)");
  });

  it("leaves a link without text or a target as text", () => {
    expect(toHTML("[x]()")).toBe("[x]()");
    expect(toHTML("[ ](https://a.com)")).not.toContain("<a></a>");
    expect(toHTML("[](https://a.com)")).not.toMatch(/<a[^>]*><\/a>/);
  });
});

describe("quotes", () => {
  it("doesn't end with an empty line", () => {
    expect(toHTML("> quote\nafter")).toContain(
      "<blockquote>quote</blockquote></div>after",
    );
  });

  it("keeps the lines inside", () => {
    expect(toHTML("> a\n> b")).toContain("<blockquote>a<br>b</blockquote>");
  });
});

describe("slash command mentions", () => {
  it("shows a command mention as /name", () => {
    expect(toHTML("Use </ping:123456789012345678> now")).toBe(
      'Use <span class="discord-mention discord-command-mention">/ping</span> now',
    );
  });

  it("keeps subcommands and their groups", () => {
    expect(toHTML("</config roles add:123456789012345678>")).toContain(
      ">/config roles add</span>",
    );
  });

  it("takes names in other languages", () => {
    expect(toHTML("</ränge_2:123>")).toContain(">/ränge_2</span>");
    expect(toHTML("</नमस्ते:123>")).toContain(">/नमस्ते</span>");
  });

  it("leaves text that isn't a command mention alone", () => {
    for (const text of [
      "</ping>",
      "</ping:abc>",
      "</a b c d:123>",
      "</:123>",
      "</ping :123>",
      "</<b>:123>",
    ]) {
      expect(toHTML(text)).not.toContain("discord-command-mention");
    }
  });

  it("isn't a mention in a title", () => {
    expect(toHTML("</ping:123>", { isTitle: true })).not.toContain(
      "discord-command-mention",
    );
  });
});

describe("channel and message links", () => {
  // The text of the chip, without the icon.
  const chip = (html: string) =>
    /<span class="discord-mention discord-channel-link">(.*?)<\/span>$/
      .exec(html)?.[1]
      .replace(/<svg[\s\S]*<\/svg>/, "[icon]")
      .replace(/<[^>]+>/g, "");

  it("shows a channel link as the channel", () => {
    expect(toHTML("see https://discord.com/channels/1/22 now")).toBe(
      'see <span class="discord-mention discord-channel-link">#22</span> now',
    );
  });

  it("shows a message link as its channel with a message icon", () => {
    const html = toHTML("https://discord.com/channels/1/22/333");
    expect(chip(html)).toBe("#22›[icon]");
    expect(html).toContain('aria-label="Message"');
  });

  it.each([
    "<https://discord.com/channels/1/22>",
    "https://ptb.discord.com/channels/1/22",
    "https://canary.discord.com/channels/1/22",
    "https://discordapp.com/channels/1/22",
  ])("takes %s", (text) => {
    expect(chip(toHTML(text))).toBe("#22");
  });

  it.each([
    "[jump](https://discord.com/channels/1/22/333)",
    "https://discord.com/channels/@me/22",
    "https://discord.com/channels/1",
    "https://discord.com/channels/1/22abc",
    "https://discord.com/channels/1/22/333/4",
    "http://discord.com/channels/1/22",
    "https://discord.com/channels/1/22?x=1",
    "https://discord.com/channels/1/22/333#frag",
    "<https://discord.com/channels/1/22?x=1>",
  ])("leaves %s a link", (text) => {
    expect(toHTML(text)).not.toContain("discord-channel-link");
  });

  it("leaves a question mark that ends a sentence as text", () => {
    expect(toHTML("did you read https://discord.com/channels/1/22?")).toBe(
      'did you read <span class="discord-mention discord-channel-link">#22</span>?',
    );
  });

  it("isn't a mention in a title", () => {
    expect(
      toHTML("https://discord.com/channels/1/22", { isTitle: true }),
    ).not.toContain("discord-channel-link");
  });
});

describe("server navigation links", () => {
  it.each([
    ["<id:customize>", "Channels &amp; Roles"],
    ["<id:browse>", "Browse Channels"],
    ["<id:guide>", "Server Guide"],
    ["<id:linked-roles>", "Linked Roles"],
    ["<id:linked-roles:123456789012345678>", "Linked Roles"],
  ])("shows %s as the tab it opens", (text, name) => {
    expect(toHTML(`Open ${text} now`)).toBe(
      `Open <span class="discord-mention discord-guild-navigation-mention">${name}</span> now`,
    );
  });

  it("leaves other text alone", () => {
    for (const text of [
      "<id:home>",
      "<id:browse:123>",
      "<id:customize:123>",
      "<id:linked-roles:abc>",
      "<id:Browse>",
    ]) {
      expect(toHTML(text)).not.toContain("discord-guild-navigation-mention");
    }
  });

  it("isn't a link in a title", () => {
    expect(toHTML("<id:guide>", { isTitle: true })).not.toContain(
      "discord-guild-navigation-mention",
    );
  });
});
