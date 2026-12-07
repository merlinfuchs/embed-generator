import { fireEvent, screen, waitFor } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import type { StickyMessageWire } from "../api/wire";
import { useSendSettingsStore } from "../state/sendSettings";
import { renderEditor } from "../test/editor";
import StickyMessage from "./StickyMessage";

afterEach(() => {
  vi.unstubAllGlobals();
});

const msg: StickyMessageWire = {
  id: "sticky",
  creator_id: "1",
  guild_id: "1",
  channel_id: "2",
  saved_message_id: "saved",
  name: "Rules",
  cooldown_seconds: 60,
  enabled: false,
  created_at: "2026-12-04T10:00:00Z",
  updated_at: "2026-12-04T10:00:00Z",
  last_posted_at: null,
  last_error: "The saved message was deleted.",
  last_error_at: "2026-12-04T11:00:00Z",
};

test("saving a stopped sticky message starts it again", async () => {
  const fetch = vi.fn(async (_url: string, _init?: RequestInit) => ({
    json: async () => ({ success: true, data: [] }),
  }));
  vi.stubGlobal("fetch", fetch);
  useSendSettingsStore.setState({ guildId: "1" });
  renderEditor(<StickyMessage msg={msg} />);

  expect(
    screen.getByText("Stopped: The saved message was deleted."),
  ).toBeTruthy();

  fireEvent.click(screen.getByRole("button", { name: "Manage" }));
  fireEvent.click(screen.getByRole("button", { name: "Save" }));

  await waitFor(() =>
    expect(fetch.mock.calls.some(([, init]) => init?.method === "PUT")).toBe(
      true,
    ),
  );
  const [url, init] = fetch.mock.calls.find(([, i]) => i?.method === "PUT")!;
  expect(url).toBe("/api/sticky-messages/sticky?guild_id=1");
  expect(JSON.parse(init!.body as string)).toEqual({
    channel_id: "2",
    saved_message_id: "saved",
    name: "Rules",
    cooldown_seconds: 60,
    enabled: true,
  });
});
