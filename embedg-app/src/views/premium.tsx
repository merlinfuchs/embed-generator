import { StarIcon } from "@heroicons/react/20/solid";
import { useUserQuery } from "../api/queries";
import PlanCards from "../components/PlanCards";
import SubscriptionManage from "../components/SubscriptionManage";
import { useSendSettingsStore } from "../state/sendSettings";
import { useCheckoutConfig, useGuildSubscription } from "../util/checkout";
import { PREMIUM_PLAN } from "../util/plans";
import { usePremiumGuildFeatures } from "../util/premium";

const linkClass = "underline hover:text-mist-100";

export default function PremiumView() {
  const { data: user } = useUserQuery();
  const loggedIn = !!user?.success;

  const features = usePremiumGuildFeatures();
  const guildId = useSendSettingsStore((s) => s.guildId);
  const subscription = useGuildSubscription(guildId);
  const config = useCheckoutConfig();
  const planName = features?.plan || PREMIUM_PLAN;

  return (
    <div className="overflow-y-auto w-full">
      <div className="px-4 max-w-5xl mx-auto mb-20 mt-5 lg:mt-10 w-full">
        <div className="flex items-center px-3 py-3 space-x-3 mb-8">
          <StarIcon className="text-amber-300 h-14 w-14 flex-none" />
          <div className="flex-auto">
            <div className="font-bold text-white text-xl">
              Embed Generator <span className="text-amber-300">{planName}</span>
            </div>
            <div className="text-light text-sm text-mist-400">
              {features?.is_premium
                ? `This server has ${planName}. Thanks for supporting Embed Generator!`
                : "Get a custom bot, custom commands, and higher limits for one server. Premium pays for hosting and keeps Embed Generator free for everyone else."}
            </div>
          </div>
        </div>
        <div className="space-y-8">
          {loggedIn && features?.is_premium && (
            <div className="rounded-2xl border border-white/5 bg-ink-800 p-5">
              {subscription ? (
                <SubscriptionManage subscription={subscription} />
              ) : (
                <div className="flex flex-wrap items-center justify-between gap-3">
                  <div className="text-mist-300">
                    If you subscribed in Discord, you can change or cancel it
                    there.
                  </div>
                  <a
                    className="px-3 py-2 rounded-lg border-2 border-white/15 text-mist-100 hover:bg-white/5 hover:border-white/30 transition-colors"
                    href="/premium/discord"
                    target="_blank"
                    rel="noopener"
                  >
                    Manage Subscription
                  </a>
                </div>
              )}
            </div>
          )}
          <PlanCards />
          <div className="flex flex-wrap justify-between gap-x-6 gap-y-2 px-1 text-sm text-mist-400">
            <a className={linkClass} href="/pricing">
              Compare all features
            </a>
            {config && (
              <a
                className={linkClass}
                href="/premium/discord"
                target="_blank"
                rel="noopener"
              >
                Subscribe in Discord instead
              </a>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
