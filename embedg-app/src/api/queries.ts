import {
  keepPreviousData,
  useInfiniteQuery,
  useQueries,
  useQuery,
} from "@tanstack/react-query";
import type {
  AssistantUsageResponseWire,
  GetAccessPolicyResponseWire,
  GetGuildUserResponseWire,
  ListAuditLogResponseWire,
  ListGuildWebhooksResponseWire,
  BotProfileGetResponseWire,
  CustomBotGetResponseWire,
  GetCheckoutConfigResponseWire,
  GetPremiumPlanFeaturesResponseWire,
  ListChannelsResponseWire,
  CustomCommandsListResponseWire,
  FormsListResponseWire,
  ListGuildsResponseWire,
  ListPremiumEntitlementsResponseWire,
  ListPremiumPlansResponseWire,
  ListPremiumSubscriptionsResponseWire,
  ListRolesResponseWire,
  SavedMessageListResponseWire,
  SavedMessageVersionGetResponseWire,
  SavedMessageVersionListResponseWire,
  SharedMessageGetResponseWire,
  UserResponseWire,
  ListEmojisResponseWire,
  GetGuildBrandingResponseWire,
  GuildWire,
  ScheduledMessageListResponseWire,
  ScheduledMessagePreviewResponseWire,
  ScheduledMessageRunsResponseWire,
  ScheduledMessageScheduleWire,
  StickyMessageListResponseWire,
  GetVariablesResponseWire,
  VariablesPreviewRequestWire,
  VariablesConvertRequestWire,
  VariablesConvertResponseWire,
  VariablesPreviewResponseWire,
} from "./wire";
import type { APIResponse } from "./base";

/**
 * Sorts a list response in place before it is cached, so every consumer gets it in display order
 * and none of them has to copy the array to sort it. Sorting the cached array in a component
 * mutates state react-query owns.
 */
function sorted<T, R extends APIResponse<T[]>>(
  res: R,
  compare: (a: T, b: T) => number,
): R {
  if (res.success) res.data.sort(compare);
  return res;
}

const byGuildName = (a: { name: string }, b: { name: string }) =>
  a.name.localeCompare(b.name);

// Servers where the user's roles grant Manage Webhooks come first, as the ones they can most likely
// post in. A channel overwrite can still allow it in the rest, so those stay in the list.
const byManageWebhooksThenName = (a: GuildWire, b: GuildWire) =>
  Number(b.can_manage_webhooks) - Number(a.can_manage_webhooks) ||
  byGuildName(a, b);

const byRolePosition = (a: { position: number }, b: { position: number }) =>
  b.position - a.position;

// Categories sort after a channel they tie with, which the channel tree below depends on.
const byChannelPosition = (
  a: { position: number; type: number },
  b: { position: number; type: number },
) => (a.position === b.position && a.type === 4 ? 1 : a.position - b.position);

export class APIError extends Error {
  constructor(
    public status: number,
    message: string,
  ) {
    super(message);
  }
}

export function handleApiResponse<T extends APIResponse<any>>(
  resp: Promise<T>,
): Promise<T> {
  return resp; /*.then((res) => {
    if (!res.success) {
      if (!silentErrorCodes.has(res.error.code)) {
        useToasts.getState().create({
          type: "error",
          message: res.error.message,
        });
      }
    }
    return res;
  });*/
}

export function useUserQuery(userId = "@me") {
  return useQuery<UserResponseWire>({
    queryKey: ["users", userId],
    queryFn: () => {
      return fetch(`/api/users/${userId}`).then((res) =>
        handleApiResponse(res.json()),
      );
    },
  });
}

export function useGuildsQuery() {
  return useQuery<ListGuildsResponseWire>({
    queryKey: ["guilds"],
    queryFn: () => {
      return fetch(`/api/guilds`)
        .then((res) => handleApiResponse(res.json()))
        .then((res) => sorted(res, byManageWebhooksThenName));
    },
  });
}

export function useGuildChannelsQuery(guildId: string | null) {
  return useQuery<ListChannelsResponseWire>({
    queryKey: ["guild", guildId, "channels"],
    queryFn: () => {
      return fetch(`/api/guilds/${guildId}/channels`)
        .then((res) => handleApiResponse(res.json()))
        .then((res) => sorted(res, byChannelPosition));
    },
    enabled: !!guildId,
  });
}

