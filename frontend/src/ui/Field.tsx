import type { ComponentChildren, JSX } from "preact";
import { useId } from "preact/hooks";
import { cx } from "./cx";
import { Icon, type IconName } from "./Icon";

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
}

function wellClasses({ search, rounded, size, multiline, ground, error }: FieldProps): string {
  return cx(
    "ap-field__well",
    (search || rounded) && "ap-field__well--search",
    size === "lg" && "ap-field__well--lg",
    multiline && "ap-field__well--multi",
    ground === "panel" && "ap-field__well--panel",
    error && "is-error",
  );
}

export interface TextBoxProps extends FieldProps {
  id: string;
  /** The ID of the line under the field, when there is one. */
  describedBy: string | undefined;
}

/** The input or the textarea of a field. With onChange the text is the parent's. */
function TextBox({
  label,
  "aria-label": ariaLabel,
  value,
  placeholder,
  error,
  multiline = false,
  spellcheck,
  secret = false,
  readOnly = false,
  onChange,
  id,
  describedBy,
}: TextBoxProps): JSX.Element {
  const box = {
    id,
    class: "ap-field__input",
    "aria-describedby": describedBy,
    placeholder,
    spellcheck,
    "aria-label": label ? undefined : (ariaLabel ?? placeholder),
    "aria-invalid": error ? true : undefined,
    readOnly: readOnly || undefined,
    value: onChange ? (value ?? "") : undefined,
    defaultValue: onChange ? undefined : value,
  };
  if (multiline) return <textarea {...box} onInput={(e) => onChange?.(e.currentTarget.value)} />;
  if (secret) return <input type="password" {...box} onInput={(e) => onChange?.(e.currentTarget.value)} />;
  return <input type="text" {...box} onInput={(e) => onChange?.(e.currentTarget.value)} />;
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

/** A text field: form field, search, address or note, with a hint or an error under it. */
export function Field(props: FieldProps): JSX.Element {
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
        <span class={wellClasses(props)}>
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
