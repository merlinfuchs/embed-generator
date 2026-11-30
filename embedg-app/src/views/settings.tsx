import { useGuildsQuery, useUserQuery } from "../api/queries";
import LogginSuggest from "../components/LoginSuggest";
import PageHeader from "../components/PageHeader";
import SettingsCustomBot from "../components/SettingsCustomBot";
import { useSendSettingsStore } from "../state/sendSettings";
import SettingsAccess from "../components/SettingsAccess";

export default function SettingsView() {
  const { data: user } = useUserQuery();
  const { data: guilds } = useGuildsQuery();
  const guildId = useSendSettingsStore((s) => s.guildId);
  const guild = guilds?.success
    ? guilds.data.find((g) => g.id === guildId)
    : undefined;

  return (
    <div className="overflow-y-auto w-full">
      <div className="max-w-5xl w-full mx-auto px-4 my-5 lg:my-10">
        <PageHeader title="Server Settings">
          {guild
            ? `Settings for ${guild.name}. They apply to everyone who manages the server here.`
            : "Settings for the selected server. They apply to everyone who manages the server here."}
        </PageHeader>
        {user?.success ? (
          <div className="space-y-10">
            <SettingsAccess />
            <SettingsCustomBot />
          </div>
        ) : (
          <LogginSuggest alwaysExpanded={true} />
        )}
      </div>
    </div>
  );
}
