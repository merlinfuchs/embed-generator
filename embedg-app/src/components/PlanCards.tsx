import { CheckCircleIcon, CheckIcon } from "@heroicons/react/20/solid";
import { useState } from "react";
import { useSearchParams } from "react-router-dom";
import { useUserQuery } from "../api/queries";
import type { PremiumPlanWire } from "../api/wire";
import { useSendSettingsStore } from "../state/sendSettings";
import {
  useCheckoutConfig,
  useGuildSubscription,
  usePlanPrices,
  useYearlyMonthsFree,
} from "../util/checkout";
import { subscriptionPriceId, usePlans } from "../util/plans";
import {
  useConsumableEntitlement,
  usePremiumGuildFeatures,
} from "../util/premium";
import ConfirmModal from "./ConfirmModal";
import LoginLink from "./LoginLink";
import PlanCheckout from "./PlanCheckout";

const taglines: Record<string, string> = {
  Premium: "A custom bot, custom commands, and higher limits for one server.",
  Ultimate: "Everything in Premium, with much higher limits for large servers.",
};

const buttonClass =
  "block bg-amber-400 px-4 py-2.5 rounded-lg transition-colors hover:bg-amber-300 text-ink-900 font-semibold w-full text-center";

// Takes the button's place, at its height, so the cards' bottom edges still line up.
const statusClass = "flex items-center gap-2 py-2.5 text-sm text-mist-400";

/** What the plan adds. The number leads, so the plans compare at a glance. */
interface Highlight {
  value?: string | number;
  text: string;
}

/** What the plan adds, with the limits of the config. The cheapest plan is compared to free. */
function highlights(plan: PremiumPlanWire, previous?: PremiumPlanWire) {
  const items: Highlight[] = previous
    ? [{ text: `Everything in ${previous.plan}` }]
    : [
        { text: "A custom bot with your own name and avatar" },
        { text: "Buttons and commands that send messages to other channels" },
      ];

  items.push(
    { value: plan.max_custom_commands, text: "custom commands" },
    {
      value: plan.max_saved_messages,
      text: `saved messages, ${plan.max_saved_message_versions} earlier versions of each`,
    },
    {
      value: plan.max_periodic_scheduled_messages,
      text: "recurring scheduled messages",
    },
    { value: plan.max_forms, text: "forms" },
    {
      value: plan.max_actions_per_component,
      text: "actions per button or select menu",
    },
    {
      value: plan.max_ai_prompts_per_month,
      text: "AI assistant prompts a month",
    },
  );
  if (
    !previous ||
    plan.max_image_upload_size > previous.max_image_upload_size
  ) {
    items.push({
      value: `${Math.round(plan.max_image_upload_size / 1_000_000)} MB`,
      text: "image uploads",
    });
  }
  if (!previous || plan.audit_log_days > previous.audit_log_days) {
    items.push({
      value: `${plan.audit_log_days} days`,
      text: "of audit log history",
    });
  }
  return items;
}

/** The plans side by side, each with what it adds and the button to get it for the selected server. */
export default function PlanCards() {
  const plans = usePlans();
  const config = useCheckoutConfig();
  const guildId = useSendSettingsStore((s) => s.guildId);
  const subscription = useGuildSubscription(guildId);
  const [searchParams] = useSearchParams();
  const [choice, setChoice] = useState<boolean | null>(null);
  if (!plans) return null;

  const sellsYearly = !!config && plans.some((p) => p.paddle_yearly_price_id);
  // Monthly unless the server pays yearly already or the pricing page asked for yearly.
  const yearly =
    sellsYearly &&
    (choice ??
      (subscription?.yearly || searchParams.get("billing") === "yearly"));

  return (
    <div className="space-y-5">
      {sellsYearly && <BillingToggle yearly={yearly} onChange={setChoice} />}
      <div className="grid gap-5 md:grid-cols-2">
        {plans.map((plan, i) => (
          <PlanCard
            key={plan.plan}
            plan={plan}
            previous={plans[i - 1]}
            rank={i}
            plans={plans}
            yearly={yearly}
          />
        ))}
      </div>
    </div>
  );
}

function BillingToggle({
  yearly,
  onChange,
}: {
  yearly: boolean;
  onChange: (yearly: boolean) => void;
}) {
  const monthsFree = useYearlyMonthsFree();
  const option = (active: boolean) =>
    `flex items-center gap-2 rounded-md px-3.5 py-1.5 text-sm font-medium transition-colors cursor-pointer ${
      active ? "bg-white/10 text-white" : "text-mist-400 hover:text-mist-100"
    }`;

  return (
    <div
      role="radiogroup"
      aria-label="Billing"
      className="inline-flex gap-1 rounded-lg border border-white/10 bg-ink-800 p-1"
    >
      <button
        role="radio"
        aria-checked={!yearly}
        className={option(!yearly)}
        onClick={() => onChange(false)}
      >
        Monthly
      </button>
      <button
        role="radio"
        aria-checked={yearly}
        className={option(yearly)}
        onClick={() => onChange(true)}
      >
        Yearly
        {monthsFree > 0 && (
          <span className="rounded-full bg-amber-400/15 px-2 py-0.5 text-xs font-semibold text-amber-300">
            {monthsFree === 1 ? "1 month free" : `${monthsFree} months free`}
          </span>
        )}
      </button>
    </div>
  );
}

