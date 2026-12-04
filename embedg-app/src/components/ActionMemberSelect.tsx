import type { ActionUserRef } from "../discord/schema";
import type { ActionUserSource } from "./Action";

interface Props {
  value: ActionUserRef | undefined;
  onChange: (value: ActionUserRef | undefined) => void;
  userSources: ActionUserSource[];
  /** Whether whoever uses it can be picked, which is undefined. The sources never include them. */
  allowInvoker?: boolean;
  /** Leaves out the label where the row around it already says what it is. */
  hideLabel?: boolean;
}

export function userRefKey(ref: ActionUserRef | undefined) {
  if (!ref || ref.source === "invoker") return "invoker";
  return ref.name ? `${ref.source}:${ref.name}` : ref.source;
}

/** Picks the member an action acts on or a condition checks. */
export default function ActionMemberSelect({
  value,
  onChange,
  userSources,
  allowInvoker = true,
  hideLabel,
}: Props) {
  const available =
    !value ||
    value.source === "invoker" ||
    userSources.some((s) => userRefKey(s.ref) === userRefKey(value));

  return (
    <div className="flex-none">
      {!hideLabel && (
        <div className="mb-1.5 flex">
          <div className="uppercase text-mist-300 text-sm font-medium">
            Member
          </div>
        </div>
      )}
      <select
        aria-label="Member"
        className="bg-ink-900 rounded-lg p-2 w-full font-light cursor-pointer text-white"
        value={userRefKey(value)}
        onChange={(v) => {
          const source = userSources.find(
            (s) => userRefKey(s.ref) === v.target.value,
          );
          onChange(source?.ref);
        }}
      >
        {allowInvoker && <option value="invoker">Whoever uses it</option>}
        {userSources.map((s) => (
          <option key={userRefKey(s.ref)} value={userRefKey(s.ref)}>
            {s.label}
          </option>
        ))}
        {value && !available && (
          <option value={userRefKey(value)}>
            {value.name ?? "Picked members"} (removed)
          </option>
        )}
      </select>
    </div>
  );
}
