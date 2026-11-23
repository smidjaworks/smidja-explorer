import type { ComponentChildren, JSX } from "preact";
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
  /** Chips shown inside the well before the text, for active filters. */
  children?: ComponentChildren;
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

/** The input or the textarea of a field. With onChange the text is the parent's. */
function TextBox({
  label,
  "aria-label": ariaLabel,
  value,
  placeholder,
  error,
  multiline = false,
  spellcheck,
  onChange,
}: FieldProps): JSX.Element {
  const box = {
    class: "ap-field__input",
    placeholder,
    spellcheck,
    "aria-label": label ? undefined : (ariaLabel ?? placeholder),
    "aria-invalid": error ? true : undefined,
    value: onChange ? (value ?? "") : undefined,
    defaultValue: onChange ? undefined : value,
  };
  if (multiline) return <textarea {...box} onInput={(e) => onChange?.(e.currentTarget.value)} />;
  return <input type="text" {...box} onInput={(e) => onChange?.(e.currentTarget.value)} />;
}

/** A text field: form field, search, address or note. */
export function Field(props: FieldProps): JSX.Element {
  const { label, error, keyHint, search = false, icon = search ? "search" : undefined, children } = props;
  return (
    <label class="ap-field">
      {label ? <span class="ap-field__label">{label}</span> : null}
      <span class={wellClasses(props)}>
        {icon ? <Icon name={icon} /> : null}
        {children}
        <TextBox {...props} />
        {keyHint ? <span class="ap-badge ap-badge--key">{keyHint}</span> : null}
      </span>
      {error ? <span class="ap-field__error">{error}</span> : null}
    </label>
  );
}
