import {
  PencilSquareIcon,
  TrashIcon,
  UserMinusIcon,
  UserPlusIcon,
} from "@heroicons/react/20/solid";
import { useQueryClient } from "@tanstack/react-query";
import clsx from "clsx";
import { useState } from "react";
import { useEventTriggerDeleteMutation } from "../api/mutations";
import { useGuildChannelsQuery } from "../api/queries";
import type { EventTriggerWire } from "../api/wire";
import { useSendSettingsStore } from "../state/sendSettings";
import { eventDescription, triggerState } from "../util/events";
import { useToasts } from "../util/toasts";
import ConfirmModal from "./ConfirmModal";
import EventTriggerForm from "./EventTriggerForm";
import { StateBadge } from "./ScheduledMessage";

export function EventIcon({
  event,
  className,
}: {
  event: string;
  className?: string;
}) {
  const Icon = event === "MEMBER_LEAVE" ? UserMinusIcon : UserPlusIcon;
  return <Icon className={className} />;
}

export default function EventTrigger({
  trigger,
}: {
  trigger: EventTriggerWire;
}) {
  const guildId = useSendSettingsStore((s) => s.guildId);
  const createToast = useToasts((s) => s.create);
  const { data: channels } = useGuildChannelsQuery(guildId);
  const channel = channels?.success
    ? channels.data.find((c) => c.id === trigger.channel_id)
    : undefined;

  const [manage, setManage] = useState(false);
  const [deleteModal, setDeleteModal] = useState(false);
  const queryClient = useQueryClient();
  const deleteMutation = useEventTriggerDeleteMutation();

  function remove() {
    deleteMutation.mutate(
      { triggerId: trigger.id, guildId: guildId! },
      {
        onSuccess: (res) => {
          if (res.success) {
            queryClient.invalidateQueries({
              queryKey: ["event-triggers", guildId],
            });
          } else {
            createToast({
              title: "Failed to delete event trigger",
              message: res.error.message,
              type: "error",
            });
          }
        },
      },
    );
  }

  if (manage) {
    return (
      <EventTriggerForm
        trigger={trigger}
        onDone={() => setManage(false)}
        cancelable
      />
    );
  }

  return (
    <div
      className={clsx(
        "bg-ink-700 rounded-lg flex justify-between items-start py-4 px-5 gap-3",
        trigger.last_error && "ring-1 ring-red/70",
      )}
    >
      <div className="flex-auto min-w-0">
        <div className="flex items-center space-x-2 text-lg mb-1">
          <EventIcon
            event={trigger.event}
            className="text-mist-500 h-6 w-6 flex-none"
          />
          <div className="text-white truncate">{trigger.name}</div>
          <StateBadge state={triggerState(trigger)} />
        </div>
        <div className="text-mist-400 text-sm font-light">
          When {eventDescription(trigger.event)}, sends to{" "}
          {channel ? `#${channel.name}` : "an unknown channel"}
        </div>
        {trigger.last_triggered_at && (
          <div className="text-mist-500 text-sm font-light">
            Last sent {new Date(trigger.last_triggered_at).toLocaleString()}
          </div>
        )}
        {trigger.last_error && (
          <div className="text-red text-sm font-light whitespace-pre-line">
            {`Stopped: ${trigger.last_error}`}
          </div>
        )}
      </div>
      <div className="flex flex-none items-center space-x-4 md:space-x-3">
        <button
          type="button"
          aria-label="Delete"
          className="flex items-center text-mist-300 hover:text-white cursor-pointer md:bg-ink-900 md:rounded-lg md:px-2 md:py-1"
          onClick={() => setDeleteModal(true)}
        >
          <TrashIcon className="h-5 w-5" />
          <div className="hidden md:block ml-2">Delete</div>
        </button>
        <button
          type="button"
          aria-label="Manage"
          className="flex items-center text-mist-300 hover:text-white cursor-pointer md:bg-ink-900 md:rounded-lg md:px-2 md:py-1"
          onClick={() => setManage(true)}
        >
          <PencilSquareIcon className="h-5 w-5" />
          <div className="hidden md:block ml-2">Manage</div>
        </button>
      </div>
      {deleteModal && (
        <ConfirmModal
          title="Are you sure that you want to delete the event trigger?"
          subTitle="Its message stops being sent. The saved message stays."
          onClose={() => setDeleteModal(false)}
          pending={deleteMutation.isPending}
          onConfirm={remove}
        />
      )}
    </div>
  );
}
