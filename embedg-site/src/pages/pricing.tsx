import React, { useState } from "react";
import clsx from "clsx";
import { CheckIcon, XMarkIcon } from "@heroicons/react/20/solid";
import { Faq, LandingPage, Questions, Section } from "../components/landing";
import { formatMB, PlanLimits, Plans, usePlans } from "../components/plans";

const TITLE = "Pricing for Free, Premium, and Ultimate | Embed Generator";
const DESCRIPTION =
  "Embed Generator is free on every server. Embed Generator Premium is $4.99 a month per server and adds a custom bot, custom commands, and higher limits. Ultimate is $9.99 a month for large servers.";
const APP_PREMIUM = "/app/premium";
const DISCORD_STORE = "/premium/discord";

// Typed by hand like everywhere else on the site, see FACTS.md. They have to match Discord's store
// and Paddle.
const paidPlans = [
  {
    name: "Premium",
    monthly: "$4.99",
    yearly: "$49.90",
    lifetime: "$99.99",
    tagline: "A custom bot, custom commands, and higher limits for one server.",
  },
  {
    name: "Ultimate",
    monthly: "$9.99",
    yearly: "$99.90",
    lifetime: "$199.99",
    tagline:
      "Everything in Premium, with much higher limits for large servers.",
  },
];

const faq: Faq[] = [
  {
    q: "Is Embed Generator free?",
    a: "Yes. The editor, webhooks, buttons and select menus, and one-time scheduled messages are free on every server. The free plan has no time limit and needs no payment details.",
  },
  {
    q: "Does Premium cover all my servers?",
    a: "No. Embed Generator Premium belongs to the one server you buy it for. Each server needs its own plan.",
  },
  {
    q: "Can I cancel any time?",
    a: "Yes. Cancel on the Premium page in the app, or in Discord under User Settings, then Subscriptions, if you subscribed there. The paid features stay until the end of the month or year you paid for.",
  },
  {
    q: "Can I get a refund?",
    a: "Yes, on request. For a purchase on the website, email contact@message.style within 24 hours of the first monthly payment or a lifetime purchase, within 3 days of a monthly renewal, or within 7 days of a yearly payment. Discord handles refunds for purchases in its store.",
    link: { label: "Refund policy", href: "/refund" },
  },
  {
    q: "How do I pay?",
    a: "With a card or PayPal on the Premium page in the app. Paddle takes the payment and shows the price in your currency, with the tax for your country.",
  },
  {
    q: "Can I buy it in Discord instead?",
    a: "Yes. Premium and Ultimate are also in Discord's store, at the same monthly and lifetime prices. Discord then takes the payment and handles refunds. Paying yearly is only possible on the website.",
    link: { label: "Subscribe in Discord", href: DISCORD_STORE },
  },
  {
    q: "Can I pay yearly?",
    a: "Yes, on the website. A year of Premium is $49.90 and a year of Ultimate is $99.90, so you get 2 months free. You can switch between monthly and yearly on the Premium page. The new billing starts that day, and the unused part of what you paid is taken off.",
  },
  {
    q: "Can I switch between Premium and Ultimate?",
    a: "Yes, if you subscribed on the website. The switch takes effect right away. Moving up charges the difference for the rest of the month, and moving down leaves credit for your next payments.",
  },
  {
    q: "What's a lifetime plan?",
    a: "You pay once and the server keeps the plan. Premium Lifetime is $99.99 and Ultimate Lifetime is $199.99. To move it to another server later, email contact@message.style.",
  },
];

function Value({ plans, value }: { plans: Plans; value: React.ReactNode }) {
  if (plans.status === "loaded") {
    return <span className="font-semibold text-mist-100">{value}</span>;
  }
  return (
    <span
      className={clsx(
        "inline-block h-3.5 w-7 rounded bg-white/10 align-middle",
        plans.status === "loading" && "animate-pulse",
      )}
    />
  );
}

// Items with a limit in them are left out when the limits couldn't be loaded.
// Buying is amber everywhere, like on the app's Premium page.
const amberButton =
  "rounded-lg bg-amber-400 px-5 py-2.5 text-center font-semibold text-ink-900 transition-colors hover:bg-amber-300 hover:text-ink-900 hover:no-underline";

// Two lines high on every card, so the buttons above line up.
const noteClass = "mb-0 mt-3 min-h-[2.5rem] text-center text-sm text-mist-400";

function Highlights({
  plans,
  items,
  limits,
}: {
  plans: Plans;
  items: string[];
  limits: React.ReactNode[];
}): JSX.Element {
  const shown = plans.status === "error" ? items : [...items, ...limits];
  return (
    <ul className="m-0 mb-8 flex-auto list-none space-y-3 p-0">
      {shown.map((item, i) => (
        <li key={i} className="flex gap-3 text-sm text-mist-400">
          <CheckIcon className="mt-0.5 h-4 w-4 flex-none text-mist-500" />
          <span>{item}</span>
        </li>
      ))}
    </ul>
  );
}

