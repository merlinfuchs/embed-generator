import { fireEvent, screen, waitFor } from "@testing-library/react";
import { beforeEach, expect, test } from "vitest";
import { useCurrentAttachmentsStore } from "../state/attachments";
import { loadMessage, renderEditor } from "../test/editor";
import { useToasts } from "../util/toasts";
import EditorAttachments from "./EditorAttachments";

const MiB = 1024 * 1024;

beforeEach(() => {
  useCurrentAttachmentsStore.getState().clearAttachments();
  useToasts.setState({ toasts: [] });
  loadMessage({ content: "" });
});

function fileOfSize(name: string, size: number) {
  const file = new File(["x"], name);
  Object.defineProperty(file, "size", { value: size });
  return file;
}

function select(...files: File[]) {
  const { container } = renderEditor(<EditorAttachments />);
  // The input only renders expanded, and whether it is carries over between tests.
  if (!container.querySelector('input[type="file"]')) {
    fireEvent.click(screen.getByText("Attachments"));
  }
  const input = container.querySelector('input[type="file"]')!;
  fireEvent.change(input, { target: { files } });
}

test("a file over Discord's 20 MB is refused", () => {
  select(fileOfSize("big.mp4", 20 * MiB + 1));

  expect(useToasts.getState().toasts).toMatchObject([
    { title: "File too large" },
  ]);
});

test("files that go over the per message limit together are refused", async () => {
  select(fileOfSize("a.mp4", 15 * MiB), fileOfSize("b.mp4", 15 * MiB));

  expect(useToasts.getState().toasts).toMatchObject([
    { title: "Attachments too large" },
  ]);
  await waitFor(() =>
    expect(useCurrentAttachmentsStore.getState().attachments).toHaveLength(1),
  );
});

test("names are cleaned and kept apart so attachment:// references match", async () => {
  select(new File(["a"], "my notes.txt"), new File(["b"], "my notes.txt"));

  await waitFor(() =>
    expect(
      useCurrentAttachmentsStore.getState().attachments.map((a) => a.name),
    ).toEqual(["my_notes.txt", "my_notes-1.txt"]),
  );
});

const PNG = "data:image/png;base64,iVBORw0KGgo=";

function showAttachments(...names: string[]) {
  useCurrentAttachmentsStore.getState().replaceAttachments(
    names.map((name, i) => ({
      id: i + 1,
      name,
      description: null,
      data_url: PNG,
      size: 10,
    })),
  );
  const result = renderEditor(<EditorAttachments />);
  if (!result.container.querySelector('input[type="file"]')) {
    fireEvent.click(screen.getByText("Attachments"));
  }
  return result;
}

test("an image can be marked as a spoiler and back", () => {
  showAttachments("cat.png");

  fireEvent.click(screen.getByLabelText("Mark as spoiler"));
  expect(useCurrentAttachmentsStore.getState().attachments[0].name).toBe(
    "SPOILER_cat.png",
  );
  expect(screen.getByText("Spoiler")).toBeVisible();

  fireEvent.click(screen.getByLabelText("Unmark as spoiler"));
  expect(useCurrentAttachmentsStore.getState().attachments[0].name).toBe(
    "cat.png",
  );
});

test("a file the message uses can't be marked, as that would break its link", () => {
  loadMessage({
    content: "",
    embeds: [{ description: "x", image: { url: "attachment://cat.png" } }],
  });
  showAttachments("cat.png", "dog.png");

  const [cat, dog] = screen.getAllByLabelText("Mark as spoiler");
  expect(cat).toBeDisabled();
  expect(dog).toBeEnabled();
});

test("a file only named in the text still shows below the message, so it can be marked", () => {
  loadMessage({ content: "attachment://cat.png" });
  showAttachments("cat.png");

  expect(screen.getByLabelText("Mark as spoiler")).toBeEnabled();
});

test("a Components V2 message marks spoilers on its components instead", () => {
  loadMessage({ flags: 1 << 15, components: [] });
  showAttachments("cat.png");

  expect(screen.queryByLabelText("Mark as spoiler")).toBeNull();
});

test("files kept on the restored message are listed and take slots", async () => {
  useCurrentAttachmentsStore.getState().setKeptAttachments({
    messageId: "1",
    attachments: Array.from({ length: 9 }, (_, i) => ({
      id: `${i}`,
      name: `big-${i}.mp4`,
      size: 30 * MiB,
    })),
  });

  select(new File(["a"], "a.txt"), new File(["b"], "b.txt"));

  expect(screen.getByText("big-0.mp4")).toBeTruthy();
  expect(useToasts.getState().toasts).toMatchObject([
    { title: "Too many attachments" },
  ]);
  await waitFor(() =>
    expect(useCurrentAttachmentsStore.getState().attachments).toHaveLength(1),
  );

  fireEvent.click(screen.getByLabelText("Remove big-0.mp4"));
  expect(
    useCurrentAttachmentsStore.getState().kept?.attachments.map((a) => a.id),
  ).toEqual(["1", "2", "3", "4", "5", "6", "7", "8"]);
});
