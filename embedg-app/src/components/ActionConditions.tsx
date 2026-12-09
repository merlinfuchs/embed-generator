import { PlusIcon, TrashIcon } from "@heroicons/react/20/solid";
import {
  ACTION_CONDITION_TEXT_LIMIT,
  ACTION_CONDITIONS_LIMIT,
  type ActionCondition,
  type ActionUserRef,
} from "../discord/schema";
import type { ActionUserSource } from "./Action";
import ActionMemberSelect from "./ActionMemberSelect";
import PermissionsSelect from "./PermissionsSelect";
import PremiumSuggest from "./PremiumSuggest";
import { RolesSelect } from "./RolesSelect";
import { useVariablesSettings } from "../state/variables";

interface Props {
  guildId: string | null;
  conditions: ActionCondition[];
  onChange: (conditions: ActionCondition[]) => void;
  /** Who else the conditions can check besides whoever used it. */
  userSources?: ActionUserSource[];
  /** Whether comparing text and ranking members are locked behind premium. */
  advancedLocked: boolean;
}

type ConditionType = ActionCondition["type"];

const conditionLabels: Record<ConditionType, string> = {
  has_permissions: "Has Permissions",
  has_roles: "Has All Roles",
  lacks_roles: "Has None of the Roles",
  not_self: "Isn't Whoever Uses It",
  outranks: "Ranks Below Whoever Uses It",
  compare: "Text Matches",
};

/** The types that check a member other than whoever used it. */
const otherMemberTypes: ConditionType[] = ["not_self", "outranks"];
const premiumTypes: ConditionType[] = ["outranks", "compare"];

function newCondition(
  type: ConditionType,
  user: ActionUserRef | undefined,
): ActionCondition {
  switch (type) {
    case "has_permissions":
      return { type, user, permissions: "0" };
    case "has_roles":
    case "lacks_roles":
      return { type, user, role_ids: [] };
    case "not_self":
    case "outranks":
      return { type, user: user ?? { source: "invoker" } };
    case "compare":
      return { type, text: "", operator: "equals", value: "" };
  }
}

