import { MegaphoneIcon, UserIcon } from "@heroicons/react/20/solid";
import { LinkIcon } from "@heroicons/react/24/solid";
import clsx from "clsx";
import { type ReactNode, useMemo, useState } from "react";
import { useGuildWebhooksQuery } from "../api/queries";
import type { GuildWebhookAppWire, GuildWebhookWire } from "../api/wire";
import { useSendSettingsStore } from "../state/sendSettings";
import CheckBox from "./CheckBox";
import { MascotLoadingState } from "./MascotLoader";
import {
  Channel,
  type GuildRefs,
  IconAvatar,
  UserName,
  useChannelNames,
} from "./GuildRefs";
import Notice from "./Notice";

// Groups with more webhooks than this start collapsed, like a roleplay bot's hundreds.
const COLLAPSED_ROWS = 5;

const PEOPLE = "people";
const FOLLOWED = "followed";

const dateFormat = new Intl.DateTimeFormat(undefined, {
  month: "short",
  day: "numeric",
  year: "numeric",
});

export default function SettingsWebhooks() {
  const guildId = useSendSettingsStore((s) => s.guildId);
  const [showDeleted, setShowDeleted] = useState(false);

  const query = useGuildWebhooksQuery(guildId, showDeleted);
  const channels = useChannelNames(guildId);

  const data = query.data?.success ? query.data.data : null;

  const refs = useMemo<GuildRefs | null>(() => {
    if (!guildId) return null;
    return {
      guildId,
      users: new Map((data?.users ?? []).map((u) => [u.id, u])),
      channels,
    };
  }, [guildId, data, channels]);

  const groups = useMemo(
    () => (data ? groupWebhooks(data.webhooks) : []),
    [data],
  );
  const apps = useMemo(
    () => new Map((data?.apps ?? []).map((a) => [a.id, a])),
    [data],
  );

  if (!refs) return null;

  let body: ReactNode;
  if (query.isError) {
    body = <Notice tone="error">{`${query.error}`}</Notice>;
  } else if (query.data && !query.data.success) {
    body = <Notice tone="error">{query.data.error.message}</Notice>;
  } else if (!data) {
    body = <MascotLoadingState label="Loading webhooks" />;
  } else if (groups.length === 0) {
    body = (
      <div className="text-mist-500 text-sm text-center py-10">
        No webhooks to show. They show up here once one is created, edited, or
        deleted, or when you send through the bot.
      </div>
    );
  } else {
    body = (
      <div className="space-y-6">
        {groups.map(([key, webhooks]) => (
          <WebhookGroup
            key={key}
            groupKey={key}
            app={apps.get(key)}
            webhooks={webhooks}
            refs={refs}
          />
        ))}
      </div>
    );
  }

  return (
    <div className="bg-ink-700 rounded-lg p-5">
      <div className="flex flex-col gap-3 md:flex-row md:items-start md:justify-between mb-8">
        <div className="max-w-2xl">
          <h2 className="text-mist-100 text-lg font-semibold mb-3 flex items-center gap-2.5">
            <LinkIcon className="h-5 w-5 text-mist-300" />
            Webhooks
          </h2>
          <div className="text-mist-400 font-light text-sm">
            See every webhook in this server's channels and who created it.
            Webhooks a bot made are grouped under that bot. Only the server
            owner and administrators can see this list.
          </div>
        </div>
        <div className="flex items-center gap-2 flex-none">
          <CheckBox
            checked={showDeleted}
            onChange={setShowDeleted}
            label="Show deleted webhooks"
          />
          <button
            type="button"
            className="text-mist-300 text-sm cursor-pointer"
            onClick={() => setShowDeleted(!showDeleted)}
          >
            Show deleted
          </button>
        </div>
      </div>

      {body}
    </div>
  );
}

