import { expect, test } from "vitest";
import {
  findAttachment,
  isSpoilerName,
  keepAttachmentIds,
  sanitizeAttachmentName,
  useCurrentAttachmentsStore,
} from "./attachments";

test("an attachment name keeps its extension when nothing else is left", () => {
  expect(sanitizeAttachmentName("my notes (1).txt")).toBe("my_notes_1_.txt");
  expect(sanitizeAttachmentName("日本.png")).toBe("file.png");
  expect(sanitizeAttachmentName(".env")).toBe("env");
});

test("an escaped attachment:// reference finds the file", () => {
  const file = {
    id: 1,
    name: "a b.txt",
    description: null,
    data_url: "",
    size: 1,
  };
  expect(findAttachment([file], "attachment://a%20b.txt")).toBe(file);
  expect(findAttachment([file], "attachment://a b.txt")).toBe(file);
  expect(findAttachment([file], "https://a b.txt")).toBeUndefined();
});

test("marking a file as a spoiler adds the prefix Discord looks for, and unmarking removes it", () => {
  const store = useCurrentAttachmentsStore;
  store.getState().replaceAttachments([
    { id: 1, name: "cat.png", description: null, data_url: "", size: 1 },
    {
      id: 2,
      name: "SPOILER_cat.png",
      description: null,
      data_url: "",
      size: 1,
    },
  ]);

  store.getState().setAttachmentSpoiler(0, true);
  // Another file has the name already, so it gets a counter like any other clash.
  expect(store.getState().attachments[0].name).toBe("SPOILER_cat-1.png");
  expect(isSpoilerName(store.getState().attachments[0].name)).toBe(true);

  store.getState().setAttachmentSpoiler(1, false);
  expect(store.getState().attachments[1].name).toBe("cat.png");

  // Marking a file that already is one changes nothing.
  store.getState().setAttachmentSpoiler(0, true);
  expect(store.getState().attachments[0].name).toBe("SPOILER_cat-1.png");
});

test("unmarking a file named only the prefix leaves it a name", () => {
  const store = useCurrentAttachmentsStore;
  store.getState().replaceAttachments([
    { id: 1, name: "SPOILER_.png", description: null, data_url: "", size: 1 },
    { id: 2, name: "SPOILER_", description: null, data_url: "", size: 1 },
  ]);

  store.getState().setAttachmentSpoiler(0, false);
  store.getState().setAttachmentSpoiler(1, false);
  expect(store.getState().attachments.map((a) => a.name)).toEqual([
    "file.png",
    "file",
  ]);
});

test("an edit keeps the restored files only on the message they came from", () => {
  const store = useCurrentAttachmentsStore.getState();
  store.setKeptAttachments({
    messageId: "1",
    attachments: [{ id: "10", name: "big.mp4", size: 30_000_000 }],
  });

  expect(keepAttachmentIds("1")).toEqual(["10"]);
  expect(keepAttachmentIds("2")).toEqual([]);
  expect(keepAttachmentIds(null)).toEqual([]);

  // Clearing the attachments or loading others means the editor no longer reflects them.
  useCurrentAttachmentsStore.getState().clearAttachments();
  expect(keepAttachmentIds("1")).toEqual([]);
});
