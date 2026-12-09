import { useCustomBotQuery } from "../api/queries";
import { useSendSettingsStore } from "../state/sendSettings";
import {
  CheckCircleIcon,
  SparklesIcon,
  XCircleIcon,
} from "@heroicons/react/24/solid";
import { userAvatarUrl } from "../discord/cdn";
import { useEffect, useState } from "react";
import { usePremiumGuildFeatures } from "../util/premium";
import {
  useCustomBotConfigureMutation,
  useCustomBotDisableMutation,
  useCustomBotUpdatePresenceMutation,
} from "../api/mutations";
import { useToasts } from "../util/toasts";
import ConfirmModal from "./ConfirmModal";
import PremiumSuggest from "./PremiumSuggest";
import clsx from "clsx";

// The dot on the bot's avatar for each status it can have.
const statusDotColors = {
  online: "bg-green",
  idle: "bg-yellow",
  dnd: "bg-red",
  invisible: "bg-mist-500",
};

export default function SettingsCustomBot() {
  const guildId = useSendSettingsStore((s) => s.guildId);
  const createToast = useToasts((s) => s.create);

  const { data: customBot, refetch } = useCustomBotQuery(guildId);
  const customBotAllowed = usePremiumGuildFeatures()?.custom_bot;

  const [confiure, setConfigure] = useState(false);
  const [disableModal, setDisableModal] = useState(false);

  const [token, setToken] = useState("");

  const [status, setStatus] = useState<keyof typeof statusDotColors>("online");
  const [customStatus, setCustomStatus] = useState<string | null>(null);

  useEffect(() => {
    if (!customBot?.success) return;

    setStatus(customBot.data.gateway_status as any);
    setCustomStatus(customBot.data.gateway_activity_state);
  }, [customBot]);

  const configureMutation = useCustomBotConfigureMutation();
  const disableMutation = useCustomBotDisableMutation();

  function save() {
    if (!token || !guildId) return;

    configureMutation.mutate(
      {
        guildId,
        req: { token },
      },
      {
        onSuccess: (res) => {
          setToken("");
          if (res.success) {
            setConfigure(false);
            refetch();
          } else {
            createToast({
              title: "Something went wrong",
              message: res.error.message || "Unknown Error",
              type: "error",
            });
          }
        },
      },
    );
  }

  function disable() {
    if (!guildId) return;

    disableMutation.mutate(
      { guildId },
      {
        onSuccess: (res) => {
          if (res.success) {
            refetch();
          } else {
            createToast({
              title: "Something went wrong",
              message: res.error.message || "Unknown Error",
              type: "error",
            });
          }
          setDisableModal(false);
        },
      },
    );
  }

  const updatePresenceMutation = useCustomBotUpdatePresenceMutation();

  function updateStatus() {
    if (!guildId) return;

    updatePresenceMutation.mutate(
      {
        guildId,
        req: {
          gateway_status: status,
          gateway_activity_type: customStatus ? 4 : undefined,
          gateway_activity_name: customStatus || undefined,
          gateway_activity_state: customStatus || undefined,
        },
      },
      {
        onSuccess: (res) => {
          if (!res.success) {
            createToast({
              title: "Something went wrong",
              message: res.error.message || "Unknown Error",
              type: "error",
            });
          } else {
            setStatus(res.data.gateway_status as any);
            setCustomStatus(res.data.gateway_activity_state || null);
            createToast({
              title: "Updated Status",
              message:
                "It may take up to 30 seconds until the update takes affect",
              type: "success",
            });
          }
        },
      },
    );
  }

  return (
    <div className="bg-ink-700 rounded-lg p-5">
      <h2 className="text-mist-100 text-lg font-semibold mb-3 flex items-center gap-2.5">
        <SparklesIcon className="h-5 w-5 text-amber-300" />
        Custom Bot
      </h2>
      <div className="text-mist-400 font-light text-sm mb-6">
        This is your own bot, with its name and avatar in every server. It
        replies to buttons, select menus, and custom commands here instead of
        Embed Generator. The bot profile above only changes Embed Generator.
      </div>
      {!customBot?.success || confiure ? (
        customBotAllowed ? (
          <div>
            <div className="text-lg font-medium text-mist-300 mb-1">
              Bot Token
            </div>
            <div className="text-mist-400 font-light text-sm mb-5">
              You get the token by creating a bot in the Discord Developer
              Portal.
            </div>
            <input
              type="password"
              className="px-3 py-2 bg-ink-900 w-full rounded-lg mb-10 focus:outline-none text-mist-300"
              value={token}
              onChange={(e) => setToken(e.target.value)}
            />
            <div className="flex justify-end space-x-3">
              <button
                className="px-3 py-2 rounded-lg bg-azure-500 hover:bg-azure-500 cursor-pointer text-white"
                onClick={save}
              >
                Save
              </button>
            </div>
          </div>
        ) : (
          <PremiumSuggest />
        )
      ) : (
        <div>
          <div className="mb-10">
            <div className="flex justify-between mb-10">
              <div className="flex items-center space-x-3">
                <div className="relative">
                  <img
                    src={userAvatarUrl({
                      id: customBot.data.user_id,
                      avatar: customBot.data.user_avatar,
                      discriminator: customBot.data.user_discriminator,
                    })}
                    alt=""
                    className="h-14 w-14 rounded-full shadow"
                  />
                  <div
                    className="h-5 w-5 bg-ink-700 rounded-full absolute right-0 bottom-0 flex items-center justify-center"
                    title="Change Status"
                  >
                    <div
                      className={clsx(
                        "h-3 w-3 rounded-full",
                        statusDotColors[status] ?? "bg-mist-500",
                      )}
                    ></div>
                  </div>
                </div>
                <div>
                  <div className="text-xl text-mist-300">
                    {customBot.data.user_name}
                  </div>
                  <div className="text-mist-500 text-sm">
                    {customBot.data.user_id}
                  </div>
                </div>
              </div>
            </div>
          </div>
          <div className="flex flex-col text-mist-300 space-y-5 mb-10">
            {customBot.data.plan_paused && (
              <div className="flex items-center space-x-2">
                <XCircleIcon className="h-6 w-6 text-red flex-none" />
                <div>
                  The bot is paused because this server no longer has Premium.
                  It starts again on its own when you renew.
                </div>
              </div>
            )}
            <div className="flex items-center space-x-2">
              {customBot.data.token_valid ? (
                <>
                  <CheckCircleIcon className="h-6 w-6 text-green" />
                  <div>The bot token is valid</div>
                </>
              ) : (
                <>
                  <XCircleIcon className="h-6 w-6 text-red" />
                  <div>The bot token is invalid</div>
                </>
              )}
            </div>
            <div className="flex items-center space-x-2">
              {customBot.data.is_member ? (
                <>
                  <CheckCircleIcon className="h-6 w-6 text-green" />
                  <div>The bot has been added to your server</div>
                </>
              ) : (
                <>
                  <XCircleIcon className="h-6 w-6 text-red" />
                  <div>The bot hasn't been added to your server</div>
                </>
              )}
            </div>
            <div className="flex items-center space-x-2">
              {customBot.data.has_permissions ? (
                <>
                  <CheckCircleIcon className="h-6 w-6 text-green" />
                  <div>The bot has Manage Webhooks permissions</div>
                </>
              ) : (
                <>
                  <XCircleIcon className="h-6 w-6 text-red" />
                  <div>The bot doesn't have Manage Webhooks permissions</div>
                </>
              )}
            </div>
            <div className="flex items-center space-x-2">
              {customBot.data.handled_first_interaction ? (
                <>
                  <CheckCircleIcon className="h-6 w-6 text-green" />
                  <div>
                    The bot has handled its first interaction and is ready to go
                  </div>
                </>
              ) : (
                <>
                  <XCircleIcon className="h-6 w-6 text-red" />
                  <div>
                    The bot hasn't handled an interaction yet, so it isn't
                    confirmed working
                  </div>
                </>
              )}
            </div>
          </div>
          <div className="mb-10">
            <div className="text-lg font-medium text-mist-300 mb-1">
              Invite the Bot
            </div>
            <div className="text-mist-400 font-light text-sm mb-5">
              Click below to invite the bot to your server. Make sure to give it
              Manage Webhook permissions.
            </div>
            <a
              href={customBot.data.invite_url}
              target="_blank"
              className="bg-azure-500 hover:bg-azure-400 px-3 py-2 rounded-lg text-white"
              rel="noopener"
            >
              Invite Bot
            </a>
          </div>
          <div className="mb-10">
            <div className="text-lg font-medium text-mist-300 mb-1">
              Custom Status
            </div>
            <div className="text-mist-400 font-light text-sm mb-5">
              You can set the online status and a custom status message for your
              bot to give it your personal touch.
            </div>
            <div className="flex space-x-3">
              <select
                className="px-3 py-2 rounded-lg bg-ink-900 text-mist-300"
                value={status}
                onChange={(e) => setStatus(e.target.value as any)}
              >
                <option value="online">Online</option>
                <option value="idle">Idle</option>
                <option value="dnd">Do Not Disturb</option>
                <option value="invisible">Invisible</option>
              </select>
              <input
                className="px-3 py-2 bg-ink-900 rounded-lg focus:outline-none text-mist-300"
                placeholder="Custom Status"
                value={customStatus || ""}
                onChange={(e) => setCustomStatus(e.target.value || null)}
                maxLength={128}
              />
              <button
                onClick={() => updateStatus()}
                className="bg-ink-600 rounded-lg px-3 py-2 text-white hover:bg-ink-600 flex-none"
              >
                Save
              </button>
            </div>
          </div>
          <div className="mb-10">
            <div className="text-lg font-medium text-mist-300 mb-1">
              Interaction Endpoint
            </div>
            <div className="text-mist-400 font-light text-sm mb-5">
              To increase the speed and reliability of your bot, you can set the
              Interaction Endpoint URL in the Discord Developer Portal:
            </div>
            <input
              type="url"
              readOnly
              value={customBot.data.interaction_endpoint_url}
              className="bg-ink-900 px-3 py-2 rounded-lg w-full focus:outline-none text-white mb-5"
            />
            <a
              href={`https://discord.com/developers/applications/${customBot.data.application_id}/information`}
              target="_blank"
              className="bg-azure-500 hover:bg-azure-400 px-3 py-2 rounded-lg text-white"
              rel="noopener"
            >
              Open Developer Portal
            </a>
          </div>
          <div className="flex justify-end space-x-3">
            <button
              className="px-3 py-2 rounded-lg border-2 border-red/70 hover:bg-red hover:border-red transition-colors cursor-pointer text-white"
              onClick={() => setDisableModal(true)}
            >
              Disable
            </button>
            <button
              className="px-3 py-2 rounded-lg border-2 border-white/15 hover:bg-white/5 hover:border-white/30 transition-colors cursor-pointer text-white"
              onClick={() => setConfigure(true)}
            >
              Change Token
            </button>
          </div>
        </div>
      )}
      {disableModal && (
        <ConfirmModal
          title="Are you sure that you want to disable the custom bot?"
          subTitle="Your commands and components will stop working until you set a bot up again."
          pending={disableMutation.isPending}
          onClose={() => setDisableModal(false)}
          onConfirm={disable}
        />
      )}
    </div>
  );
}
