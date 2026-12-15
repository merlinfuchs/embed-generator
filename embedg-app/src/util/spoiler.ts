import type { MouseEvent } from "react";

// The markdown is rendered as HTML, so a click on a spoiler in it is caught here. Revealing it
// marks it, and the mark stays until the text around it changes.
export function revealSpoiler(e: MouseEvent<HTMLElement>) {
  if (!(e.target instanceof Element)) return;
  const spoiler = e.target.closest(".discord-spoiler");
  if (!spoiler || spoiler.classList.contains("discord-spoiler-revealed"))
    return;
  spoiler.classList.add("discord-spoiler-revealed");
  // The click only reveals it, it doesn't also open a link around it. A link inside can't be
  // clicked while it's hidden.
  e.preventDefault();
}
