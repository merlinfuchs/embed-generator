import type { ValidationTarget } from "../state/validationError";
import ValidationError from "./ValidationError";
import TextareaAutosize from "react-textarea-autosize";
import InputControlBar from "./InputControlBar";
import { useRef, useState } from "react";
import ImageUploadButton from "./ImageUploadButton";
import FileUploadButton from "./FileUploadButton";
import clsx from "clsx";
import { useVariables } from "../state/variables";
import {
  replaceAtCursor,
  useVariableSuggestions,
  VariablesHighlight,
  useCheckedPlaceholders,
  VariablesPicker,
  VariablesProblems,
} from "./EditorInputVariables";

interface Props {
  label: string;
  value: string;
  description?: string;
  onChange: (value: string) => void;
  maxLength?: number;
  type?: "text" | "url" | "textarea";
  props?: Record<string, any>;
  className?: string;
  validationPath?: ValidationTarget;
  controls?: boolean;
  /** Offers uploading an image to the CDN. */
  imageUpload?: boolean;
  /** Offers adding a file to the attachments of the message, or picking one it already has. */
  fileUpload?: boolean;
  /**
   * Whether the server fills in variables in this text, when it's inside a
   * VariablesSettingsProvider that enables them. Off for texts it sends as they are.
   */
  variables?: boolean;
}

export default function EditorInput({
  label,
  description,
  value,
  onChange,
  maxLength,
  type,
  props,
  className,
  validationPath,
  controls,
  imageUpload,
  fileUpload,
  variables = true,
}: Props) {
  const inputRef = useRef<HTMLInputElement & HTMLTextAreaElement>(null);
  const allVariables = useVariables();
  const vars = variables ? allVariables : null;
  const suggestions = useVariableSuggestions(inputRef, value, onChange, vars);
  const placeholders = useCheckedPlaceholders(value, vars);
  const [scroll, setScroll] = useState({ top: 0, left: 0 });
  // A webhook fills in nothing, so there's no picker to offer.
  const picker = !!vars && vars.settings.scope !== "webhook";

  const inputClass = clsx(
    "py-2 pl-3 rounded-lg w-full text-white",
    // Leaves room for the variables button inside the input.
    picker ? "pr-10" : "pr-3",
    vars ? "relative bg-transparent" : "bg-ink-900",
  );
  const variableProps = vars
    ? {
        ...suggestions.inputProps,
        onScroll: (e: React.UIEvent<HTMLElement>) =>
          setScroll({
            top: e.currentTarget.scrollTop,
            left: e.currentTarget.scrollLeft,
          }),
      }
    : {};

  return (
    <div className={className}>
      <div
        className={clsx(
          "flex justify-between items-end",
          !description && "mb-1.5",
        )}
      >
        <div className="flex">
          <div className="text-xs font-semibold uppercase tracking-wide text-mist-400">
            {label}
          </div>
          {maxLength && (
            <div className="text-sm italic font-light text-mist-400 ml-2">
              {value.length} / {maxLength}
            </div>
          )}
        </div>
        <div className="flex-none hidden md:block">
          {controls && (
            <InputControlBar
              value={value}
              onChange={onChange}
              inputRef={inputRef}
            />
          )}
        </div>
      </div>

      {description && (
        <div className="mb-1.5 text-mist-400 text-sm font-light">
          {description}
        </div>
      )}

      <div className="flex space-x-2">
        <div
          className={clsx("relative w-full rounded-lg", vars && "bg-ink-900")}
        >
          {vars && (
            <VariablesHighlight
              value={value}
              placeholders={placeholders}
              multiline={type === "textarea"}
              padRight={picker}
              scroll={scroll}
            />
          )}
          {type === "textarea" ? (
            <TextareaAutosize
              aria-label={label}
              className={clsx(inputClass, "block")}
              value={value}
              onChange={(e) => onChange(e.target.value)}
              maxLength={maxLength}
              minRows={3}
              maxRows={15}
              ref={inputRef}
              {...variableProps}
              {...props}
            />
          ) : (
            <input
              aria-label={label}
              type={type || "text"}
              className={inputClass}
              value={value}
              onChange={(e) => onChange(e.target.value)}
              maxLength={maxLength}
              ref={inputRef}
              {...variableProps}
              {...props}
            />
          )}
          {vars && picker && (
            <VariablesPicker
              info={vars}
              multiline={type === "textarea"}
              onInsert={(placeholder) =>
                inputRef.current &&
                replaceAtCursor(inputRef.current, onChange, placeholder)
              }
            />
          )}
          {suggestions.list}
        </div>
        {imageUpload && (
          <ImageUploadButton onChange={(url) => onChange(url || "")} />
        )}
        {fileUpload && <FileUploadButton onChange={onChange} />}
      </div>
      {vars && <VariablesProblems placeholders={placeholders} info={vars} />}
      <ValidationError target={validationPath} />
    </div>
  );
}
