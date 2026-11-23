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
  step?: number;
  /** Called while the thumb is dragged, with the value it asks for. */
  onChange?: (value: number) => void;
}

export function Slider(p: SliderProps) {
  // The input goes back to the prop at once, so it shows the new value only when the parent sets it.
  const change = (input: HTMLInputElement): void => {
    const asked = Number(input.value);
    input.value = String(p.value);
    p.onChange?.(asked);
  };
  return (
    <label class="ap-slider">
      {p.label ? <span>{p.label}</span> : null}
      <input
        type="range"
        min={p.min ?? 0}
        max={p.max ?? 100}
        step={p.step}
        value={p.value}
        aria-label={p["aria-label"]}
        onInput={(e) => change(e.currentTarget)}
      />
    </label>
  );
}
