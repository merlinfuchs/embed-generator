import {
  CheckoutEventNames,
  initializePaddle,
  type Paddle,
  type PaddleEventData,
} from "@paddle/paddle-js";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";
import { useCreateCheckoutMutation } from "../api/mutations";
import {
  useCheckoutConfigQuery,
  usePremiumSubscriptionsQuery,
} from "../api/queries";
import type { PremiumPlanWire } from "../api/wire";
import { monthsFree, usePlans } from "./plans";
import { useToasts } from "./toasts";

// Paddle.js only takes one event callback, set when it's initialized, so it's shared by every
// component that opens a checkout.
let paddlePromise: Promise<Paddle | undefined> | null = null;
const listeners = new Set<(event: PaddleEventData) => void>();

/** What Paddle.js runs with, or null when plans are only sold in Discord's store. */
export function useCheckoutConfig() {
  const { data } = useCheckoutConfigQuery();
  return data?.success && data.data.enabled ? data.data : null;
}

/** Paddle.js, or null while it loads or when plans are only sold in Discord's store. */
export function usePaddle() {
  const config = useCheckoutConfig();
  const [paddle, setPaddle] = useState<Paddle | null>(null);

  useEffect(() => {
    if (!config) return;

    if (!paddlePromise) {
      paddlePromise = initializePaddle({
        environment:
          config.environment === "sandbox" ? "sandbox" : "production",
        token: config.client_token,
        // Retain, which runs the cancellation flow, only loads with a customer. The subscription
        // passed to it says which one.
        pwCustomer: {},
        eventCallback: (event) => {
          for (const listener of listeners) listener(event);
        },
      });
    }

    let cancelled = false;
    paddlePromise.then((p) => {
      if (p && !cancelled) setPaddle(p);
    });
    return () => {
      cancelled = true;
    };
  }, [config]);

  return paddle;
}

/**
 * The price of each Paddle price in the visitor's currency, with the tax Paddle expects for their
 * country, like "€5.45". Paddle works out the country from their IP address. Components that ask
 * for the same prices share one request.
 */
export function usePaddlePrices(priceIds: string[]) {
  const totals = usePaddlePriceTotals(priceIds);
  const prices: Record<string, string> = {};
  for (const [id, total] of Object.entries(totals)) {
    prices[id] = total.formatted;
  }
  return prices;
}

/** usePaddlePrices with the amount of each as a number too, for comparing prices. */
function usePaddlePriceTotals(priceIds: string[]) {
  const paddle = usePaddle();
  const ids = [...new Set(priceIds.filter((id) => id !== ""))].sort();

  const { data } = useQuery({
    queryKey: ["paddle", "prices", ids],
    queryFn: async () => {
      const res = await paddle!.PricePreview({
        items: ids.map((priceId) => ({ priceId, quantity: 1 })),
      });

      const prices: Record<string, { formatted: string; amount: number }> = {};
      for (const item of res.data.details.lineItems) {
        prices[item.price.id] = {
          formatted: item.formattedTotals.total,
          amount: Number(item.totals.total),
        };
      }
      return prices;
    },
    enabled: !!paddle && ids.length > 0,
    staleTime: 10 * 60 * 1000,
  });

  return data ?? {};
}

function planPriceIds(plans: PremiumPlanWire[]) {
  return plans.flatMap((p) => [
    p.paddle_price_id,
    p.paddle_yearly_price_id,
    p.paddle_lifetime_price_id,
  ]);
}

/** The prices of every plan, monthly, yearly and lifetime, in one request for the whole page. */
export function usePlanPrices() {
  return usePaddlePrices(planPriceIds(usePlans() ?? []));
}

/**
 * How many months a year of every plan saves over paying monthly, like 2. 0 while the prices
 * load, or when a plan's year isn't cheaper.
 */
export function useYearlyMonthsFree() {
  const plans = usePlans() ?? [];
  const totals = usePaddlePriceTotals(planPriceIds(plans));

  let months: number | null = null;
  for (const plan of plans) {
    const monthly = totals[plan.paddle_price_id]?.amount;
    const yearly = totals[plan.paddle_yearly_price_id]?.amount;
    if (!plan.paddle_yearly_price_id) continue;
    if (!monthly || !yearly) return 0;
    const free = monthsFree(monthly, yearly);
    months = months === null ? free : Math.min(months, free);
  }
  return months ?? 0;
}

