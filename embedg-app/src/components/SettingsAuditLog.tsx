import {
  ArrowTopRightOnSquareIcon,
  TrashIcon,
  UserIcon,
} from "@heroicons/react/20/solid";
import { ClipboardDocumentListIcon } from "@heroicons/react/24/solid";
import { type ReactNode, useMemo, useState } from "react";
import { Link } from "react-router-dom";
import { useAuditLogQuery, useGuildRolesQuery } from "../api/queries";
import type {
  AuditLogEntryWire,
  AuditLogGrantWire,
  GuildUserWire,
} from "../api/wire";
import { useSendSettingsStore } from "../state/sendSettings";
import { colorIntToHex } from "../util/discord";
import {
  Channel,
  type GuildRefs,
  IconAvatar,
  UserAvatar,
  UserName,
  useChannelNames,
} from "./GuildRefs";
import { MascotLoadingState } from "./MascotLoader";
import Notice from "./Notice";
import { PERMISSIONS } from "./SettingsAccess";

const FILTERS = [
  { value: "", label: "Everything" },
  { value: "message", label: "Messages" },
  { value: "saved_message", label: "Saved messages" },
  { value: "scheduled_message", label: "Scheduled messages" },
  { value: "sticky_message", label: "Sticky messages" },
  { value: "form", label: "Forms" },
  { value: "custom_command", label: "Commands" },
  { value: "bot_profile", label: "Bot profile" },
  { value: "custom_bot", label: "Custom bot" },
  { value: "access", label: "Access" },
  { value: "webhook", label: "Webhooks" },
];

// What an entry is about, for the entries that read "{who} {verb} the {noun} {name}".
const NOUNS: Record<string, string> = {
  saved_message: "saved message",
  scheduled_message: "scheduled message",
  sticky_message: "sticky message",
  form: "form",
};

const VERBS: Record<string, string> = {
  created: "created",
  updated: "updated",
  deleted: "deleted",
  imported: "imported",
};

interface Lookups extends GuildRefs {
  roles: Map<string, { name: string; color: number }>;
}

export default function SettingsAuditLog() {
  const guildId = useSendSettingsStore((s) => s.guildId);
  const [entity, setEntity] = useState("");

  const log = useAuditLogQuery(guildId, entity);
  const channels = useChannelNames(guildId);
  const { data: roles } = useGuildRolesQuery(guildId);

  const refs = useMemo<Lookups | null>(() => {
    if (!guildId) return null;
    const users = new Map<string, GuildUserWire>();
    for (const page of log.data?.pages ?? []) {
      if (!page.success) continue;
      for (const user of page.data.users) users.set(user.id, user);
    }
    return {
      guildId,
      users,
      channels,
      roles: new Map(roles?.success ? roles.data.map((r) => [r.id, r]) : []),
    };
  }, [guildId, log.data, channels, roles]);

  const days = useMemo(
    () =>
      groupByDay(
        (log.data?.pages ?? []).flatMap((p) =>
          p.success ? p.data.entries : [],
        ),
      ),
    [log.data],
  );

  if (!refs) return null;

  const firstPage = log.data?.pages[0];

  let body: ReactNode;
  if (log.isError) {
    body = <Notice tone="error">{`${log.error}`}</Notice>;
  } else if (firstPage && !firstPage.success) {
    body = <Notice tone="error">{firstPage.error.message}</Notice>;
  } else if (!firstPage) {
    body = <MascotLoadingState label="Loading the audit log" />;
  } else if (days.length === 0) {
    body = (
      <div className="text-mist-500 text-sm text-center py-10">
        Nothing happened in the last {firstPage.data.days} days.
      </div>
    );
  } else {
    body = (
      <div className="space-y-6">
        {days.map((day) => (
          <section key={day.label}>
            <h3 className="text-xs font-semibold uppercase tracking-wide text-mist-500 mb-1">
              {day.label}
            </h3>
            <div className="divide-y divide-ink-600">
              {day.entries.map((entry) => (
                <AuditLogEntry
                  key={entryKey(entry)}
                  entry={entry}
                  refs={refs}
                />
              ))}
            </div>
          </section>
        ))}
      </div>
    );
  }

  return (
    <div className="bg-ink-700 rounded-lg p-5">
      <div className="flex flex-col gap-3 md:flex-row md:items-start md:justify-between mb-8">
        <div className="max-w-2xl">
          <h2 className="text-mist-100 text-lg font-semibold mb-3 flex items-center gap-2.5">
            <ClipboardDocumentListIcon className="h-5 w-5 text-mist-300" />
            Audit Log
          </h2>
          <div className="text-mist-400 font-light text-sm">
            See who sent, edited, or changed what with Embed Generator in this
            server, and which webhooks were created or deleted in Discord. Only
            the server owner and administrators can see it. Members with Manage
            Messages or Manage Webhooks can still check a single message. In
            Discord, they open its Apps menu and pick Who Sent This.
            {firstPage?.success && (
              <>
                {" "}
                It shows the last {firstPage.data.days} days
                {firstPage.data.days < firstPage.data.premium_days ? (
                  <>
                    , or {firstPage.data.premium_days} with{" "}
                    <Link
                      to="/premium"
                      className="text-azure-400 hover:underline"
                    >
                      Premium
                    </Link>
                    .
                  </>
                ) : (
                  "."
                )}
              </>
            )}
          </div>
        </div>
        <select
          aria-label="Show"
          className="bg-ink-900 rounded-lg px-3 h-10 text-white cursor-pointer flex-none"
          value={entity}
          onChange={(e) => setEntity(e.target.value)}
        >
          {FILTERS.map((f) => (
            <option key={f.value} value={f.value}>
              {f.label}
            </option>
          ))}
        </select>
      </div>

      {body}

      {log.hasNextPage && (
        <div className="flex justify-center mt-6">
          <button
            type="button"
            className="px-3 py-2 rounded-lg bg-ink-500 hover:bg-ink-600 text-white cursor-pointer disabled:opacity-50"
            onClick={() => log.fetchNextPage()}
            disabled={log.isFetchingNextPage}
          >
            Show older
          </button>
        </div>
      )}
    </div>
  );
}

