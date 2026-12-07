import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { parseMessageWithAction } from "../discord/importSchema";
import MessagePreviewEmbed from "./MessagePreviewEmbed";

function column(name: string) {
  const field = screen.getByText(name).closest(".discord-embed-field");
  const match = field?.className.match(/discord-embed-inline-field-(\d)/);
  return match ? Number(match[1]) : null;
}

test("inline fields after a field that isn't inline start a new row", () => {
  const field = (name: string, inline: boolean) => ({
    name,
    value: "value",
    inline,
  });
  const msg = parseMessageWithAction({
    embeds: [
      {
        fields: [
          field("A", true),
          field("B", true),
          field("C", false),
          field("D", true),
          field("E", true),
          field("F", true),
          field("G", true),
        ],
      },
    ],
  });
  render(<MessagePreviewEmbed embed={msg.embeds[0]} />);

  expect(["A", "B", "C", "D", "E", "F", "G"].map(column)).toEqual([
    1,
    2,
    null,
    1,
    2,
    3,
    1,
  ]);
});
