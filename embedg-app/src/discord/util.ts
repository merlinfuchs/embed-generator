export const discordWebhookUrlRegex =
  /https?:\/\/(?:canary\.|ptb\.)?discord(?:app)?\.com\/api(\/v[0-9]+)?\/webhooks\/([0-9]+)\/([a-zA-Z0-9_-]+)/;

// Fluxer shows api.fluxer.app URLs, web.fluxer.app/api is the same API.
// https://docs.fluxer.app/http-api/webhooks/
export const fluxerWebhookUrlRegex =
  /https?:\/\/(?:api\.fluxer\.app|web\.fluxer\.app\/api)(\/v[0-9]+)?\/webhooks\/([0-9]+)\/([a-zA-Z0-9_-]+)/;

export const messageUrlRegex =
  /https?:\/\/(?:(?:canary\.|ptb\.)?discord(?:app)?\.com|web\.fluxer\.app)\/channels\/[0-9]+\/([0-9]+)\/([0-9]+)/;

/** A message id, typed or taken from a message link, null for anything else. */
export function parseMessageId(input: string): string | null {
  const value = input.trim();
  const id = value.match(messageUrlRegex)?.[2] ?? value;
  return /^\d+$/.test(id) ? id : null;
}

export function isAnnouncementChannel(type: number | undefined): boolean {
  return type === 5;
}

/** Forum and media channels, where a message can only be sent as a new thread. */
export function isThreadOnlyChannel(type: number | undefined): boolean {
  return type === 15 || type === 16;
}

/** Where a webhook lives. Fluxer takes Discord's messages, minus components and threads. */
export type WebhookPlatform = "discord" | "fluxer";

interface WebhookInfo {
  platform: WebhookPlatform;
  id: string;
  token: string;
}

export function parseWebhookUrl(webhookUrl: string): WebhookInfo | null {
  const discord = webhookUrl.match(discordWebhookUrlRegex);
  if (discord)
    return { platform: "discord", id: discord[2], token: discord[3] };

  const fluxer = webhookUrl.match(fluxerWebhookUrlRegex);
  if (fluxer) return { platform: "fluxer", id: fluxer[2], token: fluxer[3] };

  return null;
}

/**
 * The thread_id query parameter of a Discord webhook URL, as Discord shows it when the
 * webhook is used for a thread. Fluxer has no threads, so its URLs never have one.
 */
export function parseWebhookThreadId(webhookUrl: string): string | null {
  if (parseWebhookUrl(webhookUrl)?.platform !== "discord") return null;

  const query = webhookUrl.split("?")[1]?.split("#")[0];
  if (!query) return null;

  const threadId = new URLSearchParams(query).get("thread_id")?.trim();
  return threadId && /^\d+$/.test(threadId) ? threadId : null;
}
