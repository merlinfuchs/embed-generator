import { describe, expect, it } from "vitest";
import { MAX_JUMBO_EMOJIS, isJumboEmojiContent } from "./jumboEmoji";

describe("isJumboEmojiContent", () => {
  it.each([
    "😀",
    "😀 🎉\n🔥",
    "<:pepe:123456789012345678>",
    "<a:wave:123456789012345678> 👋",
    "👍🏽 👨‍👩‍👧 🇺🇸 1️⃣ ❤️ ✅",
  ])("takes %j", (content) => {
    expect(isJumboEmojiContent(content)).toBe(true);
  });

  it.each([
    "",
    "   ",
    "hi 😀",
    "😀!",
    "**😀**",
    "© ® #",
    "1",
    "<:pepe:123> text",
  ])("leaves %j at text size", (content) => {
    expect(isJumboEmojiContent(content)).toBe(false);
  });

  it(`stops at ${MAX_JUMBO_EMOJIS} emojis`, () => {
    expect(isJumboEmojiContent("😀".repeat(MAX_JUMBO_EMOJIS))).toBe(true);
    expect(isJumboEmojiContent("😀".repeat(MAX_JUMBO_EMOJIS + 1))).toBe(false);
    expect(
      isJumboEmojiContent(
        `${"😀".repeat(MAX_JUMBO_EMOJIS)}<:pepe:123456789012345678>`,
      ),
    ).toBe(false);
  });
});
