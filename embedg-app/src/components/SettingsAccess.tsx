import { UserGroupIcon, XMarkIcon } from "@heroicons/react/24/solid";
import { useEffect, useMemo, useState } from "react";
import { useAccessPolicyUpdateMutation } from "../api/mutations";
import { useAccessPolicyQuery, useGuildRolesQuery } from "../api/queries";
import {
  type AccessGrantRequestWire,
  type AccessGrantWire,
  MaxRoleAndUserAccessGrants,
} from "../api/wire";
import { useSendSettingsStore } from "../state/sendSettings";
import { colorIntToHex } from "../util/discord";
import { parseSnowflake } from "../util/snowflake";
import { useToasts } from "../util/toasts";
import { permissionFlags } from "./PermissionsSelect";
import { RoleSelect } from "./RoleSelect";
import SegmentedControl from "./SegmentedControl";

// Administrators always have access, so this grant gives it to nobody else.
const ADMINISTRATOR = permissionFlags.ADMINISTRATOR.toString();

export const PERMISSIONS = [
  {
    value: permissionFlags.MANAGE_WEBHOOKS.toString(),
    label: "Manage Webhooks",
  },
  {
    value: permissionFlags.MANAGE_MESSAGES.toString(),
    label: "Manage Messages",
  },
  { value: permissionFlags.MANAGE_GUILD.toString(), label: "Manage Server" },
  { value: ADMINISTRATOR, label: "Administrator" },
];

const addButtonClass =
  "px-3 h-10 rounded-lg bg-ink-500 hover:bg-ink-600 text-white flex-none cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed";

type Grant = Pick<AccessGrantWire, "type" | "target_id"> &
  Partial<Pick<AccessGrantWire, "user_name" | "user_avatar">>;

function sameGrant(a: AccessGrantRequestWire, b: AccessGrantRequestWire) {
  return a.type === b.type && a.target_id === b.target_id;
}

