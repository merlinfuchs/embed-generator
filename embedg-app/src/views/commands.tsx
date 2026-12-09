import {
  useCustomCmmandsQuery,
  useGuildsQuery,
  useUserQuery,
} from "../api/queries";
import { MascotLoadingState } from "../components/MascotLoader";
import LogginSuggest from "../components/LoginSuggest";
import { useSendSettingsStore } from "../state/sendSettings";
import { usePremiumGuildFeatures } from "../util/premium";
import CustomCommand from "../components/CustomCommand";
import CustomCommandCreate from "../components/CustomCommandCreate";
import { SparklesIcon } from "@heroicons/react/24/solid";
import { useState } from "react";
import { useCustomCommandsDeployMutation } from "../api/mutations";
import { parseISO } from "date-fns";
import clsx from "clsx";
import { AutoAnimate } from "../util/autoAnimate";
import { useToasts } from "../util/toasts";
import PremiumSuggest from "../components/PremiumSuggest";
import LimitButton from "../components/LimitButton";
import PageHeader from "../components/PageHeader";

export default function CommandsView() {
  const { data: user } = useUserQuery();
  const createToast = useToasts((s) => s.create);

  const [create, setCreate] = useState(false);

  const guildId = useSendSettingsStore((s) => s.guildId);
  const features = usePremiumGuildFeatures();

  const guildsQuery = useGuildsQuery();
  const commandsQuery = useCustomCmmandsQuery(guildId);
  const commandCount = commandsQuery.data?.success
    ? commandsQuery.data.data.length
    : 0;

  const guildFeatures = usePremiumGuildFeatures(guildId);
  const maxCommands = guildFeatures?.max_custom_commands || 0;

  const deployMutation = useCustomCommandsDeployMutation();

  const hasUndeployedChanges =
    commandsQuery.data?.success &&
    commandsQuery.data.data.some(
      (cmd) =>
        !cmd.deployed_at ||
        parseISO(cmd.updated_at) > parseISO(cmd.deployed_at),
    );

  function deploy() {
    if (!guildId || !hasUndeployedChanges) return;

    deployMutation.mutate(
      {
        guildId,
      },
      {
        onSuccess: (res) => {
          if (res.success) {
            commandsQuery.refetch();
          } else {
            createToast({
              title: "Failed to deploy commands",
              message: res.error.message,
              type: "error",
            });
          }
        },
      },
    );
  }

  const commands = commandsQuery.data?.success ? commandsQuery.data.data : [];

  return (
    <div className="overflow-y-auto w-full">
      <div className="flex flex-col max-w-5xl mx-auto px-4 w-full my-5 lg:my-10">
        <PageHeader
          title="Custom Commands"
          icon={<SparklesIcon className="h-5 w-5 text-amber-300" />}
          count={`${commandCount} / ${maxCommands}`}
        >
          You can create custom commands to add more functionality to your
          custom bot. Set up a custom bot first in the Bot Profile tab of Server
          Settings. It's available to servers with Premium.
        </PageHeader>
        {user?.success ? (
          guildsQuery.isLoading || commandsQuery.isLoading ? (
            <MascotLoadingState label="Loading commands" />
          ) : features?.max_custom_commands ? (
            <div className="space-y-5 mb-8">
              <AutoAnimate className="space-y-5 overflow-y-auto">
                {commands.map((cmd) => (
                  <CustomCommand cmd={cmd} key={cmd.id} />
                ))}
                {(commands.length === 0 || create) && (
                  <CustomCommandCreate
                    setCreate={setCreate}
                    cancelable={commands.length !== 0}
                  />
                )}
              </AutoAnimate>
              <div className="flex space-x-3 justify-end">
                <button
                  className={clsx(
                    "px-3 py-2 rounded-lg text-white",
                    hasUndeployedChanges
                      ? "bg-azure-500 hover:bg-azure-400"
                      : "bg-ink-900 cursor-not-allowed",
                  )}
                  onClick={deploy}
                >
                  Deploy Commands
                </button>
                <LimitButton
                  limit="max_custom_commands"
                  features={guildFeatures}
                  count={commands.length}
                  className="px-3 py-2 rounded-lg border-2 border-white/15 hover:bg-white/5 hover:border-white/30 cursor-pointer"
                  onClick={() => setCreate(true)}
                >
                  New Command
                </LimitButton>
              </div>
            </div>
          ) : (
            <PremiumSuggest alwaysExpanded={true} />
          )
        ) : (
          <LogginSuggest alwaysExpanded={true} />
        )}
      </div>
    </div>
  );
}
