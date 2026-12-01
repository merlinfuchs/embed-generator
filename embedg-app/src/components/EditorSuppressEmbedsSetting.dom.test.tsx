import { screen } from "@testing-library/react";
import { expect, test } from "vitest";
import {
  COMPONENTS_V2_FLAG,
  SUPPRESS_EMBEDS_FLAG,
  SUPPRESS_NOTIFICATIONS_FLAG,
} from "../state/document";
import {
  currentMessage,
  editorUser,
  loadMessage,
  renderEditor,
} from "../test/editor";
import { parseMessageWithAction } from "../discord/importSchema";
import EditorComponentsV2Toggle from "./EditorComponentsV2Toggle";
import MessagePreview from "./MessagePreview";
import EditorSuppressEmbedsSetting from "./EditorSuppressEmbedsSetting";

const isHidden = () =>
  ((currentMessage().flags ?? 0) & SUPPRESS_EMBEDS_FLAG) !== 0;

test("toggling it sets and clears the suppress embeds flag", async () => {
  loadMessage({ content: "Hello", embeds: [], components: [] });
  renderEditor(<EditorSuppressEmbedsSetting />);

  const toggle = screen.getByRole("checkbox", { name: "Hide link previews" });
  expect(toggle).toHaveAttribute("aria-checked", "false");

  await editorUser().click(toggle);
  expect(isHidden()).toBe(true);
  expect(toggle).toHaveAttribute("aria-checked", "true");

  await editorUser().click(toggle);
  expect(isHidden()).toBe(false);
});

test("it shows a flag the message already has", () => {
  loadMessage({
    content: "Hello",
    flags: SUPPRESS_EMBEDS_FLAG,
    embeds: [],
    components: [],
  });
  renderEditor(<EditorSuppressEmbedsSetting />);

  expect(
    screen.getByRole("checkbox", { name: "Hide link previews" }),
  ).toHaveAttribute("aria-checked", "true");
});

test("it keeps the other flags", async () => {
  loadMessage({
    content: "",
    flags: COMPONENTS_V2_FLAG | SUPPRESS_NOTIFICATIONS_FLAG,
    components: [{ type: 10, content: "Some text" }],
  });
  renderEditor(<EditorSuppressEmbedsSetting />);

  await editorUser().click(
    screen.getByRole("checkbox", { name: "Hide link previews" }),
  );
  expect(currentMessage().flags).toBe(
    COMPONENTS_V2_FLAG | SUPPRESS_NOTIFICATIONS_FLAG | SUPPRESS_EMBEDS_FLAG,
  );
});

test("switching between embeds and Components V2 keeps link previews hidden", async () => {
  loadMessage({
    content: "Hello",
    flags: SUPPRESS_EMBEDS_FLAG,
    embeds: [],
    components: [],
  });
  renderEditor(<EditorComponentsV2Toggle />);

  await editorUser().click(screen.getByRole("button", { name: /Embeds V1/ }));
  await editorUser().click(screen.getByRole("button", { name: "Confirm" }));

  expect(currentMessage().flags).toBe(
    COMPONENTS_V2_FLAG | SUPPRESS_EMBEDS_FLAG,
  );
});

test("the preview hides the embeds", () => {
  const embeds = [{ title: "Embed title", description: "Some text" }];

  const { unmount } = renderEditor(
    <MessagePreview msg={parseMessageWithAction({ content: "Hi", embeds })} />,
  );
  expect(screen.getByText("Embed title")).toBeVisible();
  unmount();

  renderEditor(
    <MessagePreview
      msg={parseMessageWithAction({
        content: "Hi",
        flags: SUPPRESS_EMBEDS_FLAG,
        embeds,
      })}
    />,
  );
  expect(screen.queryByText("Embed title")).not.toBeInTheDocument();
});