// Entries come newest first, so each day is a run of them.
function groupByDay(entries: AuditLogEntryWire[]) {
  const days: { label: string; entries: AuditLogEntryWire[] }[] = [];
  for (const entry of entries) {
    const label = dayLabel(new Date(entry.created_at));
    const last = days[days.length - 1];
    if (last?.label === label) last.entries.push(entry);
    else days.push({ label, entries: [entry] });
  }
  return days;
}

function dayLabel(date: Date) {
  const today = new Date();
  const yesterday = new Date();
  yesterday.setDate(today.getDate() - 1);
  if (date.toDateString() === today.toDateString()) return "Today";
  if (date.toDateString() === yesterday.toDateString()) return "Yesterday";
  return date.toLocaleDateString(undefined, {
    weekday: "long",
    month: "long",
    day: "numeric",
  });
}

// Entries have no ID of their own. Two with the same time, kind and target are the same entry.
function entryKey(entry: AuditLogEntryWire) {
  const target =
    entry.target_id ?? entry.message_id ?? entry.webhook_id ?? entry.user_id;
  return `${entry.created_at}:${entry.entity}:${entry.action}:${target}`;
}

function AuditLogEntry({
  entry,
  refs,
}: {
  entry: AuditLogEntryWire;
  refs: Lookups;
}) {
  const createdAt = new Date(entry.created_at);
  const messageUrl =
    entry.channel_id && entry.message_id
      ? `https://discord.com/channels/${refs.guildId}/${entry.channel_id}/${entry.message_id}`
      : null;

  return (
    <div className="flex items-start gap-3 py-2.5">
      <div className="pt-0.5 flex-none">
        {entry.user_id ? (
          <UserAvatar userId={entry.user_id} refs={refs} />
        ) : (
          <IconAvatar
            icon={entry.action === "deleted" ? TrashIcon : UserIcon}
          />
        )}
      </div>
      <div className="min-w-0 flex-1">
        <div className="text-mist-300 break-words">{describe(entry, refs)}</div>
        {entry.entity === "access" && (
          <AccessChanges entry={entry} refs={refs} />
        )}
        {messageUrl && (
          <a
            href={messageUrl}
            target="_blank"
            rel="noreferrer"
            className="inline-flex items-center gap-1 text-sm text-mist-500 hover:text-mist-100"
          >
            Jump to message
            <ArrowTopRightOnSquareIcon className="h-3.5 w-3.5" />
          </a>
        )}
      </div>
      <time
        dateTime={entry.created_at}
        title={createdAt.toLocaleString()}
        className="text-sm text-mist-500 flex-none pt-0.5 tabular-nums"
      >
        {createdAt.toLocaleTimeString(undefined, {
          hour: "numeric",
          minute: "2-digit",
        })}
      </time>
    </div>
  );
}

