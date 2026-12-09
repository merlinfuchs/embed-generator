import clsx from "clsx";
import { useEffect } from "react";
import {
  Navigate,
  NavLink,
  useParams,
  useSearchParams,
} from "react-router-dom";
import { useGuildsQuery, useUserQuery } from "../api/queries";
import LogginSuggest from "../components/LoginSuggest";
import PageHeader from "../components/PageHeader";
import SettingsAccess from "../components/SettingsAccess";
import SettingsAuditLog from "../components/SettingsAuditLog";
import SettingsBotProfile from "../components/SettingsBotProfile";
import SettingsWebhooks from "../components/SettingsWebhooks";
import { useSendSettingsStore } from "../state/sendSettings";

const TABS = [
  { path: "access", label: "Access", element: <SettingsAccess /> },
  { path: "audit-log", label: "Audit Log", element: <SettingsAuditLog /> },
  { path: "webhooks", label: "Webhooks", element: <SettingsWebhooks /> },
  {
    path: "bot-profile",
    label: "Bot Profile",
    element: <SettingsBotProfile />,
  },
];

export default function SettingsView() {
  const { tab } = useParams();
  const { data: user } = useUserQuery();
  const { data: guilds } = useGuildsQuery();
  const guildId = useSendSettingsStore((s) => s.guildId);
  const setGuildId = useSendSettingsStore((s) => s.setGuildId);
  const [searchParams, setSearchParams] = useSearchParams();

  // Links from the bot name the server, like /settings/audit-log?guild=123. A server the user
  // can't manage is dropped again once the server list loads. Logged out, the server list fails,
  // so the param waits in the URL, which the login link keeps.
  const linkedGuildId = searchParams.get("guild");
  const loggedIn = !!user?.success;
  useEffect(() => {
    if (!linkedGuildId || !loggedIn) return;
    setGuildId(linkedGuildId);
    setSearchParams(
      (prev) => {
        const params = new URLSearchParams(prev);
        params.delete("guild");
        return params;
      },
      { replace: true },
    );
  }, [linkedGuildId, loggedIn, setGuildId, setSearchParams]);

  const guild = guilds?.success
    ? guilds.data.find((g) => g.id === guildId)
    : undefined;

  // The custom bot moved into the Bot Profile tab. Bookmarks of its old tab land there.
  if (tab === "custom-bot")
    return (
      <Navigate
        replace
        to={{
          pathname: "/settings/bot-profile",
          search: searchParams.toString(),
        }}
      />
    );
  const current = TABS.find((t) => t.path === tab);
  if (!current) return <Navigate replace to="/settings/access" />;

  return (
    <div className="overflow-y-auto w-full">
      <div className="max-w-5xl w-full mx-auto px-4 my-5 lg:my-10">
        <PageHeader title="Server Settings">
          {guild
            ? `Settings for ${guild.name}. They apply to everyone who manages the server here.`
            : "Settings for the selected server. They apply to everyone who manages the server here."}
        </PageHeader>
        {user?.success ? (
          <>
            {/* The line under the tabs is an inset shadow, so the active tab's border can cover it
                without overflowing the bar, which scrolls sideways on phones. */}
            <nav className="flex gap-1 mb-5 overflow-x-auto overflow-y-hidden shadow-[inset_0_-1px_0_var(--color-ink-600)]">
              {TABS.map((t) => (
                <NavLink
                  key={t.path}
                  to={`/settings/${t.path}`}
                  className={({ isActive }) =>
                    clsx(
                      "px-3 py-2 border-b-2 whitespace-nowrap transition-colors",
                      isActive
                        ? "border-azure-400 text-mist-100"
                        : "border-transparent text-mist-400 hover:text-mist-100",
                    )
                  }
                >
                  {t.label}
                </NavLink>
              ))}
            </nav>
            {current.element}
          </>
        ) : (
          <LogginSuggest alwaysExpanded={true} />
        )}
      </div>
    </div>
  );
}
