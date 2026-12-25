import { useMemo, useState } from "react";
import { commandArgFields } from "../state/variables";
import { useCustomCommandCreateMutation } from "../api/mutations";
import { useSendSettingsStore } from "../state/sendSettings";
import { useQueryClient } from "@tanstack/react-query";
import { useToasts } from "../util/toasts";
import EditorInput from "./EditorInput";
import CommandActionSet from "./CommandActionSet";
import { useCommandActionsStore } from "../state/actions";
import Tooltip from "./Tooltip";
import { ArrowUpTrayIcon, XMarkIcon } from "@heroicons/react/20/solid";
import CustomCommandParameters from "./CustomCommandParameters";
import CustomCommandPermissions from "./CustomCommandPermissions";
import { commandUserSources } from "./actionUserSources";
import type { CustomCommandParameterWire } from "../api/wire";

export default function CustomCommandCreate({
  setCreate,
  cancelable,
}: {
  setCreate: (b: boolean) => void;
  cancelable: boolean;
}) {
  const guildId = useSendSettingsStore((s) => s.guildId);
  const createToast = useToasts((s) => s.create);

  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [parameters, setParameters] = useState<CustomCommandParameterWire[]>(
    [],
  );
  const argFields = useMemo(() => commandArgFields(parameters), [parameters]);
  const [permissions, setPermissions] = useState<string | null>(null);

  const queryClient = useQueryClient();
  const createMutation = useCustomCommandCreateMutation();

  function create() {
    if (name.length === 0 || description.length === 0 || !guildId) return;

    const actions = useCommandActionsStore.getState().actions.new;

    createMutation.mutate(
      {
        guildId: guildId,
        req: {
          name,
          description,
          parameters: parameters,
          actions: actions || null,
          default_member_permissions: permissions,
        },
      },
      {
        onSuccess: (res) => {
          if (res.success) {
            setName("");
            setDescription("");
            setParameters([]);
            setPermissions(null);
            // The store is persisted under a fixed key, so without this the next new command
            // starts with the actions of the one just created.
            useCommandActionsStore.getState().setActionSet("new", {
              actions: [],
            });
            setCreate(false);
            queryClient.invalidateQueries({
              queryKey: ["custom-bot", guildId, "commands"],
            });
          } else {
            createToast({
              title: "Failed to create command",
              message: res.error.message,
              type: "error",
            });
          }
        },
      },
    );
  }

  return (
    <div className="bg-ink-700 p-5 rounded-lg">
      <div className="flex items-center space-x-2 truncate text-lg mb-5 justify-between">
        <div className="text-white truncate">
          <span className="font-bold text-mist-500 text-xl">/</span> {name}
        </div>
        <div className="flex flex-none items-center space-x-4 md:space-x-3">
          {cancelable && (
            <button
              type="button"
              className="flex items-center text-mist-300 hover:text-white cursor-pointer md:bg-ink-900 md:rounded-lg md:px-2 md:py-1"
              onClick={() => setCreate(false)}
            >
              <Tooltip text="Cancel">
                <XMarkIcon className="h-5 w-5" />
              </Tooltip>
              <div className="hidden md:block ml-2">Cancel</div>
            </button>
          )}
          <button
            type="button"
            className="flex items-center text-white cursor-pointer bg-azure-500 hover:bg-azure-400 rounded-lg px-2 py-1"
            onClick={create}
          >
            <Tooltip text="Create Custom Command">
              <ArrowUpTrayIcon className="h-5 w-5" />
            </Tooltip>
            <div className="ml-2">
              Create <span className="hidden md:inline-block">Command</span>
            </div>
          </button>
        </div>
      </div>
      <div className="space-y-5 mb-5">
        <EditorInput
          label="Name"
          type="text"
          maxLength={32}
          value={name}
          onChange={(v) => setName(v.toLowerCase())}
        />
        <EditorInput
          label="Description"
          type="text"
          maxLength={100}
          value={description}
          onChange={setDescription}
        />
        <CustomCommandPermissions
          name={name}
          permissions={permissions}
          setPermissions={setPermissions}
        />
        <CustomCommandParameters
          parameters={parameters || []}
          setParameters={setParameters}
          cmdId="new"
        />
        <CommandActionSet
          cmdId="new"
          userSources={commandUserSources(parameters || [])}
          variableFields={argFields}
          restricted={!!permissions}
        />
      </div>
    </div>
  );
}
