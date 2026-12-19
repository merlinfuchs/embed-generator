import { ChevronDownIcon, PlusCircleIcon } from "@heroicons/react/20/solid";
import clsx from "clsx";
import { useEffect, useMemo, useState } from "react";
import { useGuildsQuery } from "../api/queries";
import { guildIconUrl } from "../discord/cdn";
import Picker, { PickerItem, PickerOption, pickerTriggerProps } from "./Picker";
import MascotLoader from "./MascotLoader";
import SelectDropdown from "./SelectDropdown";
import { useToasts } from "../util/toasts";
import { useDefaultGuild } from "../util/guilds";

interface Props {
  guildId: string | null;
  onChange: (guildID: string | null) => void;
}

export default function GuildSelect({ guildId, onChange }: Props) {
  const { data: guilds } = useGuildsQuery();
  const toast = useToasts((state) => state.create);

  useEffect(() => {
    if (guilds?.success === false) {
      toast({
        title: "Couldn't load your servers",
        message: guilds.error.message,
        type: "error",
      });
    }
  }, [guilds]);

  const guild = useMemo(
    () => guilds?.success && guilds.data.find((g) => g.id === guildId),
    [guilds, guildId],
  );

  useDefaultGuild(guildId, onChange);

  function selectGuild(guildId: string) {
    onChange(guildId);
    setOpen(false);
  }

  const [open, setOpen] = useState(false);

  return (
    <Picker
      open={open}
      onOpenChange={setOpen}
      className="px-3 rounded-lg bg-ink-900 relative flex items-center h-10 select-none"
    >
      <button
        type="button"
        {...pickerTriggerProps}
        onClick={() => setOpen((prev) => !prev)}
        className="flex-auto text-left"
      >
        {!guilds ? (
          <div className="flex items-center space-x-2">
            <MascotLoader muted className="h-5 w-5" />
            <div className="text-mist-400">Loading servers</div>
          </div>
        ) : guild ? (
          <div className="flex items-center space-x-2 cursor-pointer w-full">
            <img
              alt=""
              src={guildIconUrl(guild)}
              className="guild icon url w-7 h-7 rounded-full flex-none"
            />
            <div className="text-lg text-mist-300 flex-auto truncate">
              {guild.name}
            </div>
            <ChevronDownIcon
              className={clsx(
                "text-white w-5 h-5 flex-none transition-transform",
                open && "rotate-180",
              )}
            />
          </div>
        ) : (
          <div className="text-mist-300">Select server</div>
        )}
      </button>
      {open && (
        <SelectDropdown>
          {guilds?.success &&
            guilds.data.map((g) => (
              <PickerOption
                key={g.id}
                selected={g.id === guildId}
                className="py-2 flex space-x-2 items-center rounded-lg px-3 data-[active]:bg-ink-700 cursor-pointer w-full text-left"
                onClick={() => selectGuild(g.id)}
              >
                <img
                  src={guildIconUrl(g)}
                  alt="icon"
                  className="h-7 w-7 rounded-full"
                />
                <div className="text-mist-300">{g.name}</div>
              </PickerOption>
            ))}
          <PickerItem>
            {(props) => (
              <a
                {...props}
                // Pinned to the bottom, so it can be reached without scrolling past every server.
                className="sticky bottom-0 bg-ink-900 border-t border-white/10 py-2 flex space-x-2 items-center data-[active]:bg-ink-700 cursor-pointer px-3 w-full"
                href="/invite"
              >
                <PlusCircleIcon className="w-7 h-7 text-mist-300" />
                <div className="text-mist-300">Invite the bot</div>
              </a>
            )}
          </PickerItem>
        </SelectDropdown>
      )}
    </Picker>
  );
}
