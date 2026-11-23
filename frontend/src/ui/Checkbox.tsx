import { Icon } from "./Icon";

export interface CheckboxProps {
  /** Whether it is ticked. The parent keeps the state. */
  checked: boolean;
  /** Sits to the right; part of the click target. */
  label?: string;
  /** Names the box when it has no label. */
  "aria-label"?: string;
  disabled?: boolean;
  /** Called with the state the click asks for. */
  onChange?: (checked: boolean) => void;
}

/** A native checkbox under the design system's box; the rules that join the two are in extra.css. */
export function Checkbox(p: CheckboxProps) {
  // The input goes back to the prop at once, so it shows the new state only when the parent sets it.
  const change = (input: HTMLInputElement): void => {
    const asked = input.checked;
    input.checked = p.checked;
    p.onChange?.(asked);
  };
  return (
    <label class="ap-check">
      <input
        type="checkbox"
        checked={p.checked}
        disabled={p.disabled}
        aria-label={p["aria-label"]}
        onChange={(e) => change(e.currentTarget)}
      />
      <span class="ap-check__box" aria-hidden="true">
        {p.checked ? <Icon name="check" size={12} /> : null}
      </span>
      {p.label ? <span>{p.label}</span> : null}
    </label>
  );
}
