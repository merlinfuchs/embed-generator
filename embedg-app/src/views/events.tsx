import { SparklesIcon } from "@heroicons/react/24/solid";
import { useState } from "react";
import { Link } from "react-router-dom";
import {
  useCustomBotQuery,
  useEventTriggersQuery,
  useUserQuery,
} from "../api/queries";
import EventTrigger from "../components/EventTrigger";
import EventTriggerForm from "../components/EventTriggerForm";
import LimitButton from "../components/LimitButton";
import LogginSuggest from "../components/LoginSuggest";
import { MascotLoadingState } from "../components/MascotLoader";
import Notice from "../components/Notice";
import PageHeader from "../components/PageHeader";
import PremiumSuggest from "../components/PremiumSuggest";
import { useSendSettingsStore } from "../state/sendSettings";
import { AutoAnimate } from "../util/autoAnimate";
import { usePremiumGuildFeatures } from "../util/premium";

export default function EventTriggersView() {
  const { data: user } = useUserQuery();
  const guildId = useSendSettingsStore((s) => s.guildId);
  const query = useEventTriggersQuery(guildId);
  const triggers = query.data?.success ? query.data.data : [];

  const features = usePremiumGuildFeatures(guildId);
  const maxTriggers = features?.max_event_triggers ?? 0;

  // The main bot can't see members join and leave, only the server's own bot can.
  const customBotQuery = useCustomBotQuery(maxTriggers ? guildId : null);
  const customBot = customBotQuery.data?.success
    ? customBotQuery.data.data
    : null;
  const needsCustomBot =
    !customBotQuery.isLoading && (!customBot || !customBot.token_valid);

  const [create, setCreate] = useState(false);

  return (
    <div className="overflow-y-auto w-full">
      <div className="flex flex-col max-w-5xl mx-auto px-4 w-full my-5 lg:my-10">
        <PageHeader
          title="Event Triggers"
          icon={<SparklesIcon className="h-5 w-5 text-amber-300" />}
          count={`${triggers.length} / ${maxTriggers}`}
        >
          An event trigger sends a saved message when something happens in your
          server. Welcome new members when they join, or say goodbye when they
          leave. Your custom bot sends them, so it needs the Server Members
          Intent turned on in the Discord Developer Portal.
        </PageHeader>
        {user?.success ? (
          query.isLoading || (guildId && !features) ? (
            <MascotLoadingState label="Loading event triggers" />
          ) : maxTriggers ? (
            <div className="space-y-5 mb-8">
              {needsCustomBot && (
                <Notice
                  tone="warning"
                  action={
                    <Link
                      to="/settings"
                      className="flex-none px-3 py-1.5 rounded-md bg-amber-400/15 hover:bg-amber-400/25 text-amber-200"
                    >
                      Server Settings
                    </Link>
                  }
                >
                  Event triggers run on your custom bot. Set one up in Server
                  Settings first.
                </Notice>
              )}
              <AutoAnimate className="space-y-5">
                {triggers.map((trigger) => (
                  <EventTrigger trigger={trigger} key={trigger.id} />
                ))}
                {(triggers.length === 0 || create) && (
                  <EventTriggerForm
                    key={guildId}
                    onDone={() => setCreate(false)}
                    cancelable={triggers.length !== 0}
                  />
                )}
              </AutoAnimate>
              <div className="flex space-x-3 justify-end">
                <LimitButton
                  limit="max_event_triggers"
                  features={features}
                  count={triggers.length}
                  className="px-3 py-2 rounded-lg border-2 border-white/15 hover:bg-white/5 hover:border-white/30 cursor-pointer"
                  onClick={() => setCreate(true)}
                >
                  New Event Trigger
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