function FreeCard({ plans }: { plans: Plans }): JSX.Element {
  const free = plans.status === "loaded" ? plans.free : null;
  const v = (value?: React.ReactNode) => <Value plans={plans} value={value} />;

  return (
    <div className="flex flex-col rounded-2xl border border-solid border-white/5 bg-ink-800 p-6">
      <div className="text-xl font-bold text-mist-100">Free</div>
      <p className="mb-0 mt-1 text-sm text-mist-400">
        For every server, with no time limit and no payment details.
      </p>
      <div className="mb-6 mt-5 flex items-baseline gap-1.5">
        <span className="text-4xl font-bold text-mist-100">$0</span>
      </div>
      <Highlights
        plans={plans}
        items={["The editor, webhooks, buttons, and select menus"]}
        limits={[
          <>{v(free?.max_saved_messages)} saved messages</>,
          <>
            {v(free?.max_scheduled_messages)} scheduled messages,{" "}
            {v(free?.max_periodic_scheduled_messages)} of them recurring
          </>,
          <>{v(free?.max_forms)} forms</>,
          <>
            {v(free?.max_actions_per_component)} actions per button or select
            menu
          </>,
          <>{v(free?.max_ai_prompts_per_month)} AI assistant prompts a month</>,
          <>{v(free?.audit_log_days)} days of audit log history</>,
        ]}
      />
      <a
        href="/app/editor"
        className="block rounded-lg border border-solid border-white/10 px-4 py-2.5 text-center font-semibold text-mist-100 transition-colors hover:border-white/20 hover:bg-white/5 hover:text-white hover:no-underline"
      >
        Open App
      </a>
      <p className={noteClass}>No account needed to start.</p>
    </div>
  );
}

function PaidCard({
  plan,
  limits,
  previous,
  previousLimits,
  plans,
  yearly,
}: {
  plan: (typeof paidPlans)[number];
  limits?: PlanLimits;
  previous?: string;
  previousLimits?: PlanLimits;
  plans: Plans;
  yearly: boolean;
}): JSX.Element {
  const v = (value?: React.ReactNode) => <Value plans={plans} value={value} />;

  return (
    <div className="relative flex flex-col overflow-hidden rounded-2xl border border-solid border-amber-400/15 bg-[linear-gradient(135deg,#2B2D31_0%,#2F2E2C_65%,#3A3222_100%)] p-6">
      <div
        aria-hidden
        className="pointer-events-none absolute -right-24 -top-24 h-64 w-64 rounded-full bg-amber-400/10 blur-[90px]"
      />
      <div className="relative flex flex-auto flex-col">
        <div className="text-xl font-bold text-amber-300">{plan.name}</div>
        <p className="mb-0 mt-1 text-sm text-mist-400">{plan.tagline}</p>
        <div className="mb-6 mt-5 flex items-baseline gap-1.5">
          <span className="text-4xl font-bold text-mist-100">
            {yearly ? plan.yearly : plan.monthly}
          </span>
          <span className="text-sm text-mist-400">
            {yearly ? "a year per server" : "a month per server"}
          </span>
        </div>
        <Highlights
          plans={plans}
          items={
            previous
              ? [`Everything in ${previous}`]
              : [
                  "A custom bot with your own name and avatar",
                  "Buttons and commands that send messages to other channels",
                ]
          }
          limits={[
            <>{v(limits?.max_custom_commands)} custom commands</>,
            <>
              {v(limits?.max_saved_messages)} saved messages,{" "}
              {v(limits?.max_saved_message_versions)} earlier versions of each
            </>,
            <>
              {v(limits?.max_periodic_scheduled_messages)} recurring scheduled
              messages
            </>,
            <>{v(limits?.max_forms)} forms</>,
            <>
              {v(limits?.max_actions_per_component)} actions per button or
              select menu
            </>,
            <>
              {v(limits?.max_ai_prompts_per_month)} AI assistant prompts a month
            </>,
            // Only where it's longer than the plan below.
            ...(!previous ||
            (limits &&
              previousLimits &&
              limits.audit_log_days > previousLimits.audit_log_days)
              ? [<>{v(limits?.audit_log_days)} days of audit log history</>]
              : []),
          ]}
        />
        <a
          href={yearly ? `${APP_PREMIUM}?billing=yearly` : APP_PREMIUM}
          className={clsx(amberButton, "block")}
        >
          Get {plan.name}
        </a>
        <p className={noteClass}>
          Cancel any time. Or pay {plan.lifetime} once for lifetime {plan.name}.
        </p>
      </div>
    </div>
  );
}