export function useGuildRolesQuery(guildId: string | null) {
  return useQuery<ListRolesResponseWire>({
    queryKey: ["guild", guildId, "roles"],
    queryFn: () => {
      return fetch(`/api/guilds/${guildId}/roles`)
        .then((res) => handleApiResponse(res.json()))
        .then((res) => sorted(res, byRolePosition));
    },
    enabled: !!guildId,
  });
}

export function useAccessPolicyQuery(guildId: string | null) {
  return useQuery<GetAccessPolicyResponseWire>({
    queryKey: ["guild", guildId, "access"],
    queryFn: () =>
      fetch(`/api/guilds/${guildId}/access`).then((res) =>
        handleApiResponse(res.json()),
      ),
    enabled: !!guildId,
  });
}

export function useAuditLogQuery(guildId: string | null, entity: string) {
  return useInfiniteQuery<ListAuditLogResponseWire>({
    queryKey: ["guild", guildId, "audit-log", entity],
    queryFn: ({ pageParam }) => {
      const params = new URLSearchParams();
      if (pageParam) params.set("cursor", pageParam as string);
      if (entity) params.set("entity", entity);
      return fetch(`/api/guilds/${guildId}/audit-log?${params}`).then((res) =>
        handleApiResponse(res.json()),
      );
    },
    initialPageParam: null,
    getNextPageParam: (last) =>
      (last.success && last.data.next_cursor) || undefined,
    enabled: !!guildId,
  });
}

export function useGuildWebhooksQuery(
  guildId: string | null,
  includeDeleted: boolean,
) {
  return useQuery<ListGuildWebhooksResponseWire>({
    queryKey: ["guild", guildId, "webhooks", includeDeleted],
    queryFn: () =>
      fetch(
        `/api/guilds/${guildId}/webhooks${includeDeleted ? "?deleted=true" : ""}`,
      ).then((res) => handleApiResponse(res.json())),
    enabled: !!guildId,
    // Keeps the list while Show deleted loads, but not across servers.
    placeholderData: (prev, prevQuery) =>
      prevQuery?.queryKey[1] === guildId ? prev : undefined,
  });
}

// Never fetched on its own. Each lookup is a request to Discord, so it only runs when someone
// clicks an ID and calls refetch. Rows showing the same user read the result from the cache.
export function useGuildUserQuery(guildId: string | null, userId: string) {
  return useQuery<GetGuildUserResponseWire>({
    queryKey: ["guild", guildId, "users", userId],
    queryFn: () =>
      fetch(`/api/guilds/${guildId}/users/${userId}`).then((res) =>
        handleApiResponse(res.json()),
      ),
    enabled: false,
    staleTime: Number.POSITIVE_INFINITY,
    retry: false,
  });
}

export function useGuildEmojisQuery(guildId: string | null) {
  return useQuery<ListEmojisResponseWire>({
    queryKey: ["guild", guildId, "emojis"],
    queryFn: () => {
      return fetch(`/api/guilds/${guildId}/emojis`).then((res) =>
        handleApiResponse(res.json()),
      );
    },
    enabled: !!guildId,
  });
}

export function useGuildBrandingQuery(guildId: string | null) {
  return useQuery<GetGuildBrandingResponseWire>({
    queryKey: ["guild", guildId, "branding"],
    queryFn: () => {
      return fetch(`/api/guilds/${guildId}/branding`).then((res) =>
        handleApiResponse(res.json()),
      );
    },
    enabled: !!guildId,
  });
}

export function useSavedMessagesQuery(guildId: string | null) {
  return useQuery<SavedMessageListResponseWire>({
    queryKey: ["saved-messages", guildId],
    queryFn: () => {
      let url = `/api/saved-messages`;
      if (guildId) {
        url += `?guild_id=${guildId}`;
      }
      return fetch(url).then((res) => handleApiResponse(res.json()));
    },
  });
}

export function useSavedMessageVersionsQuery(
  messageId: string,
  guildId: string | null,
) {
  return useQuery<SavedMessageVersionListResponseWire>({
    queryKey: ["saved-message-versions", guildId, messageId],
    queryFn: () => {
      let url = `/api/saved-messages/${messageId}/versions`;
      if (guildId) {
        url += `?guild_id=${guildId}`;
      }
      return fetch(url).then((res) => handleApiResponse(res.json()));
    },
  });
}

export function useSavedMessageVersionQuery(
  messageId: string,
  versionId: string | null,
  guildId: string | null,
) {
  return useQuery<SavedMessageVersionGetResponseWire>({
    queryKey: ["saved-message-version", guildId, messageId, versionId],
    queryFn: () => {
      let url = `/api/saved-messages/${messageId}/versions/${versionId}`;
      if (guildId) {
        url += `?guild_id=${guildId}`;
      }
      return fetch(url).then((res) => handleApiResponse(res.json()));
    },
    enabled: !!versionId,
    // Versions never change.
    staleTime: Infinity,
  });
}

