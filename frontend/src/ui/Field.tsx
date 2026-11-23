import type { ComponentChildren } from "preact";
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

function wellClasses(p: FieldProps): string {
  return cx(
    "ap-field__well",
    (p.search || p.rounded) && "ap-field__well--search",
    p.size === "lg" && "ap-field__well--lg",
    p.multiline && "ap-field__well--multi",
    p.ground === "panel" && "ap-field__well--panel",
    p.error && "is-error",
  );
}

/** What the input and the textarea share. With onChange the text is the parent's. */
function boxProps(p: FieldProps) {
  return {
    class: "ap-field__input",
    placeholder: p.placeholder,
    spellcheck: p.spellcheck,
    "aria-label": p.label ? undefined : (p["aria-label"] ?? p.placeholder),
    "aria-invalid": p.error ? true : undefined,
    value: p.onChange ? (p.value ?? "") : undefined,
    defaultValue: p.onChange ? undefined : p.value,
  };
}

function TextBox(p: FieldProps) {
  const { onChange } = p;
  if (p.multiline) return <textarea {...boxProps(p)} onInput={(e) => onChange?.(e.currentTarget.value)} />;
  return <input type="text" {...boxProps(p)} onInput={(e) => onChange?.(e.currentTarget.value)} />;
}

export function Field(p: FieldProps) {
  const icon = p.icon ?? (p.search ? "search" : undefined);
  return (
    <label class="ap-field">
      {p.label ? <span class="ap-field__label">{p.label}</span> : null}
      <span class={wellClasses(p)}>
        {icon ? <Icon name={icon} /> : null}
        {p.children}
        <TextBox {...p} />
        {p.keyHint ? <span class="ap-badge ap-badge--key">{p.keyHint}</span> : null}
      </span>
      {p.error ? <span class="ap-field__error">{p.error}</span> : null}
    </label>
  );
}
