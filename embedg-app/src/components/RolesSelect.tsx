import { CheckIcon, ChevronDownIcon } from "@heroicons/react/20/solid";
import clsx from "clsx";
import { useMemo, useState } from "react";
import Picker, { PickerOption, pickerTriggerProps } from "./Picker";
import SelectDropdown from "./SelectDropdown";
import { useGuildRolesQuery } from "../api/queries";
import { colorIntToHex } from "../util/discord";

interface Props {
  guildId: string | null;
  roleIds: string[];
  onChange: (roleId: string[]) => void;
  /** How many roles can be picked. Without it there's no limit. */
  max?: number;
}

export function RolesSelect({ guildId, roleIds, onChange, max }: Props) {
  const { data: roles } = useGuildRolesQuery(guildId);

  const firstRole = useMemo(
    () => roles?.success && roles.data.find((r) => r.id === roleIds[0]),
    [roles, roleIds[0]],
  );

  const atMax = max !== undefined && roleIds.length >= max;

  function toggleRole(roleId: string) {
    if (roleIds.includes(roleId)) {
      onChange(roleIds.filter((r) => r !== roleId));
      return;
    } else if (!atMax) {
      onChange([...roleIds, roleId]);
    }
  }

  const [open, setOpen] = useState(false);

  return (
    <Picker
      open={open}
      onOpenChange={setOpen}
      className="px-3 h-10 flex items-center rounded-lg bg-ink-900 relative select-none"
    >
      <button
        type="button"
        {...pickerTriggerProps}
        onClick={() => setOpen((prev) => !prev)}
        className="flex-auto text-left"
      >
        {firstRole ? (
          <div className="flex items-center space-x-2 cursor-pointer w-full">
            <div className="flex-auto flex space-x-2 items-center">
              <div
                className="h-4 w-4 rounded-full"
                style={{ backgroundColor: colorIntToHex(firstRole.color) }}
              ></div>
              <div className="text-mist-300 truncate">{firstRole.name}</div>
              {roleIds.length > 1 && (
                <div className="text-mist-400 font-light">
                  + {roleIds.length - 1} others
                </div>
              )}
            </div>
            <ChevronDownIcon
              className={clsx(
                "text-white w-5 h-5 flex-none transition-transform",
                open && "rotate-180",
              )}
            />
          </div>
        ) : (
          <div className="text-mist-300">Select roles</div>
        )}
      </button>
      {open && (
        <SelectDropdown>
          {roles?.success && roles.data.length ? (
            roles.data.map((r) => (
              <PickerOption
                key={r.id}
                aria-pressed={roleIds.includes(r.id)}
                disabled={atMax && !roleIds.includes(r.id)}
                className={clsx(
                  "py-2 flex space-x-2 items-center data-[active]:bg-ink-700 rounded-lg cursor-pointer px-3 w-full text-left",
                  roleIds.includes(r.id) && "bg-ink-700/50",
                  atMax &&
                    !roleIds.includes(r.id) &&
                    "opacity-50 cursor-not-allowed",
                )}
                onClick={() => toggleRole(r.id)}
              >
                <div
                  className="h-4 w-4 rounded-full"
                  style={{ backgroundColor: colorIntToHex(r.color) }}
                ></div>
                <div className="text-mist-300 truncate flex-auto">{r.name}</div>
                {roleIds.includes(r.id) && (
                  <CheckIcon className="h-5 w-5 text-mist-300" />
                )}
              </PickerOption>
            ))
          ) : (
            <div className="p-2 text-mist-300">No roles found</div>
          )}
        </SelectDropdown>
      )}
    </Picker>
  );
}