export default function SettingsAccess() {
  const guildId = useSendSettingsStore((s) => s.guildId);
  const createToast = useToasts((s) => s.create);

  const { data: policy } = useAccessPolicyQuery(guildId);
  const { data: roles } = useGuildRolesQuery(guildId);
  const updateMutation = useAccessPolicyUpdateMutation();

  const [grants, setGrants] = useState<Grant[]>([]);
  const [roleId, setRoleId] = useState<string | null>(null);
  const [userId, setUserId] = useState("");

  useEffect(() => {
    setGrants(policy?.success ? policy.data.grants : []);
  }, [policy]);

  const canEdit = policy?.success ? policy.data.can_edit : false;

  const memberGrants = grants.filter((g) => g.type !== "permission");
  const atLimit = memberGrants.length >= MaxRoleAndUserAccessGrants;

  const dirty = useMemo(() => {
    if (!policy?.success) return false;
    const saved = policy.data.grants;
    return (
      saved.length !== grants.length ||
      saved.some((s) => !grants.some((g) => sameGrant(s, g)))
    );
  }, [policy, grants]);

  if (!guildId || !policy?.success) return null;

  function addGrant(grant: AccessGrantRequestWire) {
    setGrants((prev) =>
      prev.some((g) => sameGrant(g, grant)) ? prev : [...prev, grant],
    );
  }

  function removeGrant(grant: AccessGrantRequestWire) {
    setGrants((prev) => prev.filter((g) => !sameGrant(g, grant)));
  }

  const permission =
    grants.find((g) => g.type === "permission")?.target_id ?? ADMINISTRATOR;

  function setPermission(value: string) {
    if (!canEdit) return;
    setGrants((prev) => [
      { type: "permission", target_id: value },
      ...prev.filter((g) => g.type !== "permission"),
    ]);
  }

  function addRole() {
    if (!roleId) return;
    addGrant({ type: "role", target_id: roleId });
    setRoleId(null);
  }

  function addUser() {
    const id = parseSnowflake(userId)?.toString();
    if (!id || id.length < 17) {
      createToast({
        title: "That isn't a user ID",
        message:
          "User IDs are 17 to 20 digits long. Right-click the member in Discord and pick Copy User ID.",
        type: "error",
      });
      return;
    }
    addGrant({ type: "user", target_id: id });
    setUserId("");
  }

  function save() {
    if (!guildId) return;

    updateMutation.mutate(
      {
        guildId,
        req: {
          grants: grants.map((g) => ({ type: g.type, target_id: g.target_id })),
        },
      },
      {
        onSuccess: (res) => {
          if (res.success) {
            createToast({
              title: "Access saved",
              message: "Changes can take up to a minute to apply.",
              type: "success",
            });
          } else {
            createToast({
              title: "Access couldn't be saved",
              message: res.error.message,
              type: "error",
            });
          }
        },
      },
    );
  }

  function grantLabel(grant: Grant) {
    if (grant.type === "role") {
      const loaded = !!roles?.success;
      const role = roles?.success
        ? roles.data.find((r) => r.id === grant.target_id)
        : undefined;
      return (
        <div className="flex items-center space-x-2 min-w-0">
          <div
            className="h-4 w-4 rounded-full flex-none"
            style={{
              backgroundColor: role ? colorIntToHex(role.color) : undefined,
            }}
          />
          <div className="text-mist-300 truncate">
            {role ? role.name : loaded ? "Deleted role" : ""}
          </div>
        </div>
      );
    }

    return (
      <div className="flex items-center space-x-2 min-w-0">
        {grant.user_avatar ? (
          <img
            src={grant.user_avatar}
            alt=""
            className="h-6 w-6 rounded-full flex-none"
          />
        ) : (
          <div className="h-6 w-6 rounded-full bg-ink-500 flex-none" />
        )}
        <div className="text-mist-300 truncate">
          {grant.user_name ?? "Member"}
        </div>
        <div className="text-mist-500 text-sm truncate">{grant.target_id}</div>
      </div>
    );
  }

  return (
    <div className="bg-ink-700 rounded-lg p-5">
      <h2 className="text-mist-100 text-lg font-semibold mb-3 flex items-center gap-2.5">
        <UserGroupIcon className="h-5 w-5 text-mist-300" />
        Access
      </h2>
      <div className="text-mist-400 font-light text-sm mb-10">
        Choose who can use Embed Generator for this server. Access covers
        sending messages, saved messages, scheduled messages, forms, and the
        custom bot. The server owner and administrators always have access. Only
        they can change who has access. They're also the only ones who see the
        Audit Log and Webhooks tabs.
      </div>

      <div className="mb-10">
        <div className="font-medium text-mist-300 mb-1">By permission</div>
        <div className="text-mist-400 font-light text-sm mb-5">
          Members with this permission get access. With Manage Webhooks they can
          send in the channels where they have it. With the others they can send
          where they can view and send messages. Pick Administrator to only give
          access to administrators and the roles and members below.
        </div>
        <SegmentedControl
          options={PERMISSIONS}
          value={permission}
          onChange={setPermission}
        />
      </div>

      <div className="mb-10">
        <div className="flex items-baseline justify-between mb-1">
          <div className="font-medium text-mist-300">Roles and members</div>
          <div className="text-mist-500 text-sm">
            {memberGrants.length} of {MaxRoleAndUserAccessGrants}
          </div>
        </div>
        <div className="text-mist-400 font-light text-sm mb-5">
          These get access whatever their permissions. They can send in the
          channels where they can view and send messages.
        </div>

        <div className="space-y-2 mb-5">
          {memberGrants.length === 0 && (
            <div className="text-mist-500 text-sm">
              No roles or members yet.
            </div>
          )}
          {memberGrants.map((g) => (
            <div
              key={`${g.type}:${g.target_id}`}
              className="flex items-center justify-between bg-ink-800 rounded-lg px-3 h-10"
            >
              {grantLabel(g)}
              {canEdit && (
                <button
                  type="button"
                  className="text-mist-400 hover:text-white flex-none cursor-pointer"
                  onClick={() => removeGrant(g)}
                  aria-label="Remove"
                >
                  <XMarkIcon className="h-5 w-5" />
                </button>
              )}
            </div>
          ))}
        </div>

        {canEdit && !atLimit && (
          <div className="flex flex-col md:flex-row gap-3">
            <div className="flex gap-2 flex-1">
              <div className="flex-1 min-w-0">
                <RoleSelect
                  guildId={guildId}
                  roleId={roleId}
                  onChange={setRoleId}
                />
              </div>
              <button
                type="button"
                className={addButtonClass}
                onClick={addRole}
                disabled={!roleId}
              >
                Add role
              </button>
            </div>
            <div className="flex gap-2 flex-1">
              <input
                type="text"
                inputMode="numeric"
                placeholder="User ID"
                className="px-3 h-10 bg-ink-900 rounded-lg focus:outline-none text-mist-300 flex-1 min-w-0"
                value={userId}
                onChange={(e) => setUserId(e.target.value)}
                onKeyDown={(e) => e.key === "Enter" && addUser()}
              />
              <button
                type="button"
                className={addButtonClass}
                onClick={addUser}
                disabled={!userId.trim()}
              >
                Add member
              </button>
            </div>
          </div>
        )}
      </div>

      {canEdit ? (
        <div className="flex items-center justify-end gap-3">
          {permission === ADMINISTRATOR && memberGrants.length === 0 && (
            <div className="text-mist-400 text-sm">
              Only the server owner and administrators will have access.
            </div>
          )}
          <button
            type="button"
            className="px-3 py-2 rounded-lg bg-azure-500 hover:bg-azure-400 text-white cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
            onClick={save}
            disabled={!dirty || updateMutation.isPending}
          >
            Save
          </button>
        </div>
      ) : (
        <div className="text-mist-400 text-sm">
          Only the server owner and administrators can change who has access.
        </div>
      )}
    </div>
  );
}
