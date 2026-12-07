/** Discord shows the emojis of a message this large only up to this many. */
export const MAX_JUMBO_EMOJIS = 30;

const CUSTOM_EMOJI_RE = /<a?:[A-Za-z0-9_]+:[0-9]+>/g;

// A grapheme that shows as an emoji, the same ones Twemoji turns into images. #, *, digits, ©, ® and ™
// are emojis in Unicode but show as text unless they're a keycap or have the emoji variation selector.
const EMOJI_RE =
  /^(?:[#*0-9]\uFE0F?\u20E3|[©®™]\uFE0F|(?![#*0-9©®™])\p{Emoji})/u;

// Created on first use, since browsers before Firefox 125 don't have it.
let segmenter: Intl.Segmenter | undefined;

/**
 * Whether Discord shows the content with large emojis: it has nothing but emojis, custom or not,
 * and whitespace, and no more than MAX_JUMBO_EMOJIS of them. Without Intl.Segmenter it's always false.
 */
export function isJumboEmojiContent(content: string): boolean {
  if (typeof Intl.Segmenter !== "function") return false;
  segmenter ??= new Intl.Segmenter(undefined, { granularity: "grapheme" });

  let count = content.match(CUSTOM_EMOJI_RE)?.length ?? 0;

  for (const { segment } of segmenter.segment(
    content.replace(CUSTOM_EMOJI_RE, " "),
  )) {
    if (/^\s+$/.test(segment)) continue;
    if (!EMOJI_RE.test(segment) || ++count > MAX_JUMBO_EMOJIS) return false;
  }

  return count > 0 && count <= MAX_JUMBO_EMOJIS;
}