// How long to wait for the webhook to store a purchase or a change.
const POLL_INTERVAL = 2000;
const POLL_ATTEMPTS = 15;

/**
 * Refetches the plan and subscriptions for a while after a payment or a change that Paddle makes
 * on its own, until the webhook has stored it. The component that shows the waiting state goes
 * away once the plan arrives, which stops the polling.
 */
export function useWaitForWebhook(notifyWhenLate = true) {
  const queryClient = useQueryClient();
  const createToast = useToasts((s) => s.create);
  const [waiting, setWaiting] = useState(false);

  useEffect(() => {
    if (!waiting) return;

    let attempts = 0;
    const interval = setInterval(() => {
      attempts++;
      queryClient.invalidateQueries({ queryKey: ["premium", "features"] });
      queryClient.invalidateQueries({ queryKey: ["premium", "entitlements"] });
      queryClient.invalidateQueries({ queryKey: ["premium", "subscriptions"] });

      if (attempts >= POLL_ATTEMPTS) {
        clearInterval(interval);
        setWaiting(false);
        if (!notifyWhenLate) return;
        createToast({
          title: "Your payment went through",
          message:
            "Your purchase can take a few minutes to show up. Reload the page to check again.",
          type: "info",
          timeout: 15000,
        });
      }
    }, POLL_INTERVAL);

    return () => clearInterval(interval);
  }, [waiting, queryClient, createToast, notifyWhenLate]);

  return { waiting, wait: () => setWaiting(true) };
}

/**
 * Opens the Paddle checkout for a price, and waits for the purchase once it's paid. Transactions
 * opened with open, like changing a card, don't wait, as they don't change the plan.
 */
export function useCheckout() {
  const paddle = usePaddle();
  const createToast = useToasts((s) => s.create);
  const mutation = useCreateCheckoutMutation();
  const transactionId = useRef<string | null>(null);
  const { waiting, wait } = useWaitForWebhook();

  // wait only sets state, so the listener registered once can keep the first one.
  useEffect(() => {
    const listener = (event: PaddleEventData) => {
      if (
        event.name !== CheckoutEventNames.CHECKOUT_COMPLETED ||
        !event.data ||
        event.data.transaction_id !== transactionId.current
      ) {
        return;
      }
      transactionId.current = null;
      wait();
    };

    listeners.add(listener);
    return () => {
      listeners.delete(listener);
    };
  }, []);

  /** Opens a transaction the server created, like the one for changing a card. */
  function open(id: string, waitForPurchase = false) {
    if (!paddle) return;
    transactionId.current = waitForPurchase ? id : null;
    paddle.Checkout.open({
      transactionId: id,
      settings: { displayMode: "overlay", theme: "light" },
    });
  }

  function buy(priceId: string, guildId: string | null) {
    if (!paddle) return;

    mutation.mutate(
      { price_id: priceId, guild_id: guildId },
      {
        onSuccess: (res) => {
          if (res.success) {
            open(res.data.transaction_id, true);
          } else {
            createToast({
              title: "Couldn't open the checkout",
              message: res.error.message,
              type: "error",
            });
          }
        },
      },
    );
  }

  return {
    paddle,
    buy,
    open,
    pending: mutation.isPending,
    waiting,
  };
}

// Statuses of a subscription that still bills, the same the server counts when it refuses a
// second one.
const OPEN_STATUSES = ["active", "trialing", "past_due"];

/**
 * The subscription the user bought on the website for the server and that still bills, or null.
 * Someone else's subscription for the same server isn't in the list.
 */
export function useGuildSubscription(guildId: string | null) {
  const enabled = !!useCheckoutConfig();
  const { data } = usePremiumSubscriptionsQuery(enabled);
  if (!guildId || !data?.success) return null;

  return (
    data.data.find(
      (s) => s.guild_id === guildId && OPEN_STATUSES.includes(s.status),
    ) ?? null
  );
}

/** Formats an amount in the lowest denomination of the currency, like cents, as money. */
export function formatMinorAmount(amount: string, currency: string) {
  const format = new Intl.NumberFormat(undefined, {
    style: "currency",
    currency,
  });
  const digits = format.resolvedOptions().maximumFractionDigits ?? 2;
  return format.format(Math.abs(Number(amount)) / 10 ** digits);
}

/** The Paddle price of the embed link attribution removal, or empty when it's only sold in Discord. */
export function useAttributionPriceId() {
  return useCheckoutConfig()?.embed_link_attribution_price_id ?? "";
}
