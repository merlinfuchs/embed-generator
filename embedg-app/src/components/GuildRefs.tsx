import { UserIcon } from "@heroicons/react/20/solid";
import clsx from "clsx";
import { useMemo } from "react";
import { useGuildChannelsQuery, useGuildUserQuery } from "../api/queries";
import type { GuildUserWire } from "../api/wire";
import { useToasts } from "../util/toasts";

// People and channels referenced in the Audit Log and the Webhooks tab of Server Settings.

// Looks like a channel mention in Discord, so channels read as such at a glance.
export const mentionClass =
  "rounded px-0.5 font-medium bg-blurple/30 text-[#e3e7f8] whitespace-nowrap";

export interface GuildRefs {
  guildId: string;
  // People who logged in to Embed Generator before, so their names are known.
  users: Map<string, GuildUserWire>;
  // Null until the server's channels have loaded.
  channels: Map<string, string> | null;
}

export function Channel({ id, refs }: { id: string; refs: GuildRefs }) {
  const name = refs.channels?.get(id);
  // The list has no archived threads, so a missing channel may only be archived.
  if (!name) {
    return <>{refs.channels ? "a deleted or archived channel" : "a channel"}</>;
  }
  return (
    <a
      href={`https://discord.com/channels/${refs.guildId}/${id}`}
      target="_blank"
      rel="noreferrer"
      className={clsx(mentionClass, "hover:bg-blurple/60")}
    >
      #{name}
    </a>
  );
}

export function IconAvatar({ icon: Icon }: { icon: typeof UserIcon }) {
  return (
    <div className="h-6 w-6 rounded-full bg-ink-600 flex items-center justify-center">
      <Icon className="h-3.5 w-3.5 text-mist-400" />
    </div>
  );
}

// The user if the server knows them by name or someone looked them up before, otherwise null.
function useUser(userId: string, refs: GuildRefs) {
  const query = useGuildUserQuery(refs.guildId, userId);
  const known = refs.users.get(userId);
  return {
    user: known ?? (query.data?.success ? query.data.data : null),
    query,
  };
}

export function UserAvatar({
  userId,
  refs,
}: {
  userId: string;
  refs: GuildRefs;
}) {
  const { user } = useUser(userId, refs);
  if (!user) return <IconAvatar icon={UserIcon} />;
  return <img src={user.avatar_url} alt="" className="h-6 w-6 rounded-full" />;
}

// Shows the ID until someone clicks it, since each lookup is a request to Discord.
export function UserName({
  userId,
  refs,
}: {
  userId: string;
  refs: GuildRefs;
}) {
  const createToast = useToasts((s) => s.create);
  const { user, query } = useUser(userId, refs);

  if (user) {
    return <span className="text-mist-100 font-medium">{user.name}</span>;
  }

  function lookUp() {
    query.refetch().then(({ data }) => {
      if (data && !data.success) {
        createToast({
          title: "Couldn't look up this user",
          message: data.error.message,
          type: "error",
        });
      }
    });
  }

  return (
    <button
      type="button"
      className="text-mist-400 tabular-nums underline decoration-dotted underline-offset-4 cursor-pointer hover:text-mist-100 disabled:cursor-wait"
      title="Show who this is"
      onClick={lookUp}
      disabled={query.isFetching}
    >
      {userId}
    </button>
  );
}

// The server's channel names by ID, null until they've loaded, for GuildRefs.channels.
export function useChannelNames(guildId: string | null) {
  const { data } = useGuildChannelsQuery(guildId);
  return useMemo(
    () =>
      data?.success ? new Map(data.data.map((c) => [c.id, c.name])) : null,
    [data],
  );
}
