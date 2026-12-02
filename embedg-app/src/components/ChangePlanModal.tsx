import { useEffect } from "react";
import {
  useSubscriptionActionMutation,
  useSubscriptionPlanPreviewMutation,
} from "../api/mutations";
import type { PremiumSubscriptionWire } from "../api/wire";
import { formatMinorAmount, usePlanPrices } from "../util/checkout";
import { useToasts } from "../util/toasts";
import ConfirmModal from "./ConfirmModal";

interface Props {
  subscription: PremiumSubscriptionWire;
  /** The name of the plan to move to, like Ultimate. */
  plan: string;
  priceId: string;
  /** Whether priceId renews every year instead of every month. */
  yearly: boolean;
  onClose: () => void;
}

/**
 * Moves a subscription to another plan or between monthly and yearly right away, after showing
 * what that costs now.
 */
export default function ChangePlanModal({
  subscription,
  plan,
  priceId,
  yearly,
  onClose,
}: Props) {
  const preview = useSubscriptionPlanPreviewMutation();
  const change = useSubscriptionActionMutation("change-plan");
  const createToast = useToasts((s) => s.create);
  const price = usePlanPrices()[priceId];

  const current = subscription.plan || "your plan";
  const unit = yearly ? "year" : "month";
  // Paddle starts a new period on the day the billing changes between monthly and yearly.
  const newPeriod = yearly !== subscription.yearly;
  const samePlan = plan === subscription.plan;
  let title = `Switch this server to ${plan}?`;
  let done = `This server now has ${plan}.`;
  if (samePlan) {
    title = `Switch to ${yearly ? "yearly" : "monthly"} billing?`;
    done = `${plan} now renews every ${unit}.`;
  } else if (newPeriod) {
    title = `Switch this server to ${plan}, billed ${yearly ? "yearly" : "monthly"}?`;
  }

  // The preview runs once for the modal, mutate isn't stable enough to depend on.
  useEffect(() => {
    preview.mutate({
      subscriptionId: subscription.id,
      req: { price_id: priceId },
    });
  }, [subscription.id, priceId]);

  const result = preview.data;
  let subTitle = "Checking what the change costs…";
  if (result && !result.success) {
    subTitle = result.error.message;
  } else if (result?.success) {
    const amount = formatMinorAmount(
      result.data.amount,
      result.data.currency_code || "USD",
    );
    const credit = result.data.action === "credit";
    const currentPeriod = subscription.yearly ? "year" : "month";
    if (newPeriod) {
      const after = price ? ` After that, it's ${price} a ${unit}.` : "";
      subTitle = credit
        ? `${plan} starts today and renews every ${unit}. The unused part of your current ${currentPeriod} becomes ${amount} of credit toward your next payments.`
        : `${plan} starts today and renews every ${unit}. You pay ${amount} now, with the unused part of your current ${currentPeriod} taken off.${after}`;
    } else {
      const period = yearly ? "this billing year" : "this month";
      const then = price ? `, then ${price} a ${unit}` : "";
      subTitle = credit
        ? `${plan} starts right away. The unused part of ${current} ${period} becomes ${amount} of credit toward your next payments.`
        : `${plan} starts right away. You pay ${amount} now for the rest of ${period}${then}.`;
    }
  }

  return (
    <ConfirmModal
      title={title}
      subTitle={subTitle}
      pending={!result?.success || change.isPending}
      onClose={onClose}
      onConfirm={() =>
        change.mutate(
          { subscriptionId: subscription.id, req: { price_id: priceId } },
          {
            onSuccess: (res) => {
              if (res.success) {
                createToast({
                  title: samePlan
                    ? `Switched to ${yearly ? "yearly" : "monthly"} billing`
                    : `Switched to ${plan}`,
                  message: done,
                  type: "success",
                });
                onClose();
              } else {
                createToast({
                  title: samePlan
                    ? "Couldn't change the billing"
                    : `Couldn't switch to ${plan}`,
                  message: res.error.message,
                  type: "error",
                });
              }
            },
          },
        )
      }
    />
  );
}
