import type { JSX } from "preact";

export interface SliderProps {
  /** Shown to the left in mute. */
  label?: string;
  /** Names the slider when it has no label. */
  "aria-label"?: string;
  /** The parent keeps the value. */
  value: number;
  /** Default 0. */
  min?: number;
  /** Default 100. */
  max?: number;
  /** A slider over a few steps runs over their indices with step 1. */
  step?: number;
  /** The value in words, for a screen reader and the tooltip, such as "320 pixels". */
  valueText?: string;
  /** Tooltip; default the value in words. */
  title?: string;
  /** Called while the thumb is dragged, with the value it asks for. */
  onChange?: (value: number) => void;
}

/** A value set by feel. A native range input. */
export function Slider({
  label,
  "aria-label": ariaLabel,
  value,
  min = 0,
  max = 100,
  step,
  valueText,
  title = valueText,
  onChange,
}: SliderProps): JSX.Element {
  // The input goes back to the prop at once, so it shows the new value only when the parent sets it.
  const change = (input: HTMLInputElement): void => {
    const asked = Number(input.value);
    input.value = String(value);
    onChange?.(asked);
  };
  return (
    <label class="ap-slider">
      {label ? <span>{label}</span> : null}
      <input
        type="range"
        min={min}
        max={max}
        step={step}
        value={value}
        aria-label={ariaLabel}
        aria-valuetext={valueText}
        title={title}
        onInput={(e) => change(e.currentTarget)}
      />
    </label>
  );
}
