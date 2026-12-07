import type { CustomCommandParameterWire, FormFieldWire } from "../api/wire";
import type { ActionUserSource } from "./Action";

/** The user and mentionable options of a command, which role actions can act on. */
export function commandUserSources(
  parameters: CustomCommandParameterWire[],
): ActionUserSource[] {
  return parameters
    .filter((p) => (p.type === 6 || p.type === 9) && p.name)
    .map((p) => ({
      ref: { source: "option", name: p.name },
      label: `Option: ${p.name}`,
    }));
}

/** The user and mentionable fields of a form, which role actions can act on. */
export function formUserSources(fields: FormFieldWire[]): ActionUserSource[] {
  return fields
    .filter((f) => (f.type === "user" || f.type === "mentionable") && f.key)
    .map((f) => ({
      ref: { source: "form_field", name: f.key },
      label: `Field: ${f.label || f.key}`,
    }));
}
