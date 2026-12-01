import { useQueryClient } from "@tanstack/react-query";
import { format, parseISO } from "date-fns";
import { useState } from "react";
import {
  useSubscriptionCancelMutation,
  useSubscriptionPaymentMethodMutation,
  useSubscriptionResumeMutation,
} from "../api/mutations";
import type { PremiumSubscriptionWire } from "../api/wire";
import { useCheckout } from "../util/checkout";
import { PREMIUM_PLAN, ULTIMATE_PLAN, usePlan } from "../util/plans";
import { useToasts } from "../util/toasts";
import ChangePlanModal from "./ChangePlanModal";
import ConfirmModal from "./ConfirmModal";

interface Props {
  subscription: PremiumSubscriptionWire;
}

const buttonClass =
  "px-3 py-2 rounded-lg border-2 border-white/15 text-mist-100 hover:bg-white/5 hover:border-white/30 transition-colors cursor-pointer disabled:opacity-60 disabled:cursor-default";

function formatDate(date: string | null) {
  return date ? format(parseISO(date), "MMMM d, yyyy") : null;
}

/** Shows when a subscription bought on the website renews or ends, and lets the buyer change it. */
export default function SubscriptionManage({ subscription }: Props) {
  const { paddle, open } = useCheckout();
  const queryClient = useQueryClient();
  const createToast = useToasts((s) => s.create);
  const cancel = useSubscriptionCancelMutation();
  const resume = useSubscriptionResumeMutation();
  const paymentMethod = useSubscriptionPaymentMethodMutation();
  const [cancelModal, setCancelModal] = useState(false);
  const [downgradeModal, setDowngradeModal] = useState(false);

  const premium = usePlan(PREMIUM_PLAN);
  const plan = subscription.plan || PREMIUM_PLAN;
  const endsAt = formatDate(subscription.canceled_at);
  const renewsAt = formatDate(subscription.current_period_ends_at);
  const pastDue = subscription.status === "past_due";

  let status = renewsAt
    ? `Your ${plan} subscription renews on ${renewsAt}.`
    : `You have a ${plan} subscription.`;
  if (pastDue) {
    status = `The last payment for ${plan} failed. Update the payment method to keep it.`;
  } else if (endsAt) {
    status = `Your ${plan} subscription ends on ${endsAt}.`;
  }

  function showError(title: string, message: string) {
    createToast({ title, message, type: "error" });
  }

  function changePaymentMethod() {
    paymentMethod.mutate(subscription.id, {
      onSuccess: (res) => {
        if (res.success) open(res.data.transaction_id);
        else showError("Couldn't open the payment form", res.error.message);
      },
    });
  }

  // Paddle's cancellation flow can offer to keep the subscription and cancels on its own. It
  // doesn't load everywhere, like on Paddle's test accounts, so canceling here is the fallback.
  async function startCancel() {
    if (paddle) {
      try {
        const result = await paddle.Retain.initCancellationFlow({
          subscriptionId: subscription.id,
        });
        if (result.status !== "error") {
          // Paddle schedules the cancel itself and the webhook stores it a moment later.
          if (result.status === "chose_to_cancel") {
            for (const delay of [2000, 5000, 10000]) {
              setTimeout(
                () => queryClient.invalidateQueries({ queryKey: ["premium"] }),
                delay,
              );
            }
          }
          return;
        }
      } catch {
        // Fall through to canceling here.
      }
    }
    setCancelModal(true);
  }

  return (
    <div className="space-y-4">
      <div className="text-mist-300">{status}</div>
      <div className="flex flex-wrap gap-3">
        <button
          className={buttonClass}
          disabled={paymentMethod.isPending}
          onClick={changePaymentMethod}
        >
          {pastDue ? "Update payment method" : "Change payment method"}
        </button>
        {endsAt && !pastDue ? (
          <button
            className={buttonClass}
            disabled={resume.isPending}
            onClick={() =>
              resume.mutate(subscription.id, {
                onSuccess: (res) => {
                  if (!res.success) {
                    showError(
                      "Couldn't keep the subscription",
                      res.error.message,
                    );
                  }
                },
              })
            }
          >
            Keep my subscription
          </button>
        ) : (
          <button className={buttonClass} onClick={startCancel}>
            Cancel subscription
          </button>
        )}
        {plan === ULTIMATE_PLAN &&
          premium?.paddle_price_id &&
          !endsAt &&
          !pastDue && (
            <button
              className={buttonClass}
              onClick={() => setDowngradeModal(true)}
            >
              Switch to Premium
            </button>
          )}
      </div>
      {cancelModal && (
        <ConfirmModal
          title={`Cancel ${plan} for this server?`}
          subTitle={`${plan} stays until ${renewsAt ?? "the end of the period you paid for"}. You won't be charged again.`}
          pending={cancel.isPending}
          onClose={() => setCancelModal(false)}
          onConfirm={() =>
            cancel.mutate(subscription.id, {
              onSuccess: (res) => {
                setCancelModal(false);
                if (!res.success) {
                  showError(
                    "Couldn't cancel the subscription",
                    res.error.message,
                  );
                }
              },
            })
          }
        />
      )}
      {downgradeModal && premium && (
        <ChangePlanModal
          subscription={subscription}
          plan={PREMIUM_PLAN}
          priceId={premium.paddle_price_id}
          onClose={() => setDowngradeModal(false)}
        />
      )}
    </div>
  );
}
