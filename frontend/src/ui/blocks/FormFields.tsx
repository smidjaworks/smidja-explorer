// A form's fields by kind (components §8): text, textarea and number in a
// Field, select in a MenuButton with the Picker's look, segmented in a
// SegmentedControl, checkbox and switch, slider with its value and unit, and
// the library's tag, folder and file (LibraryFields). A control without an
// error line of its own gets an InlineError under it (board 198, D4).

import type { ComponentChildren, JSX } from "preact";
import { formatNumber, t } from "../../i18n";
import { Checkbox } from "../Checkbox";
import { Field } from "../Field";
import { InlineError } from "../InlineError";
import { MenuButton } from "../MenuButton";
import { SegmentedControl } from "../SegmentedControl";
import { Slider } from "../Slider";
import { Switch } from "../Switch";
import type { BlockEnv } from "./env";
import type { FieldError, FieldValue } from "./formvalues";
import { FileValueField, FolderValueField, TagValueField } from "./LibraryFields";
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

export interface FormFieldProps {
  field: FormField;
  value: FieldValue;
  onChange: (value: FieldValue) => void;
  /** The error line's words, when the field has one. */
  error: string | undefined;
  /** Enter in a single-line field, Ctrl+Enter in a textarea: the form's submit. */
  onEnter: () => void;
  /** A switch that sends: the form's submit with its new value. */
  onSend: (value: FieldValue) => void;
  env: BlockEnv;
}

/** A text, textarea or number field: Field, its hint or its error under it; Enter sends the form. */
function TextValueField({ field, value, onChange, error, onEnter }: FormFieldProps): JSX.Element {
  const multiline = field.kind === "textarea";
  return (
    <div
      onKeyDown={(e) => {
        if (e.key !== "Enter" || e.isComposing || (multiline && !e.ctrlKey)) return;
        e.preventDefault();
        onEnter();
      }}
    >
      <Field
        label={field.label}
        value={typeof value === "string" ? value : ""}
        multiline={multiline}
        numeric={field.kind === "number"}
        {...(multiline && field.rows !== undefined ? { rows: field.rows } : {})}
        {...(field.maxLength !== undefined ? { maxLength: field.maxLength } : {})}
        {...(field.placeholder ? { placeholder: field.placeholder } : {})}
        {...(field.hint ? { hint: field.hint } : {})}
        {...(error ? { error } : {})}
        disabled={field.disabled === true}
        onChange={(text) => onChange(text)}
      />
    </div>
  );
}

export interface ControlGroupProps {
  field: FormField;
  error: string | undefined;
  /** Whether the label is drawn over the control (not for a box or a switch, whose label is their own). */
  labelled: boolean;
  children: ComponentChildren;
}

/** A control without an error line of its own: its label over it, its error (InlineError) or its hint under it. */
function ControlGroup({ field, error, labelled, children }: ControlGroupProps): JSX.Element {
  return (
    <div class="xb-field" {...(labelled ? { role: "group", "aria-label": field.label } : {})}>
      {labelled ? <span class="ap-field__label">{field.label}</span> : null}
      {children}
      {error ? (
        <InlineError>{error}</InlineError>
      ) : field.hint ? (
        <span class="ap-field__hint">{field.hint}</span>
      ) : null}
    </div>
  );
}

/** A select: a MenuButton with the Picker's look, its options as the menu's choices. */
function SelectValueField({ field, value, onChange, error }: FormFieldProps): JSX.Element {
  const options = field.options ?? [];
  const chosen = options.find((o) => o.value === value);
  return (
    <ControlGroup field={field} error={error} labelled>
      <MenuButton<string>
        value={chosen ? chosen.label : t("ext.form.choose")}
        items={options.map((o) => ({ value: o.value, label: o.label, checked: o.value === value }))}
        onSelect={(v) => onChange(v)}
        fill
        disabled={field.disabled === true}
        aria-label={field.label}
      />
    </ControlGroup>
  );
}

/** A choice of two to four: a SegmentedControl. */
function SegmentedValueField({ field, value, onChange, error }: FormFieldProps): JSX.Element {
  const disabled = field.disabled === true;
  return (
    <ControlGroup field={field} error={error} labelled>
      <div class="xb-row">
        <SegmentedControl<string>
          options={(field.options ?? []).map((o) => ({ value: o.value, label: o.label, disabled }))}
          value={typeof value === "string" ? value : ""}
          onChange={(v) => {
            if (!disabled) onChange(v);
          }}
          aria-label={field.label}
        />
      </div>
    </ControlGroup>
  );
}

/** A checkbox, applied when the form is sent; or a switch, which with sends sends the form at once. */
function BoolValueField({ field, value, onChange, error, onSend }: FormFieldProps): JSX.Element {
  const checked = value === true;
  const disabled = field.disabled === true;
  const control =
    field.kind === "switch" ? (
      <Switch
        checked={checked}
        label={field.label}
        disabled={disabled}
        onChange={(next) => (field.sends === true ? onSend(next) : onChange(next))}
      />
    ) : (
      <Checkbox checked={checked} label={field.label} disabled={disabled} onChange={(next) => onChange(next)} />
    );
  return (
    <ControlGroup field={field} error={error} labelled={false}>
      {control}
    </ControlGroup>
  );
}

/** A slider: its label, the thumb, and its value with its unit beside it. */
function SliderValueField({ field, value, onChange, error }: FormFieldProps): JSX.Element {
  const n = typeof value === "number" ? value : (field.min ?? 0);
  const shown = field.unit ? t("ext.form.withUnit", { value: n, unit: field.unit }) : formatNumber(n);
  return (
    <ControlGroup field={field} error={error} labelled={false}>
      <div class="xb-row">
        <Slider
          label={field.label}
          value={n}
          {...(field.min !== undefined ? { min: field.min } : {})}
          {...(field.max !== undefined ? { max: field.max } : {})}
          {...(field.step !== undefined ? { step: field.step } : {})}
          valueText={shown}
          fill
          disabled={field.disabled === true}
          onChange={(v) => onChange(v)}
        />
        <span class="ap-mono">{shown}</span>
      </div>
    </ControlGroup>
  );
}

/** The library's fields: tag, folder and file, through the app's choosers. */
function LibraryValueField({ field, value, onChange, error, env }: FormFieldProps): JSX.Element {
  const shared = { field, env, ...(error ? { error } : {}) };
  if (field.kind === "tag") {
    const names = Array.isArray(value) ? value : [];
    return <TagValueField {...shared} value={names} onChange={(v) => onChange(v)} />;
  }
  if (field.kind === "folder") {
    return (
      <FolderValueField {...shared} value={typeof value === "string" ? value : ""} onChange={(v) => onChange(v)} />
    );
  }
  return (
    <FileValueField {...shared} value={typeof value === "number" ? value : undefined} onChange={(v) => onChange(v)} />
  );
}

/** One field of a form, drawn by its kind's control. */
export function FormFieldView(props: FormFieldProps): JSX.Element {
  switch (props.field.kind) {
    case "text":
    case "textarea":
    case "number":
      return <TextValueField {...props} />;
    case "select":
      return <SelectValueField {...props} />;
    case "segmented":
      return <SegmentedValueField {...props} />;
    case "checkbox":
    case "switch":
      return <BoolValueField {...props} />;
    case "slider":
      return <SliderValueField {...props} />;
    default:
      return <LibraryValueField {...props} />;
  }
}