export function useSharedMessageQuery(messageId: string | null) {
  return useQuery<SharedMessageGetResponseWire>({
    queryKey: ["shared-message", messageId],
    queryFn: () => {
      const url = `/api/shared-messages/${messageId}`;
      return fetch(url).then((res) => handleApiResponse(res.json()));
    },
    enabled: !!messageId,
  });
}

export function useAssistantUsageQuery(guildId: string | null) {
  return useQuery<AssistantUsageResponseWire>({
    queryKey: ["assistant", "usage", guildId],
    queryFn: () =>
      fetch(`/api/assistant/usage?guild_id=${guildId}`).then((res) =>
        handleApiResponse(res.json()),
      ),
    enabled: !!guildId,
  });
}

export function usePremiumGuildFeaturesQuery(guildId?: string | null) {
  return useQuery<GetPremiumPlanFeaturesResponseWire>({
    queryKey: ["premium", "features", guildId],
    queryFn: () =>
      fetch(`/api/premium/features?guild_id=${guildId}`).then((res) =>
        handleApiResponse(res.json()),
      ),
    enabled: !!guildId,
  });
}

export function usePremiumUserEntitlementsQuery() {
  return useQuery<ListPremiumEntitlementsResponseWire>({
    queryKey: ["premium", "entitlements", "user"],
    queryFn: () =>
      fetch(`/api/premium/entitlements`).then((res) =>
        handleApiResponse(res.json()),
      ),
  });
}

export function usePremiumPlansQuery() {
  return useQuery<ListPremiumPlansResponseWire>({
    queryKey: ["premium", "plans"],
    queryFn: () =>
      fetch(`/api/premium/plans`).then((res) => handleApiResponse(res.json())),
    // They only change with the config.
    staleTime: Number.POSITIVE_INFINITY,
  });
}

export function useCheckoutConfigQuery() {
  return useQuery<GetCheckoutConfigResponseWire>({
    queryKey: ["premium", "checkout"],
    queryFn: () =>
      fetch(`/api/premium/checkout`).then((res) =>
        handleApiResponse(res.json()),
      ),
    // It only changes with the config.
    staleTime: Number.POSITIVE_INFINITY,
  });
}

export function usePremiumSubscriptionsQuery(enabled = true) {
  return useQuery<ListPremiumSubscriptionsResponseWire>({
    queryKey: ["premium", "subscriptions"],
    queryFn: () =>
      fetch(`/api/premium/subscriptions`).then((res) =>
        handleApiResponse(res.json()),
      ),
    enabled,
    // Changing a subscription refetches it, so it doesn't go stale on its own.
    staleTime: 60 * 1000,
  });
}

export function usePremiumUserFeaturesQuery() {
  return useQuery<GetPremiumPlanFeaturesResponseWire>({
    queryKey: ["premium", "features", "user"],
    queryFn: () =>
      fetch(`/api/premium/features`).then((res) =>
        handleApiResponse(res.json()),
      ),
  });
}

export function useBotProfileQuery(guildId: string | null) {
  return useQuery<BotProfileGetResponseWire>({
    queryKey: ["bot-profile", guildId],
    queryFn: () =>
      fetch(`/api/bot-profile?guild_id=${guildId}`).then((res) =>
        handleApiResponse(res.json()),
      ),
    enabled: !!guildId,
  });
}

export function useCustomBotQuery(guildId: string | null) {
  return useQuery<CustomBotGetResponseWire>({
    queryKey: ["custom-bot", guildId],
    queryFn: () =>
      fetch(`/api/custom-bot?guild_id=${guildId}`).then((res) =>
        handleApiResponse(res.json()),
      ),
    enabled: !!guildId,
  });
}

export function useCustomCmmandsQuery(guildId: string | null) {
  return useQuery<CustomCommandsListResponseWire>({
    queryKey: ["custom-bot", guildId, "commands"],
    queryFn: () =>
      fetch(`/api/custom-bot/commands?guild_id=${guildId}`)
        .then((res) => handleApiResponse(res.json()))
        .then((res) => sorted(res, byGuildName)),
    enabled: !!guildId,
  });
}

