import type { ComponentChildren, JSX } from "preact";
import { useId, useRef } from "preact/hooks";
import { cx } from "./cx";
import { Icon, type IconName } from "./Icon";
import { keepComposing } from "./keys";

export interface FieldProps {
  /** Shown above in mute. Without one, pass aria-label. */
  label?: string;
  "aria-label"?: string;
  /** With onChange it is controlled; without, it is the starting text. */
  value?: string;
  /** An example, never the label. */
  placeholder?: string;
  /** The reason, shown under the field in danger. */
  error?: string;
  /** Shown under the field in mute; hidden while there is an error. */
  hint?: string;
  /** Where the error or the hint goes: a line under the field, or floating over what is below so a bar keeps its height. */
  below?: "line" | "float";
  /** Search look: magnifier icon and radius-md. */
  search?: boolean;
  /** radius-md without the magnifier, for the address bar. */
  rounded?: boolean;
  /** Key hint at the right edge, such as Ctrl K. */
  keyHint?: string;
  /** 32 or 40px tall. lg is for the one main search of a screen. */
  size?: "md" | "lg";
  /** A note field, several lines tall. */
  multiline?: boolean;
  /** With multiline: the height in lines of text, instead of the default three. */
  rows?: number;
  /** The most characters it takes, counted as code points (an emoji is one); typing stops there and a longer paste is cut. */
  maxLength?: number;
  /** A number: the number keyboard, tabular figures, and only a number's characters taken as typed. */
  numeric?: boolean;
  /** Cannot be typed in now: natively disabled, its text in mute. Not for text still loading (readOnly). */
  disabled?: boolean;
  /** Use on a raised surface, so the well stays visible. */
  ground?: "panel";
  /** Icon at the left edge. */
  icon?: IconName;
  /** Off for paths and other text that is not prose. */
  spellcheck?: boolean;
  /** A key or another secret: its characters hidden as typed. */
  secret?: boolean;
  /** Chips shown inside the well before the text, for active filters. */
  children?: ComponentChildren;
  /** Shown but not yet to be typed in: the text it holds is still being read. */
  readOnly?: boolean;
  /** Called on every change of the text. */
  onChange?: (value: string) => void;
  /** A form's field that is not typed in: this control in place of the well, under the label, with the error or the hint under it. Only label, hint and error are read with it. */
  control?: ComponentChildren;
}

function wellClasses({ search, rounded, size, multiline, rows, ground, error }: FieldProps): string {
  return cx(
    "ap-field__well",
    (search || rounded) && "ap-field__well--search",
    size === "lg" && "ap-field__well--lg",
    multiline && "ap-field__well--multi",
    multiline && rows !== undefined && "ap-field__well--rows",
    ground === "panel" && "ap-field__well--panel",
    error && "is-error",
  );
}

export interface TextBoxProps extends FieldProps {
  id: string;
  /** The ID of the line under the field, when there is one. */
  describedBy: string | undefined;
}

/** What a numbers-only field takes as typed: a number on its way, one sign, one point or comma. */
const NUMBER_TYPED = /^[-+]?\d*(?:[.,]\d*)?$/;

/** A text cut to the most characters, counted as code points, as a form's check counts them. */
export function within(text: string, most: number | undefined): string {
  if (most === undefined) return text;
  const chars = [...text];
  return chars.length <= most ? text : chars.slice(0, most).join("");
}

/** What a box takes as typed: for a numbers-only box only a number on its way, else the text cut at its most characters. */
interface Typing {
  numeric: boolean;
  most: number | undefined;
}

/** The text a box takes as typed: everything up to its most characters, or for a numbers-only box only a number on its way, the box going back to the last good text otherwise. */
function useTyping(
  { numeric, most }: Typing,
  value: string | undefined,
  onChange: ((value: string) => void) | undefined,
): (box: HTMLInputElement | HTMLTextAreaElement) => void {
  const good = useRef(value ?? "");
  if (onChange) good.current = value ?? "";
  return (box) => {
    if (numeric && !NUMBER_TYPED.test(box.value)) {
      box.value = good.current;
      return;
    }
    const text = within(box.value, most);
    if (text !== box.value) box.value = text;
    good.current = text;
    onChange?.(text);
  };
}

