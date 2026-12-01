import { usePremiumPlansQuery } from "../api/queries";
import type {
  GetPremiumPlanFeaturesResponseDataWire,
  PremiumPlanWire,
} from "../api/wire";

export type Limit =
  | "max_saved_messages"
  | "max_saved_message_versions"
  | "max_scheduled_messages"
  | "max_forms"
  | "max_custom_commands"
  | "max_actions_per_component"
  | "max_ai_prompts_per_month";

// The names of the plans in the config that the app has copy for.
export const PREMIUM_PLAN = "Premium";
export const ULTIMATE_PLAN = "Ultimate";

/** The plans that can be bought, from the cheapest to the most expensive. */
export function usePlans() {
  const { data } = usePremiumPlansQuery();
  // The free plan comes first, without a name.
  return data?.success ? data.data.filter((p) => p.plan !== "") : null;
}

export function usePlan(name: string) {
  return usePlans()?.find((p) => p.plan === name);
}

/** The Paddle price of the plan's subscription, the yearly one if asked for and sold. */
export function subscriptionPriceId(
  plan: PremiumPlanWire | undefined,
  yearly: boolean,
) {
  if (!plan) return "";
  return (yearly && plan.paddle_yearly_price_id) || plan.paddle_price_id;
}

/**
 * The plans that raise the limit above what the features allow, cheapest
 * first. None while either is unknown.
 */
export function upgradesFor(
  limit: Limit,
  features: GetPremiumPlanFeaturesResponseDataWire | null,
  plans: GetPremiumPlanFeaturesResponseDataWire[] | null,
) {
  if (!features || !plans) return [];

  return plans.filter((p) => p[limit] > features[limit]);
}

/**
 * How many whole months a year at the yearly price saves over 12 monthly payments, or 0. Prices
 * converted to another currency are rounded, so a year at 10 times the monthly price can come out
 * a cent off and still counts as 2 months.
 */
export function monthsFree(monthly: number, yearly: number) {
  if (monthly <= 0) return 0;
  return Math.max(Math.floor(12 - yearly / monthly + 0.01), 0);
}
