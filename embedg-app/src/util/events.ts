import type { EventTriggerWire } from "../api/wire";

export type TriggerEvent = "MEMBER_JOIN" | "MEMBER_LEAVE";

export const EVENT_OPTIONS: { value: TriggerEvent; label: string }[] = [
  { value: "MEMBER_JOIN", label: "Member joins" },
  { value: "MEMBER_LEAVE", label: "Member leaves" },
];

/** What a trigger waits for, to finish "When ...". */
export function eventDescription(event: string) {
  switch (event) {
    case "MEMBER_JOIN":
      return "a member joins";
    case "MEMBER_LEAVE":
      return "a member leaves";
    default:
      return "something happens";
  }
}

/** Stopped ones were disabled by the server, which says why. */
export function triggerState(trigger: EventTriggerWire) {
  if (trigger.enabled) return "active";
  return trigger.last_error ? "stopped" : "paused";
}
