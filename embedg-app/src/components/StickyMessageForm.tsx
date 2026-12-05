import {
  ArrowRightIcon,
  ArrowUpTrayIcon,
  ClipboardIcon,
  MapPinIcon,
  XMarkIcon,
} from "@heroicons/react/20/solid";
import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useStickyMessageSaveMutation } from "../api/mutations";
import { useGuildChannelsQuery } from "../api/queries";
import type { StickyMessageWire } from "../api/wire";
import { isThreadOnlyChannel } from "../discord/util";
import { useSendSettingsStore } from "../state/sendSettings";
import { cooldownOptions } from "../util/sticky";
import { useToasts } from "../util/toasts";
import { ChannelSelect } from "./ChannelSelect";
import CheckBox from "./CheckBox";
import EditorInput from "./EditorInput";
import SavedMessageSelect from "./SavedMessageSelect";
import SegmentedControl from "./SegmentedControl";

interface Props {
  /** The sticky message to edit, left out to create one. */
  msg?: StickyMessageWire;
  onDone: () => void;
  cancelable: boolean;
}

export default function StickyMessageForm({ msg, onDone, cancelable }: Props) {
  const guildId = useSendSettingsStore((s) => s.guildId);
  const createToast = useToasts((s) => s.create);
  const { data: channels } = useGuildChannelsQuery(guildId);

  const [name, setName] = useState(msg?.name ?? "");
  const [channelId, setChannelId] = useState<string | null>(
    msg?.channel_id ?? null,
  );
  const [savedMessageId, setSavedMessageId] = useState<string | null>(
    msg?.saved_message_id ?? null,
  );
  const [cooldown, setCooldown] = useState(msg?.cooldown_seconds ?? 15);
  // Saving a stopped one is how it's started again, once the problem is fixed.
  const [enabled, setEnabled] = useState(
    msg ? msg.enabled || !!msg.last_error : true,
  );

  const channel = channels?.success
    ? channels.data.find((c) => c.id === channelId)
    : undefined;
  const isForum = isThreadOnlyChannel(channel?.type);

  const queryClient = useQueryClient();
  const saveMutation = useStickyMessageSaveMutation();

  function save() {
    if (!name || !guildId || !channelId || !savedMessageId || isForum) {
      createToast({
        title: "Some required fields are missing",
        message: "Set a name, a saved message and a channel you can chat in.",
        type: "error",
      });
      return;
    }

    saveMutation.mutate(
      {
        guildId,
        stickyId: msg?.id ?? null,
        req: {
          name,
          channel_id: channelId,
          saved_message_id: savedMessageId,
          cooldown_seconds: cooldown,
          enabled,
        },
      },
      {
        onSuccess: (res) => {
          if (res.success) {
            queryClient.invalidateQueries({
              queryKey: ["sticky-messages", guildId],
            });
            onDone();
          } else {
            createToast({
              title: "Failed to save sticky message",
              message: res.error.message,
              type: "error",
            });
          }
        },
      },
    );
  }

  const SaveIcon = msg ? ClipboardIcon : ArrowUpTrayIcon;

  return (
    <div className="bg-ink-700 p-5 rounded-lg">
      <div className="flex items-center justify-between space-x-2 text-lg mb-5">
        <div className="text-white truncate flex space-x-2 items-center">
          <MapPinIcon className="text-mist-500 h-6 w-6 flex-none" />
          <div className="truncate">
            {msg ? msg.name : "New Sticky Message"}
          </div>
        </div>
        <div className="flex flex-none items-center space-x-4 md:space-x-3">
          {cancelable && (
            <button
              type="button"
              className="flex items-center text-mist-300 hover:text-white cursor-pointer md:bg-ink-900 md:rounded-lg md:px-2 md:py-1"
              aria-label="Cancel"
              onClick={onDone}
            >
              <XMarkIcon className="h-5 w-5" />
              <div className="hidden md:block ml-2">Cancel</div>
            </button>
          )}
          <button
            type="button"
            className="flex items-center text-white cursor-pointer bg-azure-500 hover:bg-azure-400 rounded-lg px-2 py-1 disabled:opacity-60"
            disabled={saveMutation.isPending}
            onClick={save}
          >
            <SaveIcon className="h-5 w-5" />
            <div className="ml-2">{msg ? "Save" : "Create"}</div>
          </button>
        </div>
      </div>
      <div className="space-y-5">
        <div className="flex space-x-3">
          <EditorInput
            label="Name"
            type="text"
            maxLength={32}
            value={name}
            onChange={setName}
            className="flex-auto"
          />
          {msg && (
            <div>
              <div className="uppercase text-mist-300 text-sm font-medium mb-1.5">
                Enabled
              </div>
              <CheckBox
                label="Enabled"
                checked={enabled}
                onChange={setEnabled}
                height={10}
              />
            </div>
          )}
        </div>
        <div className="flex space-x-3 items-end">
          <div className="flex-auto w-1/2">
            <div className="uppercase text-mist-300 text-sm font-medium mb-1.5">
              Saved Message
            </div>
            <SavedMessageSelect
              guildId={guildId}
              messageId={savedMessageId}
              onChange={setSavedMessageId}
            />
          </div>
          <div className="flex-none pb-2">
            <ArrowRightIcon className="h-5 w-5 text-mist-300" />
          </div>
          <div className="flex-auto w-1/2">
            <div className="uppercase text-mist-300 text-sm font-medium mb-1.5">
              Channel
            </div>
            <ChannelSelect
              guildId={guildId}
              channelId={channelId}
              onChange={setChannelId}
            />
          </div>
        </div>
        {isForum && (
          <div className="text-amber-300 text-sm font-light">
            A forum or media channel has no messages of its own to stay below.
            Pick one of its posts instead.
          </div>
        )}
        <div>
          <div className="uppercase text-mist-300 text-sm font-medium mb-1.5">
            Wait between posts
          </div>
          <SegmentedControl
            options={cooldownOptions(cooldown)}
            value={String(cooldown)}
            onChange={(v) => setCooldown(Number(v))}
          />
          <div className="mt-2 text-mist-400 text-sm font-light">
            In a busy channel the message moves to the bottom at most this
            often. It can take up to 30 seconds to notice a new message in a
            quiet channel.
          </div>
        </div>
      </div>
    </div>
  );
}
