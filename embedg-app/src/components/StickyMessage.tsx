import {
  MapPinIcon,
  PencilSquareIcon,
  TrashIcon,
} from "@heroicons/react/20/solid";
import { useQueryClient } from "@tanstack/react-query";
import clsx from "clsx";
import { useState } from "react";
import { useStickyMessageDeleteMutation } from "../api/mutations";
import { useGuildChannelsQuery } from "../api/queries";
import type { StickyMessageWire } from "../api/wire";
import { useSendSettingsStore } from "../state/sendSettings";
import { formatCooldown, stickyState } from "../util/sticky";
import { useToasts } from "../util/toasts";
import ConfirmModal from "./ConfirmModal";
import StickyMessageForm from "./StickyMessageForm";

const stateBadges = {
  active: ["Active", "bg-green/15 text-green"],
  paused: ["Paused", "bg-ink-600 text-mist-300"],
  stopped: ["Stopped", "bg-red/15 text-red"],
} as const;

export default function StickyMessage({ msg }: { msg: StickyMessageWire }) {
  const guildId = useSendSettingsStore((s) => s.guildId);
  const createToast = useToasts((s) => s.create);
  const { data: channels } = useGuildChannelsQuery(guildId);
  const channel = channels?.success
    ? channels.data.find((c) => c.id === msg.channel_id)
    : undefined;

  const [manage, setManage] = useState(false);
  const [deleteModal, setDeleteModal] = useState(false);
  const queryClient = useQueryClient();
  const deleteMutation = useStickyMessageDeleteMutation();

  function remove() {
    deleteMutation.mutate(
      { stickyId: msg.id, guildId: guildId! },
      {
        onSuccess: (res) => {
          if (res.success) {
            queryClient.invalidateQueries({
              queryKey: ["sticky-messages", guildId],
            });
          } else {
            createToast({
              title: "Failed to delete sticky message",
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
      <StickyMessageForm msg={msg} onDone={() => setManage(false)} cancelable />
    );
  }

  const state = stickyState(msg);
  const [label, badge] = stateBadges[state];

  return (
    <div
      className={clsx(
        "bg-ink-700 rounded-lg flex justify-between items-start py-4 px-5 gap-3",
        msg.last_error && "ring-1 ring-red/70",
      )}
    >
      <div className="flex-auto min-w-0">
        <div className="flex items-center space-x-2 text-lg mb-1">
          <MapPinIcon className="text-mist-500 h-6 w-6 flex-none" />
          <div className="text-white truncate">{msg.name}</div>
          <div
            className={clsx(
              "flex-none rounded-full px-2 py-0.5 text-xs font-medium",
              badge,
            )}
          >
            {label}
          </div>
        </div>
        <div className="text-mist-400 text-sm font-light">
          {channel ? `#${channel.name}` : "Unknown channel"}, at most every{" "}
          {formatCooldown(msg.cooldown_seconds)}
        </div>
        {msg.last_posted_at && (
          <div className="text-mist-500 text-sm font-light">
            Last posted {new Date(msg.last_posted_at).toLocaleString()}
          </div>
        )}
        {msg.last_error && (
          <div className="text-red text-sm font-light whitespace-pre-line">
            {`Stopped: ${msg.last_error}`}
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
          title="Are you sure that you want to delete the sticky message?"
          subTitle="It stops being posted and the message in the channel is deleted. The saved message stays."
          onClose={() => setDeleteModal(false)}
          pending={deleteMutation.isPending}
          onConfirm={remove}
        />
      )}
    </div>
  );
}