export function useFormsQuery(guildId: string | null) {
  return useQuery<FormsListResponseWire>({
    queryKey: ["forms", guildId],
    queryFn: () =>
      fetch(`/api/forms?guild_id=${guildId}`)
        .then((res) => handleApiResponse(res.json()))
        .then((res) => sorted(res, byGuildName)),
    enabled: !!guildId,
  });
}

export function useScheduledMessagesQuery(guildId: string | null) {
  return useQuery<ScheduledMessageListResponseWire>({
    queryKey: ["scheduled-messages", guildId],
    queryFn: () =>
      fetch(`/api/scheduled-messages?guild_id=${guildId}`).then((res) =>
        handleApiResponse(res.json()),
      ),
    enabled: !!guildId,
  });
}

export function useStickyMessagesQuery(guildId: string | null) {
  return useQuery<StickyMessageListResponseWire>({
    queryKey: ["sticky-messages", guildId],
    queryFn: () =>
      fetch(`/api/sticky-messages?guild_id=${guildId}`).then((res) =>
        handleApiResponse(res.json()),
      ),
    enabled: !!guildId,
    // Posting and stopping happen on the server, a moment after saving.
    refetchInterval: 15_000,
  });
}

// When a schedule that isn't saved yet would send, null until there is one to ask about.
export function useScheduledMessagePreviewQuery(
  guildId: string | null,
  req: ScheduledMessageScheduleWire | null,
) {
  return useQuery<ScheduledMessagePreviewResponseWire>({
    queryKey: ["scheduled-message-preview", guildId, req],
    queryFn: () =>
      fetch(`/api/scheduled-messages/preview?guild_id=${guildId}`, {
        method: "POST",
        body: JSON.stringify(req),
        headers: { "Content-Type": "application/json" },
      }).then((res) => handleApiResponse(res.json())),
    enabled: !!guildId && !!req,
    // Keeps the last answer on screen while the next edit is checked.
    placeholderData: keepPreviousData,
  });
}

// When the guild's scheduled messages send between two times, for the calendar.
export function useScheduledMessageRunsQuery(
  guildId: string | null,
  from: string,
  to: string,
) {
  return useQuery<ScheduledMessageRunsResponseWire>({
    // Under the scheduled messages, so saving one refreshes the runs too.
    queryKey: ["scheduled-messages", guildId, "runs", from, to],
    queryFn: () =>
      fetch(
        `/api/scheduled-messages/runs?guild_id=${guildId}&from=${encodeURIComponent(from)}&to=${encodeURIComponent(to)}`,
      ).then((res) => handleApiResponse(res.json())),
    enabled: !!guildId,
    placeholderData: keepPreviousData,
  });
}

// The variables of a scope only change with a deploy.
// The variables of each scope, fetched once each while enabled.
export function useVariablesQueries(scopes: string[], enabled: boolean) {
  return useQueries({
    queries: scopes.map((scope) => ({
      queryKey: ["variables", scope],
      queryFn: (): Promise<GetVariablesResponseWire> =>
        fetch(`/api/variables?scope=${scope}`).then((res) =>
          handleApiResponse(res.json()),
        ),
      enabled,
      staleTime: Number.POSITIVE_INFINITY,
    })),
  });
}

// What the placeholders of a message are filled in with, null until there is a message to ask about.
export function useVariablesPreviewQuery(
  req: VariablesPreviewRequestWire | null,
) {
  return useQuery<VariablesPreviewResponseWire>({
    queryKey: ["variables-preview", req],
    queryFn: () =>
      fetch("/api/variables/preview", {
        method: "POST",
        body: JSON.stringify(req),
        headers: { "Content-Type": "application/json" },
      }).then((res) => handleApiResponse(res.json())),
    enabled: !!req,
    placeholderData: keepPreviousData,
    // The values change rarely, like a server's member count.
    staleTime: 60_000,
  });
}

/** Converts a message or the actions of a command or form from the old {{ }} variables. */
export function convertVariables(
  req: VariablesConvertRequestWire,
): Promise<VariablesConvertResponseWire> {
  return fetch("/api/variables/convert", {
    method: "POST",
    body: JSON.stringify(req),
    headers: { "Content-Type": "application/json" },
  }).then((res) => handleApiResponse(res.json()));
}

/** Whether a message or action set can be converted, for the Convert button. */
export function useVariablesConvertQuery(
  req: VariablesConvertRequestWire | null,
) {
  return useQuery<VariablesConvertResponseWire>({
    queryKey: ["variables-convert", req],
    queryFn: () => convertVariables(req!),
    enabled: !!req,
    staleTime: Number.POSITIVE_INFINITY,
    placeholderData: keepPreviousData,
  });
}
