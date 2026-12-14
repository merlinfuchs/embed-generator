import { expect, test } from "vitest";
import { parseWebhookThreadId, parseWebhookUrl } from "./util";

test("a Discord webhook URL is a Discord webhook", () => {
  expect(
    parseWebhookUrl("https://discord.com/api/webhooks/123/abc_DEF-1"),
  ).toEqual({ platform: "discord", id: "123", token: "abc_DEF-1" });
});

test("a Fluxer webhook URL is a Fluxer webhook, with or without the version", () => {
  const webhook = { platform: "fluxer", id: "123", token: "abcDEF1" };

  expect(
    parseWebhookUrl("https://api.fluxer.app/webhooks/123/abcDEF1"),
  ).toEqual(webhook);
  expect(
    parseWebhookUrl("https://api.fluxer.app/v1/webhooks/123/abcDEF1"),
  ).toEqual(webhook);
  expect(
    parseWebhookUrl("https://web.fluxer.app/api/v1/webhooks/123/abcDEF1"),
  ).toEqual(webhook);
});

test("webhook URLs from other hosts aren't webhooks", () => {
  expect(
    parseWebhookUrl("https://fluxer.example.com/api/webhooks/123/abc"),
  ).toBeNull();
  expect(parseWebhookUrl("https://media.guilded.gg/webhooks/1/abc")).toBeNull();
});

test("the thread_id of a Discord webhook URL is its thread", () => {
  expect(
    parseWebhookThreadId(
      "https://discord.com/api/webhooks/123/abc?thread_id=456",
    ),
  ).toBe("456");
  expect(
    parseWebhookThreadId(
      "https://discord.com/api/webhooks/123/abc?wait=true&thread_id=456#x",
    ),
  ).toBe("456");
});

test("a webhook URL without a numeric thread_id has no thread", () => {
  expect(
    parseWebhookThreadId("https://discord.com/api/webhooks/123/abc"),
  ).toBeNull();
  expect(
    parseWebhookThreadId("https://discord.com/api/webhooks/123/abc?thread_id="),
  ).toBeNull();
  expect(
    parseWebhookThreadId(
      "https://discord.com/api/webhooks/123/abc?thread_id=nope",
    ),
  ).toBeNull();
  expect(
    parseWebhookThreadId("https://api.fluxer.app/webhooks/123/abc?thread_id=4"),
  ).toBeNull();
  expect(parseWebhookThreadId("not a url?thread_id=4")).toBeNull();
});

test("the webhook stays the same with a thread_id", () => {
  expect(
    parseWebhookUrl("https://discord.com/api/webhooks/123/abc?thread_id=456"),
  ).toEqual({ platform: "discord", id: "123", token: "abc" });
});
