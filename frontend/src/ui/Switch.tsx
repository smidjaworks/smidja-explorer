export interface SwitchProps {
  /** Whether it is on. The parent keeps the state. */
  checked: boolean;
  /** Sits to the right; part of the click target. */
  label?: string;
  /** Names the switch when it has no label. */
  "aria-label"?: string;
  disabled?: boolean;
  /** Called with the state the click asks for. */
  onChange?: (checked: boolean) => void;
}

export function Switch(p: SwitchProps) {
  return (
    <button
      type="button"
      role="switch"
      class="ap-switch"
      aria-checked={p.checked}
      aria-label={p["aria-label"]}
      disabled={p.disabled}
      onClick={() => p.onChange?.(!p.checked)}
    >
      <span class="ap-switch__track">
        <span class="ap-switch__knob" />
      </span>
      {p.label ? <span>{p.label}</span> : null}
    </button>
  );
}
