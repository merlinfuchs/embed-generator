import { describe, expect, it } from "vitest";
import type { FormFieldWire } from "../api/wire";
import {
  FIELD_TYPES,
  answersText,
  fieldKeyFromLabel,
  fieldType,
  optionValueFromLabel,
  formVariableFields,
  parseFileExtensions,
} from "./FormFields";

const field = (values: Partial<FormFieldWire> = {}): FormFieldWire => ({
  key: "reason",
  label: "Reason",
  required: true,
  ...values,
});

describe("fieldKeyFromLabel", () => {
  it("makes a variable name from a label", () => {
    expect(fieldKeyFromLabel("Reason for the report")).toBe(
      "reason_for_the_report",
    );
    expect(fieldKeyFromLabel("  Café & Bar! ")).toBe("cafe_bar");
  });

  it("starts with a letter and stays within the limit", () => {
    expect(fieldKeyFromLabel("2nd choice")).toBe("field_2nd_choice");
    expect(fieldKeyFromLabel("a".repeat(60))).toHaveLength(32);
  });

  it("is empty when nothing usable is left", () => {
    expect(fieldKeyFromLabel("!!!")).toBe("");
  });
});

describe("optionValueFromLabel", () => {
  it("makes option values from labels", () => {
    expect(optionValueFromLabel("Bug report!")).toBe("bug_report");
  });
});

describe("fieldType", () => {
  it("treats a field without a type as text", () => {
    expect(fieldType(field()).kind).toBe("text");
    expect(fieldType(field({ type: "text" })).kind).toBe("text");
  });

  it("tells the kinds of fields apart", () => {
    for (const type of ["user", "role", "mentionable", "channel"]) {
      expect(fieldType(field({ type })).kind).toBe("entity");
    }
    for (const type of ["select", "radio", "checkboxes"]) {
      expect(fieldType(field({ type })).kind).toBe("options");
    }
    expect(fieldType(field({ type: "checkbox" })).kind).toBe("checkbox");
    expect(fieldType(field({ type: "color" })).kind).toBe("color");
    expect(fieldType(field({ type: "file" })).kind).toBe("file");
  });

  it("has a default label for every type that makes a valid variable name", () => {
    // A text display has no answer, so it has no label or variable name.
    for (const type of FIELD_TYPES.filter((t) => t.kind !== "display")) {
      expect(fieldKeyFromLabel(type.defaultLabel)).toMatch(/^[a-z][a-z0-9_]*$/);
    }
  });

  it("tells text displays apart from the fields members answer", () => {
    expect(fieldType(field({ type: "text_display" })).kind).toBe("display");
  });
});

describe("answersText", () => {
  it("lists every answer under its label", () => {
    expect(
      answersText(
        [
          field(),
          field({ key: "target", label: "Who {{.User}} *is*" }),
          field({ key: "", label: "Unnamed" }),
          field({ key: "", type: "text_display", content: "Read first" }),
        ],
        false,
      ),
    ).toBe(
      [
        "New answers from {{.User.Mention}}",
        "**Reason:** {{.Form.reason}}",
        "**Who .User is:** {{.Form.target}}",
      ].join("\n"),
    );
  });

  it("uses the new variables when the actions have them", () => {
    expect(
      answersText([field(), field({ key: "my-key", label: "Other" })], true),
    ).toBe(
      [
        "New answers from {user.mention}",
        "**Reason:** {form.reason}",
        '**Other:** {form["my-key"]}',
      ].join("\n"),
    );
  });
});

describe("formVariableFields", () => {
  it("lists answers under form and picks under form_ids", () => {
    const res = formVariableFields([
      field(),
      field({ key: "who", label: "Who", type: "user" }),
      field({ key: "", type: "text_display", content: "Read first" }),
      field({ key: "shade", label: "Shade", type: "color" }),
      field({ key: "proof", label: "Proof", type: "file" }),
    ]);
    expect(res.form.map((f) => f.name)).toEqual([
      "reason",
      "who",
      "shade",
      "proof",
    ]);
    expect(res.form_ids.map((f) => f.name)).toEqual(["who", "shade", "proof"]);
  });
});

describe("parseFileExtensions", () => {
  it("adds the dot, lowercases and drops repeats", () => {
    expect(parseFileExtensions("pdf, .TXT  ..zip,,pdf")).toEqual([
      ".pdf",
      ".txt",
      ".zip",
    ]);
  });

  it("ignores what's still being typed", () => {
    expect(parseFileExtensions(".pdf, ")).toEqual([".pdf"]);
    expect(parseFileExtensions(".")).toEqual([]);
  });
});
