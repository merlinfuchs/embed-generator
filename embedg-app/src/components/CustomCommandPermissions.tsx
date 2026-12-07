import PermissionsSelect from "./PermissionsSelect";

interface Props {
  /** The command's name, which tells whether it's grouped under another one. */
  name: string;
  permissions: string | null;
  setPermissions: (permissions: string | null) => void;
}

export default function CustomCommandPermissions({
  name,
  permissions,
  setPermissions,
}: Props) {
  const [group, subcommand] = name.trim().split(/\s+/);

  return (
    <div>
      <div className="text-xs font-semibold uppercase tracking-wide text-mist-400 mb-1.5">
        Who can use it
      </div>
      <PermissionsSelect
        permissions={permissions ?? "0"}
        onChange={(p) => setPermissions(p === "0" ? null : p)}
        placeholder="Everyone"
      />
      <div className="text-sm font-light text-mist-400 mt-1.5">
        {permissions
          ? "Only members with all of these permissions see and use the command."
          : "Pick permissions to hide the command from members without them."}
        {subcommand &&
          ` Every command under /${group} needs the same setting, as Discord only has one for all of them.`}
      </div>
    </div>
  );
}
