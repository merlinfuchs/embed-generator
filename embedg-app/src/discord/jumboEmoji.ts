/** Discord shows the emojis of a message this large only up to this many. */
export const MAX_JUMBO_EMOJIS = 30;

const CUSTOM_EMOJI_RE = /<a?:[A-Za-z0-9_]+:[0-9]+>/g;

// A character that shows as an emoji: one shown that way by default, or any with the emoji variation
// selector, a keycap or a flag. A plain ©, # or digit is text.
const EMOJI_RE = /\p{Emoji_Presentation}|️|⃣|\p{Regional_Indicator}/u;

const segmenter = new Intl.Segmenter(undefined, { granularity: "grapheme" });

/**
 * Whether Discord shows the content with large emojis: it has nothing but emojis, custom or not,
 * and whitespace, and no more than MAX_JUMBO_EMOJIS of them.
 */
export function isJumboEmojiContent(content: string): boolean {
  let count = content.match(CUSTOM_EMOJI_RE)?.length ?? 0;

  for (const { segment } of segmenter.segment(
    content.replace(CUSTOM_EMOJI_RE, " "),
  )) {
    if (/^\s+$/.test(segment)) continue;
    if (!EMOJI_RE.test(segment)) return false;
    count++;
  }

  return count > 0 && count <= MAX_JUMBO_EMOJIS;
}
