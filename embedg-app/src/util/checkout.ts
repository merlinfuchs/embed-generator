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
import { useToasts } from "./toasts";

// Paddle.js only takes one event callback, set when it's initialized, so it's shared by every
// component that opens a checkout.
let paddlePromise: Promise<Paddle | undefined> | null = null;
const listeners = new Set<(event: PaddleEventData) => void>();

/** Paddle.js, or null while it loads or when plans are only sold in Discord's store. */
export function usePaddle() {
  const { data } = useCheckoutConfigQuery();
  const [paddle, setPaddle] = useState<Paddle | null>(null);

  const config = data?.success && data.data.enabled ? data.data : null;

  useEffect(() => {
    if (!config) return;

    if (!paddlePromise) {
      paddlePromise = initializePaddle({
        environment:
          config.environment === "sandbox" ? "sandbox" : "production",
        token: config.client_token,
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
 * country, like "€5.45". Paddle works out the country from their IP address.
 */
export function usePaddlePrices(priceIds: string[]) {
  const paddle = usePaddle();
  const ids = priceIds.filter((id) => id !== "");

  const { data } = useQuery({
    queryKey: ["paddle", "prices", ids],
    queryFn: async () => {
      const res = await paddle!.PricePreview({
        items: ids.map((priceId) => ({ priceId, quantity: 1 })),
      });

      const prices: Record<string, string> = {};
      for (const item of res.data.details.lineItems) {
        prices[item.price.id] = item.formattedTotals.total;
      }
      return prices;
    },
    enabled: !!paddle && ids.length > 0,
    staleTime: 10 * 60 * 1000,
  });

  return data ?? {};
}

// How long to wait for the webhook to give the plan after a payment.
const PLAN_POLL_INTERVAL = 2000;
const PLAN_POLL_ATTEMPTS = 15;

/** Opens the Paddle checkout for a price, and waits for the plan once it's paid. */
export function useCheckout() {
  const paddle = usePaddle();
  const queryClient = useQueryClient();
  const createToast = useToasts((s) => s.create);
  const mutation = useCreateCheckoutMutation();
  const transactionId = useRef<string | null>(null);
  const [waiting, setWaiting] = useState(false);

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
      setWaiting(true);
    };

    listeners.add(listener);
    return () => {
      listeners.delete(listener);
    };
  }, []);

  useEffect(() => {
    if (!waiting) return;

    let attempts = 0;
    const interval = setInterval(() => {
      attempts++;
      queryClient.invalidateQueries({ queryKey: ["premium", "features"] });
      queryClient.invalidateQueries({ queryKey: ["premium", "entitlements"] });

      // The card that shows this goes away once the plan arrives, so still being here means the
      // webhook is late.
      if (attempts >= PLAN_POLL_ATTEMPTS) {
        clearInterval(interval);
        setWaiting(false);
        createToast({
          title: "Your payment went through",
          message:
            "It can take a few minutes to show up. Reload the page to check again.",
          type: "info",
          timeout: 15000,
        });
      }
    }, PLAN_POLL_INTERVAL);

    return () => clearInterval(interval);
  }, [waiting, queryClient, createToast]);

  /** Opens a transaction the server created, like the one for changing a card. */
  function open(id: string) {
    if (!paddle) return;
    transactionId.current = id;
    paddle.Checkout.open({
      transactionId: id,
      settings: { displayMode: "overlay", theme: "dark" },
    });
  }

  function buy(priceId: string, guildId: string | null) {
    if (!paddle) return;

    mutation.mutate(
      { price_id: priceId, guild_id: guildId },
      {
        onSuccess: (res) => {
          if (!res.success) {
            createToast({
              title: "Couldn't open the checkout",
              message: res.error.message,
              type: "error",
            });
            return;
          }

          open(res.data.transaction_id);
        },
      },
    );
  }

  return {
    available: !!paddle,
    paddle,
    buy,
    open,
    pending: mutation.isPending,
    waiting,
  };
}

/**
 * The subscription the user bought on the website for the server and that hasn't ended, or null.
 * Someone else's subscription for the same server isn't in the list.
 */
export function useGuildSubscription(guildId: string | null) {
  const { data } = usePremiumSubscriptionsQuery();
  if (!guildId || !data?.success) return null;

  return (
    data.data.find((s) => s.guild_id === guildId && s.status !== "canceled") ??
    null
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
  const { data } = useCheckoutConfigQuery();
  return data?.success && data.data.enabled
    ? data.data.embed_link_attribution_price_id
    : "";
}