function describe(entry: AuditLogEntryWire, refs: Lookups): ReactNode {
  const who = entry.user_id ? (
    <UserName userId={entry.user_id} refs={refs} />
  ) : (
    "Someone"
  );
  const channel = entry.channel_id ? (
    <Channel id={entry.channel_id} refs={refs} />
  ) : (
    "a channel"
  );
  const name = <span className="text-mist-100">{entry.name}</span>;

  switch (entry.entity) {
    case "message": {
      const verb = entry.action === "edited" ? "edited" : "sent";
      switch (entry.source) {
        case "embed_command":
          return (
            <>
              {who} {verb} a message in {channel} with /embed
            </>
          );
        case "scheduled_message":
          return (
            <>
              {who}'s scheduled message{" "}
              {verb === "sent" ? "was sent" : "edited its message"} in {channel}
            </>
          );
        case "scheduled_test":
          return (
            <>
              {who} sent a test of a scheduled message in {channel}
            </>
          );
        default:
          return (
            <>
              {who} {verb} a message in {channel}
            </>
          );
      }
    }
    case "saved_message":
    case "scheduled_message":
    case "sticky_message":
    case "form":
      return (
        <>
          {who} {VERBS[entry.action] ?? "changed"} the {NOUNS[entry.entity]}{" "}
          {name}
        </>
      );
    case "custom_command":
      if (entry.action === "deployed") {
        const count = entry.count ?? 0;
        return (
          <>
            {who} deployed {count === 1 ? "1 command" : `${count} commands`} to
            Discord
          </>
        );
      }
      return (
        <>
          {who} {VERBS[entry.action] ?? "changed"} the command{" "}
          <span className="text-mist-100">/{entry.name}</span>
        </>
      );
    case "custom_bot":
      switch (entry.action) {
        case "configured":
          return (
            <>
              {who} set up the custom bot {name}
            </>
          );
        case "presence_updated":
          return <>{who} changed the custom bot's status</>;
        default:
          return <>{who} disabled the custom bot</>;
      }
    case "bot_profile":
      return entry.action === "deleted" ? (
        <>{who} reset the bot's profile</>
      ) : (
        <>{who} changed the bot's profile</>
      );
    case "access":
      return <>{who} changed who has access</>;
    case "webhook":
      if (entry.action === "created") {
        return (
          <>
            {who} created the webhook {name} in {channel}
          </>
        );
      }
      return (
        <>
          The webhook {name} in {channel} was deleted
        </>
      );
    default:
      return <>{who} made a change</>;
  }
}

function AccessChanges({
  entry,
  refs,
}: {
  entry: AuditLogEntryWire;
  refs: Lookups;
}) {
  if (entry.added.length === 0 && entry.removed.length === 0) {
    return (
      <div className="text-mist-500 text-sm">
        Saved the default settings without changes
      </div>
    );
  }

  const list = (grants: AuditLogGrantWire[]) =>
    grants.map((g) => (
      <Grant key={`${g.type}:${g.target_id}`} grant={g} refs={refs} />
    ));

  return (
    <div className="text-mist-500 text-sm space-y-1 mt-1">
      {entry.added.length > 0 && (
        <div className="flex flex-wrap items-center gap-1.5">
          Added {list(entry.added)}
        </div>
      )}
      {entry.removed.length > 0 && (
        <div className="flex flex-wrap items-center gap-1.5">
          Removed {list(entry.removed)}
        </div>
      )}
    </div>
  );
}

function Grant({ grant, refs }: { grant: AuditLogGrantWire; refs: Lookups }) {
  if (grant.type === "user") {
    return <UserName userId={grant.target_id} refs={refs} />;
  }
  if (grant.type === "role") {
    const role = refs.roles.get(grant.target_id);
    if (!role) return <span>a deleted role</span>;
    return (
      <span
        className="rounded px-1 font-medium bg-ink-600 text-mist-300"
        style={{ color: role.color ? colorIntToHex(role.color) : undefined }}
      >
        @{role.name}
      </span>
    );
  }
  return (
    <span className="rounded px-1.5 bg-ink-600 text-mist-300">
      {PERMISSIONS.find((p) => p.value === grant.target_id)?.label ??
        "Unknown permission"}
    </span>
  );
}
