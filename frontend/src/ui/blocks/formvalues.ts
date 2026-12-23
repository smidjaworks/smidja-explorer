// A form's values (components §8, form), pure: each field's starting value
// read by its kind, what the owner typed kept only while it fits the kind,
// the checks the app makes before an action leaves (required, numbers and
// their limits, lengths, an option's membership, the most tags), and the
// values sent, typed as the schema's. A number field holds its text while
// typed and is sent as a number. Go checks the same again, with the pattern
// and the library's tags and folders.

import type { FormBlock, FormField } from "./types";

/** A field's value while the form is shown: text (a number field's too), a number, a tick, names, a ref. */
export type FieldValue = string | number | boolean | readonly string[] | undefined;

/** What the owner gave a field: a value, null for a file field cleared, undefined when nothing was given. */
export type GivenValue = FieldValue | null;

/** Why a field's value cannot be sent, as a code and its numbers; the words are the UI's (FormFields). */
export type FieldProblem =
  | { code: "required" }
  | { code: "number" }
  | { code: "range"; min: number; max: number }
  | { code: "atLeast"; min: number }
  | { code: "atMost"; max: number }
  | { code: "step"; step: number }
  | { code: "length"; count: number }
  | { code: "option" }
  | { code: "tags"; count: number };

/** A field's error: the app's own check, or the tool's words from an errors reply. */
export type FieldError = FieldProblem | { code: "tool"; text: string };

/** At most this many tags in a tag field, as the schema allows. */
export const MOST_TAGS = 50;

const isNames = (v: unknown): v is readonly string[] => Array.isArray(v) && v.every((n) => typeof n === "string");

/** Whether a value has the shape a field of this kind holds. */
export function fits(field: FormField, v: unknown): v is FieldValue {
  switch (field.kind) {
    case "number":
    case "text":
    case "textarea":
    case "select":
    case "segmented":
    case "folder":
      return typeof v === "string";
    case "slider":
    case "file":
      return typeof v === "number";
    case "checkbox":
    case "switch":
      return typeof v === "boolean";
    case "tag":
      return isNames(v);
  }
}

/** A field's starting value, read from the view by its kind; a value that does not fit is none. */
export function startValue(field: FormField): FieldValue {
  const v = field.value;
  if (field.kind === "number") return typeof v === "number" ? String(v) : undefined;
  if (field.kind === "checkbox" || field.kind === "switch") return v === true;
  if (field.kind === "slider") return typeof v === "number" ? v : (field.min ?? 0);
  if (field.kind === "tag") return isNames(v) ? v : [];
  return fits(field, v) ? v : undefined;
}

/** The value shown: what the owner gave while it fits the field's kind, none for a file field cleared, else the starting one. */
export function shownValue(field: FormField, given: GivenValue): FieldValue {
  if (given === null && field.kind === "file") return undefined;
  return given !== undefined && fits(field, given) ? given : startValue(field);
}

/** A number typed in either language: a comma stands for the point. */
export function readNumber(text: string): number | undefined {
  const s = text.trim().replace(",", ".");
  if (s === "") return undefined;
  const n = Number(s);
  return Number.isFinite(n) ? n : undefined;
}

/** Whether a value says nothing: no text, no names, no number. */
const empty = (v: FieldValue): boolean =>
  v === undefined || (typeof v === "string" && v.trim() === "") || (Array.isArray(v) && v.length === 0);

/** The limits of a number: from min to max, at least min, or at most max. */
function limits(n: number, min: number | undefined, max: number | undefined): FieldProblem | null {
  if (min !== undefined && max !== undefined) return n < min || n > max ? { code: "range", min, max } : null;
  if (min !== undefined && n < min) return { code: "atLeast", min };
  if (max !== undefined && n > max) return { code: "atMost", max };
  return null;
}

/** Whether a number lies on the field's steps, from min (or 0). */
function onStep(n: number, field: FormField): boolean {
  const step = field.step;
  if (step === undefined || step <= 0) return true;
  const steps = (n - (field.min ?? 0)) / step;
  return Math.abs(steps - Math.round(steps)) < 1e-9;
}

/** The checks of a number field (and a slider): a number, within its limits, on its steps. */
function checkNumber(field: FormField, v: FieldValue): FieldProblem | null {
  const n = typeof v === "number" ? v : readNumber(typeof v === "string" ? v : "");
  if (n === undefined) return { code: "number" };
  const outside = limits(n, field.min, field.max);
  if (outside) return outside;
  return onStep(n, field) ? null : { code: "step", step: field.step ?? 1 };
}

/** The limit of a field a number did not keep, as Go names it ("range"): both its ends, or the one it has. */
export function rangeOf(field: FormField): FieldProblem {
  const { min, max } = field;
  if (min !== undefined && max !== undefined) return { code: "range", min, max };
  if (min !== undefined) return { code: "atLeast", min };
  return max !== undefined ? { code: "atMost", max } : { code: "number" };
}

/** The most tags a tag field takes. */
export const mostTags = (field: FormField): number => Math.min(field.max ?? MOST_TAGS, MOST_TAGS);

/** The check of a text's length, in characters. */
function checkLength(field: FormField, v: FieldValue): FieldProblem | null {
  const most = field.maxLength;
  return most !== undefined && typeof v === "string" && [...v].length > most ? { code: "length", count: most } : null;
}

/** The check of a tag field's count. */
function checkTags(field: FormField, v: FieldValue): FieldProblem | null {
  const most = mostTags(field);
  return isNames(v) && v.length > most ? { code: "tags", count: most } : null;
}

/** The checks by kind of a value that is given. */
function checkGiven(field: FormField, v: FieldValue): FieldProblem | null {
  switch (field.kind) {
    case "number":
    case "slider":
      return checkNumber(field, v);
    case "text":
    case "textarea":
      return checkLength(field, v);
    case "select":
    case "segmented":
      return (field.options ?? []).some((o) => o.value === v) ? null : { code: "option" };
    case "tag":
      return checkTags(field, v);
    default:
      return null;
  }
}

/** Why a field's value cannot be sent, or null; a disabled field is not checked, a box is never missing. */
export function checkField(field: FormField, v: FieldValue): FieldProblem | null {
  if (field.disabled === true) return null;
  if (empty(v)) {
    const box = field.kind === "checkbox" || field.kind === "switch";
    return field.required === true && !box ? { code: "required" } : null;
  }
  return checkGiven(field, v);
}

/** A value as it is sent: a number field's text as a number; none for nothing given. */
export function sentValue(field: FormField, v: FieldValue): unknown {
  if (empty(v) && field.kind !== "tag") return undefined;
  if (field.kind === "number" && typeof v === "string") return readNumber(v);
  return v;
}

/** A form checked: its values by field name, or the problems by field name when any field fails. */
export type FormCheck =
  { ok: true; values: Record<string, unknown> } | { ok: false; problems: ReadonlyMap<string, FieldProblem> };

/** Checks every field of a form with the values given (by field name) and gathers what it sends. */
export function checkForm(form: FormBlock, given: (name: string) => GivenValue): FormCheck {
  const values: Record<string, unknown> = {};
  const problems = new Map<string, FieldProblem>();
  for (const field of form.fields) {
    const v = shownValue(field, given(field.name));
    const problem = checkField(field, v);
    if (problem) problems.set(field.name, problem);
    const sent = sentValue(field, v);
    if (sent !== undefined) values[field.name] = sent;
  }
  return problems.size > 0 ? { ok: false, problems } : { ok: true, values };
}
