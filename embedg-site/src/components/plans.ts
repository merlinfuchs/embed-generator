import { useEffect, useState } from "react";

// The limits of each plan, from the server's config. The site is built without a server, so they
// load when the page opens. Self-hosted servers show their own plans this way.

export interface PlanLimits {
  plan: string;
  max_saved_messages: number;
  max_saved_message_versions: number;
  max_actions_per_component: number;
  advanced_action_types: boolean;
  max_ai_prompts_per_month: number;
  custom_bot: boolean;
  bot_profile: boolean;
  max_custom_commands: number;
  max_image_upload_size: number;
  max_scheduled_messages: number;
  max_periodic_scheduled_messages: number;
  max_sticky_messages: number;
  max_forms: number;
  embed_link_attribution: boolean;
  audit_log_days: number;
}

export type Plans =
  | { status: "loading" }
  | { status: "error" }
  | { status: "loaded"; free: PlanLimits; paid: PlanLimits[] };

export function usePlans(): Plans {
  const [plans, setPlans] = useState<Plans>({ status: "loading" });

  useEffect(() => {
    let cancelled = false;
    fetch("/api/premium/plans")
      .then((res) => res.json())
      .then((res: { success: boolean; data?: PlanLimits[] }) => {
        // The free plan comes first, without a name.
        const free = res.data?.find((p) => p.plan === "");
        if (!res.success || !free) throw new Error("no plans");
        if (!cancelled) {
          setPlans({
            status: "loaded",
            free,
            paid: res.data!.filter((p) => p.plan !== ""),
          });
        }
      })
      .catch(() => {
        if (!cancelled) setPlans({ status: "error" });
      });
    return () => {
      cancelled = true;
    };
  }, []);

  return plans;
}

export function formatMB(bytes: number): string {
  return `${Math.round(bytes / 1_000_000)} MB`;
}
