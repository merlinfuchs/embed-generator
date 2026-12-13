import { screen } from "@testing-library/react";
import { expect, onTestFinished, test } from "vitest";
import { COMPONENTS_V2_FLAG, messageDocumentStore } from "../state/document";
import {
  currentMessage,
  editorUser,
  loadMessage,
  renderEditor,
  targetFluxerWebhook,
} from "../test/editor";
import EditorMenuBar from "./EditorMenuBar";
import { useLocation } from "react-router-dom";
import { useAssistantStore } from "../state/assistant";
import { useEditorDialog } from "../state/editorPanels";

test("the settings button marks settings that differ from Discord's defaults", () => {
  loadMessage({
    content: "",
    allowed_mentions: {
      parse: ["users"],
      users: [],
      roles: [],
      replied_user: false,
    },
  });
  renderEditor(<EditorMenuBar />);

  expect(
    screen.getByRole("button", { name: "Message Settings (changed)" }),
  ).toBeInTheDocument();
});

test("it stays plain with the defaults", () => {
  loadMessage({ content: "" });
  renderEditor(<EditorMenuBar />);

  expect(
    screen.getByRole("button", { name: "Message Settings" }),
  ).toBeInTheDocument();
});

test("an imported setting that matches the defaults isn't marked", () => {
  loadMessage({
    content: "",
    allowed_mentions: {
      parse: ["users", "roles", "everyone"],
      users: [],
      roles: [],
      replied_user: false,
    },
  });
  renderEditor(<EditorMenuBar />);

  expect(
    screen.getByRole("button", { name: "Message Settings" }),
  ).toBeInTheDocument();
});

test("shift-clicking the broom clears the message without the templates", async () => {
  loadMessage({ content: "Hello", embeds: [{ title: "Old embed" }] });
  renderEditor(<EditorMenuBar />);
  const user = editorUser();

  await user.keyboard("{Shift>}");
  await user.click(screen.getByRole("button", { name: /Clear Message/ }));
  await user.keyboard("{/Shift}");

  expect(currentMessage()).toMatchObject({ content: "", embeds: [] });

  // It skips the confirmation, but can be undone.
  messageDocumentStore.temporal.getState().undo();
  expect(currentMessage().content).toBe("Hello");
});

test("a plain click on the broom leaves the message for the dialog", async () => {
  loadMessage({ content: "Hello" });
  renderEditor(<EditorMenuBar />);

  await editorUser().click(
    screen.getByRole("button", { name: /Clear Message/ }),
  );

  expect(currentMessage().content).toBe("Hello");
});

test("Fluxer has no Components V2, so there is nothing to toggle", () => {
  targetFluxerWebhook();
  loadMessage({ content: "" });
  renderEditor(<EditorMenuBar />);

  expect(screen.queryByText("Components V2")).toBeNull();
});

test("a Components V2 message can still be switched back for Fluxer", () => {
  targetFluxerWebhook();
  loadMessage({ flags: COMPONENTS_V2_FLAG, components: [] });
  renderEditor(<EditorMenuBar />);

  expect(screen.getByText("Components V2")).toBeInTheDocument();
});

test("the settings button also marks a silent message", () => {
  loadMessage({ content: "", flags: 1 << 12 });
  renderEditor(<EditorMenuBar />);

  expect(
    screen.getByRole("button", { name: "Message Settings (changed)" }),
  ).toBeInTheDocument();
});

test("the settings button also marks hidden link previews", () => {
  loadMessage({ content: "", flags: 1 << 2 });
  renderEditor(<EditorMenuBar />);

  expect(
    screen.getByRole("button", { name: "Message Settings (changed)" }),
  ).toBeInTheDocument();
});

test("the settings button ignores the flag on a message with embeds", () => {
  loadMessage({ content: "", flags: 1 << 2, embeds: [{ title: "Rules" }] });
  renderEditor(<EditorMenuBar />);

  expect(
    screen.getByRole("button", { name: "Message Settings" }),
  ).toBeInTheDocument();
});

function OpenDialog() {
  const { pathname } = useLocation();
  return (
    <div data-testid="dialog">
      {pathname} {useEditorDialog().dialog}
    </div>
  );
}

test("the settings open without changing the URL or closing the assistant", async () => {
  useAssistantStore.setState({ open: true });
  onTestFinished(() => {
    useAssistantStore.setState({ open: false });
  });
  loadMessage({ content: "" });
  renderEditor(
    <>
      <EditorMenuBar />
      <OpenDialog />
    </>,
    "/editor",
  );

  await editorUser().click(
    screen.getByRole("button", { name: "Message Settings" }),
  );

  expect(screen.getByTestId("dialog")).toHaveTextContent("/editor settings");
  expect(useAssistantStore.getState().open).toBe(true);
});
