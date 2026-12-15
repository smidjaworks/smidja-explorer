// The words of a form field's error line: the app's own for its checks,
// made in the UI (formvalues.ts) or in Go (the codes of a press's reply), the
// tool's as it sent them.

import type { ValueCheck } from "../../api";
import { t } from "../../i18n";
import { mostTags, rangeOf, type FieldError } from "./formvalues";
import type { FormField } from "./types";

/** An error line's words: the app's own for its checks, the tool's as it sent them. */
export function errorWords(e: FieldError): string {
  switch (e.code) {
    case "tool":
      return e.text;
    case "required":
      return t("ext.form.required");
    case "number":
      return t("ext.form.number");
    case "range":
      return t("ext.form.range", { min: e.min, max: e.max });
    case "atLeast":
      return t("ext.form.atLeast", { min: e.min });
    case "atMost":
      return t("ext.form.atMost", { max: e.max });
    case "step":
      return t("ext.form.step", { step: e.step });
    case "length":
      return t("ext.form.length", { count: e.count });
    case "option":
      return t("ext.form.option");
    case "tags":
      return t("ext.form.tags", { count: e.count });
  }
}

/** The words of Go's check of a field's value; its limits are the field's. */
export function checkWords(code: ValueCheck, field: FormField | undefined): string {
  switch (code) {
    case "pattern":
      return t("ext.form.pattern");
    case "unknown_tag":
      return t("ext.form.unknownTag");
    case "outside":
      return t("ext.form.outside");
    case "required":
    case "number":
    case "option":
      return errorWords({ code });
    default:
      return field ? errorWords(limitOf(code, field)) : t("ext.form.required");
  }
}

/** The limit of a field Go says its value did not keep, with its numbers. */
function limitOf(code: "range" | "step" | "length" | "tags", field: FormField): FieldError {
  switch (code) {
    case "range":
      return rangeOf(field);
    case "step":
      return { code, step: field.step ?? 1 };
    case "length":
      return { code, count: field.maxLength ?? 0 };
    case "tags":
      return { code, count: mostTags(field) };
  }
}