type Cell = boolean | React.ReactNode;

type Row = { label: string; cell: (p: PlanLimits) => Cell };

const groups: { title: string; rows: Row[] }[] = [
  {
    title: "Messages",
    rows: [
      {
        label: "Editor, webhooks, and the Embed Generator bot",
        cell: () => true,
      },
      { label: "Saved messages", cell: (p) => p.max_saved_messages },
      {
        label: "Earlier versions kept of each saved message",
        cell: (p) => p.max_saved_message_versions || false,
      },
      { label: "Scheduled messages", cell: (p) => p.max_scheduled_messages },
      {
        label: "Recurring scheduled messages",
        cell: (p) => p.max_periodic_scheduled_messages,
      },
      {
        label: "Image uploads",
        cell: (p) => formatMB(p.max_image_upload_size),
      },
    ],
  },
  {
    title: "Buttons, forms, and commands",
    rows: [
      { label: "Buttons and select menus with actions", cell: () => true },
      {
        label: "Actions per button or select menu",
        cell: (p) => p.max_actions_per_component,
      },
      {
        label: "Send messages to other channels",
        cell: (p) => p.advanced_action_types,
      },
      {
        label: "Build replies right in the action",
        cell: (p) => p.advanced_action_types,
      },
      { label: "Forms", cell: (p) => p.max_forms },
      {
        label: "Send form answers to another tool",
        cell: (p) => p.advanced_action_types,
      },
      { label: "Custom commands", cell: (p) => p.max_custom_commands || false },
    ],
  },
  {
    title: "Branding and AI",
    rows: [
      { label: "Custom bot", cell: (p) => p.custom_bot },
      {
        label: 'Embed Links without the "Link preview from message.style" line',
        cell: (p) => !p.embed_link_attribution,
      },
      {
        label: "AI assistant prompts a month",
        cell: (p) => p.max_ai_prompts_per_month,
      },
    ],
  },
  {
    title: "Server management",
    rows: [
      {
        label: "Choose who can use it by permission, role, or member",
        cell: () => true,
      },
      {
        label: "Every webhook in the server and who created it",
        cell: () => true,
      },
      {
        label: "Audit log history",
        cell: (p) => `${p.audit_log_days} days`,
      },
    ],
  },
];

function CellValue({ value }: { value: Cell }): JSX.Element {
  if (value === true) {
    return (
      <CheckIcon
        className="mx-auto h-5 w-5 text-amber-300"
        aria-label="Included"
      />
    );
  }
  if (value === false) {
    return (
      <XMarkIcon
        className="mx-auto h-5 w-5 text-mist-600"
        aria-label="Not included"
      />
    );
  }
  return <>{value}</>;
}

function Comparison({ plans }: { plans: Plans }): JSX.Element {
  const columns = ["Free", ...paidPlans.map((p) => p.name)];
  const limits = (name: string) => {
    if (plans.status !== "loaded") return undefined;
    return name === "Free"
      ? plans.free
      : plans.paid.find((p) => p.plan === name);
  };

  return (
    <Section title="Compare every limit.">
      {plans.status === "error" && (
        <p className="mb-6 mt-0 text-sm text-mist-400">
          The limits couldn't be loaded. Reload the page to try again.
        </p>
      )}
      <div className="overflow-x-auto">
        {/* Docusaurus stripes every other row. The groups and lines are enough here. */}
        <table className="m-0 w-full table-fixed border-collapse text-xs sm:text-sm [&_tr:nth-child(2n)]:bg-transparent">
          <thead>
            <tr>
              <th className="w-2/5 border-0 p-2 text-left font-medium text-mist-500 sm:w-1/2 sm:p-3" />
              {columns.map((c) => (
                <th
                  key={c}
                  className={clsx(
                    "border-0 p-2 text-center text-sm font-semibold sm:p-3 sm:text-base",
                    c === "Free" ? "text-mist-100" : "text-amber-300",
                  )}
                >
                  {c}
                </th>
              ))}
            </tr>
          </thead>
          {groups.map((group) => (
            <tbody key={group.title}>
              <tr className="border-0 bg-transparent">
                <th
                  colSpan={columns.length + 1}
                  className="border-0 px-2 pb-2 pt-8 text-left text-xs font-semibold uppercase tracking-wider text-mist-500 sm:px-3"
                >
                  {group.title}
                </th>
              </tr>
              {group.rows.map((row) => (
                <tr
                  key={row.label}
                  className="border-0 border-t border-solid border-white/5 bg-transparent"
                >
                  <td className="border-0 p-2 text-mist-300 sm:p-3">
                    {row.label}
                  </td>
                  {columns.map((c) => {
                    const l = limits(c);
                    return (
                      <td
                        key={c}
                        className="border-0 p-2 text-center font-medium text-mist-100 sm:p-3"
                      >
                        {l ? (
                          <CellValue value={row.cell(l)} />
                        ) : (
                          <Value plans={plans} value={null} />
                        )}
                      </td>
                    );
                  })}
                </tr>
              ))}
            </tbody>
          ))}
        </table>
      </div>
    </Section>
  );
}