/** The attributes the input and the textarea share. */
function boxAttributes(p: TextBoxProps) {
  const numeric = p.numeric === true;
  return {
    id: p.id,
    class: cx("ap-field__input", numeric && "ap-field__input--numeric"),
    "aria-describedby": p.describedBy,
    placeholder: p.placeholder,
    spellcheck: numeric ? false : p.spellcheck,
    "aria-label": p.label ? undefined : (p["aria-label"] ?? p.placeholder),
    "aria-invalid": p.error ? true : undefined,
    readOnly: p.readOnly || undefined,
    disabled: p.disabled || undefined,
    inputMode: numeric ? "decimal" : undefined,
    autoComplete: numeric ? "off" : undefined,
    value: p.onChange ? (p.value ?? "") : undefined,
    defaultValue: p.onChange ? undefined : p.value,
    onKeyDown: keepComposing,
  };
}

/** The input or the textarea of a field. With onChange the text is the parent's. */
function TextBox(props: TextBoxProps): JSX.Element {
  const { multiline = false, secret = false, numeric = false, rows, value, onChange } = props;
  const typed = useTyping({ numeric, most: props.maxLength }, value, onChange);
  const box = boxAttributes(props);
  if (multiline) return <textarea {...box} rows={rows} onInput={(e) => typed(e.currentTarget)} />;
  if (secret) return <input type="password" {...box} onInput={(e) => typed(e.currentTarget)} />;
  return <input type="text" {...box} onInput={(e) => typed(e.currentTarget)} />;
}

export interface BelowProps {
  id: string | undefined;
  error: string | undefined;
  hint: string | undefined;
}

/** The line under a field: its error, or else its hint, or nothing. */
function Below({ id, error, hint }: BelowProps): JSX.Element | null {
  if (error) {
    return (
      <span id={id} class="ap-field__error">
        {error}
      </span>
    );
  }
  if (!hint) return null;
  return (
    <span id={id} class="ap-field__hint">
      {hint}
    </span>
  );
}

/** A note field's height in lines, as the variable its well's rule reads. */
function rowsStyle({ multiline, rows }: FieldProps): Record<string, string> | undefined {
  return multiline && rows !== undefined ? { "--ap-rows": String(rows) } : undefined;
}

export interface ControlFieldProps {
  label: string | undefined;
  error: string | undefined;
  hint: string | undefined;
  control: ComponentChildren;
}

/** A field that is not typed in: its label over the control, a group named by it and described by the line under it. */
function ControlField({ label, error, hint, control }: ControlFieldProps): JSX.Element {
  const id = useId();
  const below = error || hint ? `${id}-below` : undefined;
  return (
    <div
      class="ap-field"
      role="group"
      aria-labelledby={label ? `${id}-label` : undefined}
      aria-describedby={below}
      aria-invalid={error ? true : undefined}
    >
      {label ? (
        <span id={`${id}-label`} class="ap-field__label">
          {label}
        </span>
      ) : null}
      {control}
      <Below id={below} error={error} hint={hint} />
    </div>
  );
}

/** A text field: form field, search, address or note, with a hint or an error under it; or another control in its place. */
export function Field(props: FieldProps): JSX.Element {
  if (props.control === undefined) return <TextField {...props} />;
  return <ControlField label={props.label} error={props.error} hint={props.hint} control={props.control} />;
}

/** A field typed in: its label, the well with the box, and the line under it. */
function TextField(props: FieldProps): JSX.Element {
  const {
    label,
    error,
    hint,
    below: place = "line",
    keyHint,
    search = false,
    icon = search ? "search" : undefined,
    children,
  } = props;
  const id = useId();
  const below = error || hint ? `${id}-below` : undefined;
  return (
    <div class={cx("ap-field", place === "float" && "ap-field--float")}>
      <label class="ap-field__main">
        {label ? <span class="ap-field__label">{label}</span> : null}
        <span class={wellClasses(props)} style={rowsStyle(props)}>
          {icon ? <Icon name={icon} /> : null}
          {children}
          <TextBox {...props} id={id} describedBy={below} />
          {keyHint ? <span class="ap-badge ap-badge--key">{keyHint}</span> : null}
        </span>
      </label>
      <Below id={below} error={error} hint={hint} />
    </div>
  );
}
