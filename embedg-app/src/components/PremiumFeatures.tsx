import {
  FireIcon,
  CpuChipIcon,
  CommandLineIcon,
  TagIcon,
  ClockIcon,
  PaperAirplaneIcon,
} from "@heroicons/react/24/outline";
import { HeartIcon } from "@heroicons/react/24/solid";
import { PREMIUM_PLAN, usePlan } from "../util/plans";

export default function PremiumFeatures() {
  const premium = usePlan(PREMIUM_PLAN);

  return (
    <div className="space-y-5 px-3 py-2">
      <div className="flex items-center gap-4">
        <span className="flex h-9 w-9 flex-none items-center justify-center rounded-full bg-amber-400/15 text-amber-300">
          <CpuChipIcon className="h-4 w-4" />
        </span>
        <div className="text-mist-300 text-sm">
          Get way more prompts for the{" "}
          <span className="font-medium text-white">AI assistant</span> that
          builds and changes your messages
        </div>
      </div>
      <div className="flex items-center gap-4">
        <span className="flex h-9 w-9 flex-none items-center justify-center rounded-full bg-amber-400/15 text-amber-300">
          <TagIcon className="h-4 w-4" />
        </span>
        <div className="text-mist-300 text-sm">
          Give the bot{" "}
          <span className="font-medium text-white">
            your own name and avatar
          </span>{" "}
          in your server, or add your custom bot for custom commands
        </div>
      </div>
      <div className="flex items-center gap-4">
        <span className="flex h-9 w-9 flex-none items-center justify-center rounded-full bg-amber-400/15 text-amber-300">
          <CommandLineIcon className="h-4 w-4" />
        </span>
        <div className="text-mist-300 text-sm">
          Add <span className="font-medium text-white">custom commands</span>{" "}
          with your own branding to your server that can be used by anyone
        </div>
      </div>
      {premium && (
        <div className="flex items-center gap-4">
          <span className="flex h-9 w-9 flex-none items-center justify-center rounded-full bg-amber-400/15 text-amber-300">
            <FireIcon className="h-4 w-4" />
          </span>
          <div className="text-mist-300 text-sm">
            Add up to{" "}
            <span className="font-medium text-white">
              {premium.max_actions_per_component} actions
            </span>{" "}
            to each interactive component and save up to{" "}
            <span className="font-medium text-white">
              {premium.max_saved_messages} messages
            </span>
          </div>
        </div>
      )}
      <div className="flex items-center gap-4">
        <span className="flex h-9 w-9 flex-none items-center justify-center rounded-full bg-amber-400/15 text-amber-300">
          <PaperAirplaneIcon className="h-4 w-4" />
        </span>
        <div className="text-mist-300 text-sm">
          Let buttons, select menus and commands{" "}
          <span className="font-medium text-white">
            send messages to other channels
          </span>
          , like reports to a staff channel
        </div>
      </div>
      <div className="flex items-center gap-4">
        <span className="flex h-9 w-9 flex-none items-center justify-center rounded-full bg-amber-400/15 text-amber-300">
          <ClockIcon className="h-4 w-4" />
        </span>
        <div className="text-mist-300 text-sm">
          Create{" "}
          <span className="font-medium text-white">
            {premium
              ? `up to ${premium.max_periodic_scheduled_messages}`
              : "more"}{" "}
            scheduled messages
          </span>{" "}
          that repeat or are sent on several dates
        </div>
      </div>
      <div className="flex items-center gap-4">
        <span className="flex h-9 w-9 flex-none items-center justify-center rounded-full bg-amber-400/15 text-red">
          <HeartIcon className="h-4 w-4" />
        </span>
        <div className="text-mist-300 text-sm">
          By subscribing to premium you make sure that Embed Generator can
          continue to exist and be updated
        </div>
      </div>
    </div>
  );
}