// Groups by who made the webhooks: people first, then followed channels, then each bot by its
// application ID, the busiest first.
function groupWebhooks(webhooks: GuildWebhookWire[]) {
  const groups = new Map<string, GuildWebhookWire[]>();
  for (const webhook of webhooks) {
    const key =
      webhook.type === 2 ? FOLLOWED : (webhook.application_id ?? PEOPLE);
    const group = groups.get(key);
    if (group) group.push(webhook);
    else groups.set(key, [webhook]);
  }

  const rank = (key: string) => (key === PEOPLE ? 0 : key === FOLLOWED ? 1 : 2);
  return [...groups].sort(
    ([a, aw], [b, bw]) => rank(a) - rank(b) || bw.length - aw.length,
  );
}

function WebhookGroup({
  groupKey,
  app,
  webhooks,
  refs,
}: {
  groupKey: string;
  app: GuildWebhookAppWire | undefined;
  webhooks: GuildWebhookWire[];
  refs: GuildRefs;
}) {
  const [expanded, setExpanded] = useState(false);
  const shown = expanded ? webhooks : webhooks.slice(0, COLLAPSED_ROWS);

  let name: string;
  let icon: ReactNode;
  if (groupKey === PEOPLE) {
    name = "Created by people";
    icon = <IconAvatar icon={UserIcon} />;
  } else if (groupKey === FOLLOWED) {
    name = "Followed announcement channels";
    icon = <IconAvatar icon={MegaphoneIcon} />;
  } else {
    name = app?.name ?? "Unknown bot";
    icon = app?.avatar_url ? (
      <img src={app.avatar_url} alt="" className="h-6 w-6 rounded-full" />
    ) : (
      <IconAvatar icon={UserIcon} />
    );
  }

  return (
    <section>
      <h3 className="flex items-start gap-2 mb-1">
        <div className="flex-none">{icon}</div>
        <span className="text-mist-100 font-medium">
          {name}{" "}
          <span className="text-mist-500 text-sm font-normal tabular-nums">
            {webhooks.length}
          </span>
        </span>
      </h3>
      <div className="divide-y divide-ink-600 md:ml-8">
        {shown.map((webhook) => (
          <WebhookRow key={webhook.id} webhook={webhook} refs={refs} />
        ))}
      </div>
      {webhooks.length > shown.length && (
        <button
          type="button"
          className="md:ml-8 mt-1 text-sm text-mist-400 hover:text-mist-100 cursor-pointer"
          onClick={() => setExpanded(true)}
        >
          Show all {webhooks.length}
        </button>
      )}
    </section>
  );
}

function WebhookRow({
  webhook,
  refs,
}: {
  webhook: GuildWebhookWire;
  refs: GuildRefs;
}) {
  // A bot's own webhooks are created by its user, which has the application's ID and which the
  // group already names. Apps like Zapier create them for the person who connected them.
  const creatorId =
    webhook.creator_id !== webhook.application_id ? webhook.creator_id : null;

  return (
    <div
      className={clsx(
        "flex items-start gap-3 py-2.5",
        webhook.deleted_at && "opacity-60",
      )}
    >
      <img
        src={webhook.avatar_url}
        alt=""
        className="h-6 w-6 rounded-full flex-none mt-0.5"
      />
      <div className="min-w-0 flex-1">
        <div className="text-mist-300 break-words">
          <span className="text-mist-100 font-medium">{webhook.name}</span> in{" "}
          <Channel id={webhook.channel_id} refs={refs} />
        </div>
        <div className="text-sm text-mist-500">
          {webhook.deleted_at ? (
            <time dateTime={webhook.deleted_at}>
              Deleted {dateFormat.format(new Date(webhook.deleted_at))}
            </time>
          ) : (
            <time dateTime={webhook.created_at}>
              Created {dateFormat.format(new Date(webhook.created_at))}
            </time>
          )}
          {creatorId && (
            <>
              {webhook.deleted_at ? ". Created by " : " by "}
              <UserName userId={creatorId} refs={refs} />
            </>
          )}
        </div>
      </div>
    </div>
  );
}
