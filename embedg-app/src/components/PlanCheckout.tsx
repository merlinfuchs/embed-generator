import { useState } from "react";
import { useSendSettingsStore } from "../state/sendSettings";
import {
  useCheckout,
  useCheckoutConfig,
  useGuildSubscription,
  usePlanPrices,
} from "../util/checkout";
import { subscriptionPriceId, usePlan } from "../util/plans";
import ChangePlanModal from "./ChangePlanModal";
import ConfirmModal from "./ConfirmModal";

interface Props {
  /** The name of the plan, like Premium. */
  plan: string;
  /** What the main button says, like "Get Premium". */
  label: string;
  /** Adds the price to the button. Off where the price is shown next to it already. */
  showPrice?: boolean;
  /** Buys a year at a time instead of a month, if the plan is sold that way. */
  yearly?: boolean;
  /** Adds a link to Discord's store. Off where the page links to it once for every plan. */
  discordLink?: boolean;
}

const buttonClass =
  "bg-amber-400 px-4 py-2.5 rounded-lg transition-colors hover:bg-amber-300 text-ink-900 font-semibold w-full text-center disabled:opacity-60 disabled:cursor-default";

/**
 * Buys the plan for the selected server on the website, with Discord's store as the other option.
 * Without checkout on the website it links to Discord's store only, and Paddle isn't loaded.
 */
export default function PlanCheckout({
  plan: planName,
  label,
  showPrice = true,
  yearly = false,
  discordLink = true,
}: Props) {
  const plan = usePlan(planName);
  const guildId = useSendSettingsStore((s) => s.guildId);
  const config = useCheckoutConfig();
  const priceId = subscriptionPriceId(plan, yearly);

  if (!config || !priceId || !guildId) {
    return (
      <a
        className={buttonClass}
        href="/premium/discord"
        target="_blank"
        rel="noopener"
      >
        <div>{label}</div>
      </a>
    );
  }

  return (
    <WebsiteCheckout
      planName={planName}
      label={label}
      guildId={guildId}
      priceId={priceId}
      yearly={priceId === plan?.paddle_yearly_price_id}
      lifetime={plan?.paddle_lifetime_price_id ?? ""}
      showPrice={showPrice}
      discordLink={discordLink}
    />
  );
}

function WebsiteCheckout({
  planName,
  label,
  guildId,
  priceId,
  yearly,
  lifetime,
  showPrice,
  discordLink,
}: {
  planName: string;
  label: string;
  guildId: string;
  priceId: string;
  yearly: boolean;
  lifetime: string;
  showPrice: boolean;
  discordLink: boolean;
}) {
  const { buy, pending, waiting } = useCheckout();
  const prices = usePlanPrices();
  const [lifetimeModal, setLifetimeModal] = useState(false);
  const [changeModal, setChangeModal] = useState(false);
  // A server that already has a subscription from the website moves it to the plan instead of
  // starting a second one.
  const subscription = useGuildSubscription(guildId);

  return (
    <div className="w-full space-y-3">
      <button
        className={buttonClass}
        disabled={pending || waiting}
        onClick={() =>
          subscription ? setChangeModal(true) : buy(priceId, guildId)
        }
      >
        {waiting
          ? `Adding ${planName} to this server…`
          : showPrice && prices[priceId]
            ? `${label} for ${prices[priceId]} a ${yearly ? "year" : "month"}`
            : label}
      </button>
      <div className="flex flex-wrap justify-between gap-x-4 gap-y-1 text-sm text-mist-400">
        <div>Cancel any time.</div>
        <div className="flex flex-wrap gap-x-4 gap-y-1">
          {/* A lifetime plan would leave the subscription renewing, so it's offered once that's canceled. */}
          {lifetime && !subscription && (
            <button
              className="underline hover:text-mist-100 disabled:no-underline"
              disabled={pending || waiting}
              onClick={() => setLifetimeModal(true)}
            >
              {prices[lifetime]
                ? `Pay once instead for ${prices[lifetime]}`
                : "Pay once instead"}
            </button>
          )}
          {discordLink && (
            <a
              className="underline hover:text-mist-100"
              href="/premium/discord"
              target="_blank"
              rel="noopener"
            >
              Buy in Discord
            </a>
          )}
        </div>
      </div>
      {changeModal && subscription && (
        <ChangePlanModal
          subscription={subscription}
          plan={planName}
          priceId={priceId}
          yearly={yearly}
          onClose={() => setChangeModal(false)}
        />
      )}
      {lifetimeModal && (
        <ConfirmModal
          title={`Get lifetime ${planName} for this server?`}
          subTitle={`You pay once and this server keeps ${planName}. To move it to another server later, email contact@message.style.`}
          pending={pending}
          onClose={() => setLifetimeModal(false)}
          onConfirm={() => {
            setLifetimeModal(false);
            buy(lifetime, guildId);
          }}
        />
      )}
    </div>
  );
}
