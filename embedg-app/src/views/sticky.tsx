import { useState } from "react";
import { useStickyMessagesQuery, useUserQuery } from "../api/queries";
import LimitButton from "../components/LimitButton";
import LogginSuggest from "../components/LoginSuggest";
import { MascotLoadingState } from "../components/MascotLoader";
import PageHeader from "../components/PageHeader";
import StickyMessage from "../components/StickyMessage";
import StickyMessageForm from "../components/StickyMessageForm";
import { useSendSettingsStore } from "../state/sendSettings";
import { AutoAnimate } from "../util/autoAnimate";
import { usePremiumGuildFeatures } from "../util/premium";

export default function StickyMessagesView() {
  const { data: user } = useUserQuery();
  const guildId = useSendSettingsStore((s) => s.guildId);
  const query = useStickyMessagesQuery(guildId);
  const messages = query.data?.success ? query.data.data : [];

  const features = usePremiumGuildFeatures(guildId);
  const maxMessages = features?.max_sticky_messages ?? 0;

  const [create, setCreate] = useState(false);

  return (
    <div className="overflow-y-auto w-full">
      <div className="flex flex-col max-w-5xl mx-auto px-4 w-full my-5 lg:my-10">
        <PageHeader
          title="Sticky Messages"
          count={`${messages.length} / ${maxMessages}`}
        >
          A sticky message stays at the bottom of a channel. When something else
          is sent there, it's deleted and posted again. Use it for channel
          rules, instructions, or announcements nobody should miss.
        </PageHeader>
        {user?.success ? (
          query.isLoading ? (
            <MascotLoadingState label="Loading sticky messages" />
          ) : (
            <div className="space-y-5 mb-8">
              <AutoAnimate className="space-y-5">
                {messages.map((msg) => (
                  <StickyMessage msg={msg} key={msg.id} />
                ))}
                {(messages.length === 0 || create) && (
                  <StickyMessageForm
                    key={guildId}
                    onDone={() => setCreate(false)}
                    cancelable={messages.length !== 0}
                  />
                )}
              </AutoAnimate>
              <div className="flex space-x-3 justify-end">
                <LimitButton
                  limit="max_sticky_messages"
                  features={features}
                  count={messages.length}
                  className="px-3 py-2 rounded-lg border-2 border-white/15 hover:bg-white/5 hover:border-white/30 cursor-pointer"
                  onClick={() => setCreate(true)}
                >
                  New Sticky Message
                </LimitButton>
              </div>
            </div>
          )
        ) : (
          <LogginSuggest alwaysExpanded={true} />
        )}
      </div>
    </div>
  );
}
