import { expect, test } from "vitest";
import { parseMessageWithAction } from "../discord/importSchema";
import { renderEditor } from "../test/editor";
import MessagePreview from "./MessagePreview";

function jumbo(raw: unknown) {
  const { container } = renderEditor(
    <MessagePreview msg={parseMessageWithAction(raw)} />,
  );
  return container.querySelector(".discord-jumbo-emoji") !== null;
}

test("content that is only emojis shows them large", () => {
  expect(jumbo({ content: "😀 🎉 <:pepe:123456789012345678>" })).toBe(true);
});

test("content with text keeps its emojis at text size", () => {
  expect(jumbo({ content: "gg 🎉" })).toBe(false);
});

test("only the content grows, not an embed or a text display", () => {
  expect(jumbo({ content: "", embeds: [{ description: "🎉" }] })).toBe(false);
  expect(
    jumbo({ flags: 1 << 15, components: [{ type: 10, content: "🎉" }] }),
  ).toBe(false);
});