export default function ActionConditions({
  guildId,
  conditions,
  onChange,
  userSources,
  advancedLocked,
}: Props) {
  const firstOther = userSources?.[0]?.ref;
  const channelVariable = useVariablesSettings()?.enabled
    ? "{channel.id}"
    : "{{.Channel.ID}}";

  function update(j: number, condition: ActionCondition) {
    onChange(conditions.map((c, k) => (k === j ? condition : c)));
  }

  function setType(j: number, type: ConditionType) {
    const current = conditions[j];
    let user = "user" in current ? current.user : undefined;
    if (
      otherMemberTypes.includes(type) &&
      (!user || user.source === "invoker")
    ) {
      user = firstOther;
    }
    update(j, newCondition(type, user));
  }

  const inputClass =
    "bg-ink-900 px-3 py-2 rounded-lg text-white placeholder:text-mist-500 min-w-0";
  const selectClass =
    "bg-ink-900 rounded-lg p-2 font-light cursor-pointer text-white max-w-full";

  return (
    <div className="space-y-3">
      {conditions.length > 0 && (
        <div className="rounded-lg bg-ink-900/50 divide-y divide-white/5">
          {conditions.map((condition, j) => {
            const user = "user" in condition ? condition.user : undefined;
            const locked =
              advancedLocked && premiumTypes.includes(condition.type);
            const needsOther = otherMemberTypes.includes(condition.type);

            return (
              <div
                // biome-ignore lint/suspicious/noArrayIndexKey: conditions have no IDs, and every field shows what the store holds
                key={j}
                className="p-3 space-y-3"
              >
                <div className="flex items-start gap-2">
                  <div className="flex flex-wrap gap-2 flex-auto min-w-0">
                    {condition.type !== "compare" &&
                      (!!userSources?.length || !!user) && (
                        <ActionMemberSelect
                          value={user}
                          onChange={(user) =>
                            update(j, { ...condition, user } as ActionCondition)
                          }
                          userSources={userSources ?? []}
                          allowInvoker={!needsOther}
                          hideLabel
                        />
                      )}
                    <select
                      aria-label="Condition"
                      className={selectClass}
                      value={condition.type}
                      onChange={(e) =>
                        setType(j, e.target.value as ConditionType)
                      }
                    >
                      {(Object.keys(conditionLabels) as ConditionType[])
                        .filter(
                          (t) =>
                            t === condition.type ||
                            !otherMemberTypes.includes(t) ||
                            !!firstOther,
                        )
                        .map((t) => (
                          <option key={t} value={t}>
                            {conditionLabels[t]}
                            {advancedLocked && premiumTypes.includes(t)
                              ? " (Premium)"
                              : ""}
                          </option>
                        ))}
                    </select>
                  </div>
                  <button
                    type="button"
                    aria-label="Remove condition"
                    className="flex-none text-mist-300 hover:text-white p-2"
                    onClick={() =>
                      onChange(conditions.filter((_, k) => k !== j))
                    }
                  >
                    <TrashIcon className="h-5 w-5" />
                  </button>
                </div>

                {locked ? (
                  <PremiumSuggest />
                ) : condition.type === "has_permissions" ? (
                  <PermissionsSelect
                    permissions={condition.permissions}
                    onChange={(permissions) =>
                      update(j, { ...condition, permissions })
                    }
                  />
                ) : condition.type === "has_roles" ||
                  condition.type === "lacks_roles" ? (
                  <RolesSelect
                    guildId={guildId}
                    roleIds={condition.role_ids}
                    onChange={(role_ids) =>
                      update(j, { ...condition, role_ids })
                    }
                  />
                ) : condition.type === "compare" ? (
                  <div className="space-y-1.5">
                    <div className="flex flex-col md:flex-row gap-2">
                      <input
                        type="text"
                        aria-label="Text"
                        className={`${inputClass} md:flex-1`}
                        maxLength={ACTION_CONDITION_TEXT_LIMIT}
                        value={condition.text}
                        placeholder={channelVariable}
                        onChange={(e) =>
                          update(j, { ...condition, text: e.target.value })
                        }
                      />
                      <select
                        aria-label="Comparison"
                        className={`${selectClass} md:flex-none`}
                        value={condition.operator}
                        onChange={(e) =>
                          update(j, {
                            ...condition,
                            operator: e.target
                              .value as typeof condition.operator,
                          })
                        }
                      >
                        <option value="equals">Is</option>
                        <option value="not_equals">Isn't</option>
                        <option value="contains">Contains</option>
                      </select>
                      <input
                        type="text"
                        aria-label="Value"
                        className={`${inputClass} md:flex-1`}
                        maxLength={ACTION_CONDITION_TEXT_LIMIT}
                        value={condition.value}
                        placeholder="Value"
                        onChange={(e) =>
                          update(j, { ...condition, value: e.target.value })
                        }
                      />
                    </div>
                    <div className="text-mist-500 text-sm">
                      Variables like {channelVariable} are filled in. Case and
                      spaces at either end don't matter.
                    </div>
                  </div>
                ) : condition.type === "outranks" ? (
                  <div className="text-mist-500 text-sm">
                    The server owner ranks above everyone. Members with the same
                    highest role don't pass.
                  </div>
                ) : null}
              </div>
            );
          })}
        </div>
      )}

      {conditions.length < ACTION_CONDITIONS_LIMIT && (
        <button
          type="button"
          className="flex items-center gap-1 text-sm text-mist-300 hover:text-white"
          onClick={() =>
            onChange([...conditions, newCondition("has_roles", undefined)])
          }
        >
          <PlusIcon className="h-4 w-4" />
          Add Condition
        </button>
      )}
    </div>
  );
}
