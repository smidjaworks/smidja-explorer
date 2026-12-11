import type { JSX } from "preact";

export interface SwitchProps {
  /** Whether it is on. The parent keeps the state. */
  checked: boolean;
  /** Sits to the right; part of the click target. */
  label?: string;
  /** Names the switch when it has no label. */
  "aria-label"?: string;
  /** Set by SettingRow's controlId, so the row's title is its label. */
  id?: string;
  /** Set by SettingRow: the hint under the title. */
  "aria-describedby"?: string;
  disabled?: boolean;
  /** Its tooltip: the words and the key that does the same (Grey (G), board 222). */
  title?: string;
  /** Called with the state the click asks for. */
  onChange?: (checked: boolean) => void;
}

/** An on/off setting that takes effect at once. */
export function Switch({
  checked,
  label,
  "aria-label": ariaLabel,
  id,
  "aria-describedby": describedBy,
  disabled,
  title,
  onChange,
}: SwitchProps): JSX.Element {
  return (
    <button
      type="button"
      role="switch"
      class="ap-switch"
      id={id}
      aria-checked={checked}
      aria-label={ariaLabel}
      aria-describedby={describedBy}
      disabled={disabled}
      title={title}
      onClick={() => onChange?.(!checked)}
    >
      <span class="ap-switch__track">
        <span class="ap-switch__knob" />
      </span>
      {label ? <span>{label}</span> : null}
    </button>
  );
}
