import {
  ChevronDownIcon,
  ChevronUpIcon,
  DocumentDuplicateIcon,
  TrashIcon,
} from "@heroicons/react/20/solid";
import type { CustomCommandParameterWire } from "../api/wire";
import Collapsable from "./Collapsable";
import { getUniqueId } from "../util";
import EditorInput from "./EditorInput";

interface Props {
  cmdId: string;
  parameterIndex: number;
  parameters: CustomCommandParameterWire[];
  maxParameters: number;
  parameterCount: number;
  setParameters: (p: CustomCommandParameterWire[]) => void;
}

const _parameterTypes: Record<number, string> = {
  0: "Text",
} as const;

export default function CustomCommandParameter({
  cmdId,
  parameters,
  parameterIndex,
  maxParameters,
  setParameters,
}: Props) {
  const parameter = parameters[parameterIndex];

  function moveUp() {
    const newParameters = [...parameters];
    newParameters.splice(
      parameterIndex - 1,
      0,
      newParameters.splice(parameterIndex, 1)[0],
    );
    setParameters(newParameters);
  }

  function moveDown() {
    const newParameters = [...parameters];
    newParameters.splice(
      parameterIndex + 1,
      0,
      newParameters.splice(parameterIndex, 1)[0],
    );
    setParameters(newParameters);
  }

  function duplicate() {
    const newParameters = [...parameters];
    newParameters.splice(parameterIndex, 0, {
      ...parameter,
      id: getUniqueId(),
    });
    setParameters(newParameters);
  }

  function remove() {
    const newParameters = [...parameters];
    newParameters.splice(parameterIndex, 1);
    setParameters(newParameters);
  }

  // Replace the parameter rather than assigning into it: the objects in this array come from the
  // query cache, so writing through them edited the cached command before anything was saved.
  function updateParameter(values: Partial<CustomCommandParameterWire>) {
    const newParameters = [...parameters];
    newParameters[parameterIndex] = { ...parameter, ...values };
    setParameters(newParameters);
  }

  function setType(newType: string) {
    updateParameter({ type: parseInt(newType, 10) });
  }

  // Discord only takes lowercase option names without spaces. Changing them here, rather than on
  // save, keeps the names templates and targets refer to the same as the saved ones.
  function setName(newName: string) {
    updateParameter({ name: newName.toLowerCase().replaceAll(" ", "-") });
  }

  function setDescription(newDescription: string) {
    updateParameter({ description: newDescription });
  }

  return (
    <div className="p-3 border-2 border-white/10 rounded-xl">
      <Collapsable
        id={`command.${cmdId}.parameters.${parameter.id}`}
        title={`Argument ${parameterIndex + 1}`}
        buttons={
          <div className="flex-none text-mist-300 flex items-center space-x-2">
            {parameterIndex > 0 && (
              <button type="button" aria-label="Move up" onClick={moveUp}>
                <ChevronUpIcon className="h-6 w-6 flex-none" />
              </button>
            )}
            {parameterIndex < parameters.length - 1 && (
              <button type="button" aria-label="Move down" onClick={moveDown}>
                <ChevronDownIcon className="h-6 w-6 flex-none" />
              </button>
            )}
            {parameters.length < maxParameters && (
              <button type="button" aria-label="Duplicate" onClick={duplicate}>
                <DocumentDuplicateIcon className="h-5 w-5 flex-none" />
              </button>
            )}
            <button type="button" aria-label="Remove" onClick={remove}>
              <TrashIcon className="h-5 w-5 flex-none" />
            </button>
          </div>
        }
        extra={
          parameter.name ? (
            <div className="text-mist-500 truncate flex space-x-2 pl-2">
              <div>-</div>
              <div className="truncate">{parameter.name}</div>
            </div>
          ) : null
        }
      >
        <div className="space-y-4">
          <div className="flex flex-col space-y-3 lg:flex-row lg:space-x-3 lg:space-y-0">
            <div className="flex-none">
              <div className="mb-1.5 flex">
                <div className="uppercase text-mist-300 text-sm font-medium">
                  Type
                </div>
              </div>
              <select
                className="bg-ink-900 rounded-lg p-2 w-full font-light cursor-pointer text-white"
                value={parameter.type.toString()}
                onChange={(v) => setType(v.target.value)}
              >
                <option value="3">Text</option>
                <option value="4">Whole Number</option>
                <option value="10">Decimal Number</option>
                <option value="5">True / False</option>
                <option value="6">User</option>
                <option value="7">Channel</option>
                <option value="8">Role</option>
                <option value="11">File</option>
              </select>
            </div>
          </div>
          <EditorInput
            label="Name"
            type="text"
            maxLength={32}
            value={parameter.name}
            onChange={setName}
          />
          <EditorInput
            label="Description"
            type="text"
            maxLength={100}
            value={parameter.description}
            onChange={setDescription}
          />
        </div>
      </Collapsable>
    </div>
  );
}