function BillingToggle({
  yearly,
  onChange,
}: {
  yearly: boolean;
  onChange: (yearly: boolean) => void;
}): JSX.Element {
  const option = (active: boolean) =>
    clsx(
      "flex cursor-pointer items-center gap-2 rounded-md border-0 px-3.5 py-1.5 text-sm font-medium transition-colors",
      active
        ? "bg-white/10 text-mist-100"
        : "bg-transparent text-mist-400 hover:text-mist-100",
    );

  return (
    <div
      role="radiogroup"
      aria-label="Billing"
      className="mb-5 inline-flex gap-1 rounded-lg border border-solid border-white/10 bg-ink-800 p-1"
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
        <span className="rounded-full bg-amber-400/15 px-2 py-0.5 text-xs font-semibold text-amber-300">
          2 months free
        </span>
      </button>
    </div>
  );
}

function paidLimits(plans: Plans, name?: string): PlanLimits | undefined {
  if (plans.status !== "loaded" || !name) return undefined;
  return plans.paid.find((p) => p.plan === name);
}

export default function Pricing(): JSX.Element {
  const plans = usePlans();
  // A self-hosted server without plans for sale.
  const nothingForSale = plans.status === "loaded" && plans.paid.length === 0;
  const [yearly, setYearly] = useState(false);

  return (
    <LandingPage title={TITLE} description={DESCRIPTION} faq={faq}>
      <section className="relative overflow-hidden">
        <div
          aria-hidden
          className="absolute left-1/2 top-0 h-[520px] w-[1100px] -translate-x-1/2 -translate-y-1/2 rounded-full bg-amber-400/10 blur-[140px]"
        />
        <div className="relative mx-auto max-w-7xl px-5 pb-20 pt-16 md:px-8 lg:pb-24 lg:pt-20">
          <h1 className="mb-5 max-w-3xl text-4xl font-bold leading-[1.1] tracking-tight text-mist-100 sm:text-5xl">
            Start for free, and upgrade a server when it needs more
          </h1>
          {nothingForSale ? (
            <p className="m-0 max-w-2xl text-lg leading-relaxed text-mist-400">
              This site doesn't sell any plans. Everything on it is free to use.
            </p>
          ) : (
            <p className="mb-12 max-w-2xl text-lg leading-relaxed text-mist-400">
              The editor, webhooks, buttons and select menus, and one-time
              scheduled messages are free on every server. Embed Generator
              Premium adds a custom bot, custom commands, and higher limits.
            </p>
          )}
          {!nothingForSale && (
            <>
              <BillingToggle yearly={yearly} onChange={setYearly} />
              <div className="grid gap-5 lg:grid-cols-3">
                <FreeCard plans={plans} />
                {paidPlans.map((plan, i) => (
                  <PaidCard
                    key={plan.name}
                    plan={plan}
                    previous={paidPlans[i - 1]?.name}
                    limits={paidLimits(plans, plan.name)}
                    previousLimits={paidLimits(plans, paidPlans[i - 1]?.name)}
                    plans={plans}
                    yearly={yearly}
                  />
                ))}
              </div>
              <p className="mb-0 mt-6 text-sm text-mist-500">
                Prices are in US dollars. Checkout shows the price in your
                currency, with the tax for your country.{" "}
                <a
                  href={DISCORD_STORE}
                  className="text-mist-400 underline hover:text-mist-100"
                >
                  Subscribe in Discord instead
                </a>
              </p>
            </>
          )}
        </div>
      </section>
      {!nothingForSale && <Comparison plans={plans} />}
      {!nothingForSale && <Questions faq={faq} />}
      {!nothingForSale && (
        <section className="border-0 border-t border-solid border-white/5">
          <div className="mx-auto flex max-w-7xl flex-col items-center px-5 py-20 text-center md:px-8 lg:py-24">
            <h2 className="mb-4 mt-0 text-3xl font-bold tracking-tight text-mist-100 sm:text-4xl">
              Get Premium for your server
            </h2>
            <p className="mb-8 mt-0 max-w-md text-lg text-mist-400">
              Embed Generator Premium is $4.99 a month per server. Cancel any
              time.
            </p>
            <a href={APP_PREMIUM} className={amberButton}>
              Get Premium
            </a>
          </div>
        </section>
      )}
    </LandingPage>
  );
}