function PlanCard({
  plan,
  previous,
  rank,
  plans,
  yearly,
}: {
  plan: PremiumPlanWire;
  previous?: PremiumPlanWire;
  rank: number;
  plans: PremiumPlanWire[];
  yearly: boolean;
}) {
  const { data: user } = useUserQuery();
  const features = usePremiumGuildFeatures();
  const config = useCheckoutConfig();
  const prices = usePlanPrices();
  const priceId = subscriptionPriceId(plan, yearly);
  const price = prices[priceId];
  const perYear = priceId === plan.paddle_yearly_price_id;

  const current = features?.plan === plan.plan;

  return (
    <div
      className={`relative flex flex-col overflow-hidden rounded-2xl border p-6 bg-[linear-gradient(135deg,#2B2D31_0%,#2F2E2C_65%,#3A3222_100%)] select-none ${
        current ? "border-amber-400/40" : "border-amber-400/10"
      }`}
    >
      <div
        aria-hidden
        className="pointer-events-none absolute -right-24 -top-24 h-64 w-64 rounded-full bg-amber-400/10 blur-[90px]"
      />
      <div className="relative flex items-center justify-between gap-3">
        <div className="text-xl font-bold text-amber-300">{plan.plan}</div>
        {current && (
          <div className="rounded-full bg-amber-400/15 px-2.5 py-0.5 text-xs font-medium text-amber-300">
            Current plan
          </div>
        )}
      </div>
      <div className="relative mt-1 text-sm text-mist-400">
        {taglines[plan.plan]}
      </div>
      {config && plan.paddle_price_id && (
        <div className="relative mt-5 flex h-9 items-baseline gap-1.5">
          {price ? (
            <>
              <span className="text-3xl font-bold text-white">{price}</span>
              <span className="text-sm text-mist-400">
                {perYear ? "a year" : "a month"}
              </span>
            </>
          ) : (
            <span className="h-8 w-28 animate-pulse rounded-lg bg-white/5" />
          )}
        </div>
      )}
      <ul className="relative mt-6 mb-6 flex-auto space-y-2.5">
        {highlights(plan, previous).map((item) => (
          <li key={item.text} className="flex gap-2.5 text-sm text-mist-400">
            <CheckIcon className="mt-0.5 h-4 w-4 flex-none text-mist-500" />
            <span>
              {item.value !== undefined && (
                <span className="font-semibold text-white">{item.value} </span>
              )}
              {item.text}
            </span>
          </li>
        ))}
      </ul>
      <div className="relative">
        {!user?.success ? (
          <LoginLink className={buttonClass}>
            Log in to get {plan.plan}
          </LoginLink>
        ) : current ? (
          <div className={statusClass}>
            <CheckCircleIcon className="h-5 w-5 flex-none text-amber-300" />
            Active on this server
          </div>
        ) : features &&
          plans.findIndex((p) => p.plan === features.plan) > rank ? (
          <div className={statusClass}>
            <CheckCircleIcon className="h-5 w-5 flex-none text-mist-500" />
            Included in {features.plan}
          </div>
        ) : (
          <PlanAction
            plan={plan.plan}
            upgrade={!!features?.is_premium}
            yearly={yearly}
          />
        )}
      </div>
    </div>
  );
}

function PlanAction({
  plan,
  upgrade,
  yearly,
}: {
  plan: string;
  upgrade: boolean;
  yearly: boolean;
}) {
  const guildId = useSendSettingsStore((s) => s.guildId);
  const [activateModal, setActivateModal] = useState(false);
  const { entitlementId, activate, pending } = useConsumableEntitlement(plan);

  if (!guildId) {
    return (
      <div className={statusClass}>
        Pick the server to get {plan} for at the top of the sidebar.
      </div>
    );
  }

  // A lifetime plan bought in Discord's store waits to be given to a server.
  if (entitlementId) {
    return (
      <>
        <button className={buttonClass} onClick={() => setActivateModal(true)}>
          Activate {plan}
        </button>
        {activateModal && (
          <ConfirmModal
            title={`Activate lifetime ${plan} for this server?`}
            subTitle={`This server keeps ${plan}. To move it to another server later, email contact@message.style.`}
            pending={pending}
            onClose={() => setActivateModal(false)}
            onConfirm={() => activate(() => setActivateModal(false))}
          />
        )}
      </>
    );
  }

  return (
    <PlanCheckout
      plan={plan}
      label={upgrade ? `Upgrade to ${plan}` : `Get ${plan}`}
      showPrice={false}
      yearly={yearly}
      discordLink={false}
    />
  );
}
