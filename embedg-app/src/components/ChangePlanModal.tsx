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
  onClose: () => void;
}

/** Moves a subscription to another plan right away, after showing what that costs now. */
export default function ChangePlanModal({
  subscription,
  plan,
  priceId,
  onClose,
}: Props) {
  const preview = useSubscriptionPlanPreviewMutation();
  const change = useSubscriptionActionMutation("change-plan");
  const createToast = useToasts((s) => s.create);
  const monthlyPrice = usePlanPrices()[priceId];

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
    const then = monthlyPrice ? `, then ${monthlyPrice} a month` : "";
    subTitle =
      result.data.action === "credit"
        ? `${plan} starts right away. The unused part of ${subscription.plan || "your plan"} this month becomes ${amount} of credit toward your next payments.`
        : `${plan} starts right away. You pay ${amount} now for the rest of this month${then}.`;
  }

  return (
    <ConfirmModal
      title={`Switch this server to ${plan}?`}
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
                  title: `Switched to ${plan}`,
                  message: `This server now has ${plan}.`,
                  type: "success",
                });
                onClose();
              } else {
                createToast({
                  title: `Couldn't switch to ${plan}`,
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
