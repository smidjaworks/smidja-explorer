import type { JSX } from "preact";
import { cx } from "./cx";
import { useTakeFocus } from "./focus";
import { Icon, type IconName } from "./Icon";

/** The colour of an icon the owner chose: the text colour, or one of the two thumbnail tones. */
export type IconTint = "ink" | "cool" | "warm";

export interface TintOption {
  value: IconTint;
  /** The name of the colour, read out and shown as a tooltip. */
  label: string;
}

export interface IconPickerProps {
  /** The icons to choose from, six to a row. */
  icons: readonly IconName[];
  /** The chosen icon. */
  value: IconName;
  onChange: (name: IconName) => void;
  /** The name of an icon, read out and shown as a tooltip. */
  iconLabel: (name: IconName) => string;
  /** The colours to choose from, in a row under the icons; none, no row. */
  tints?: readonly TintOption[];
  /** The chosen colour; the icons are drawn in it. */
  tint?: IconTint;
  onTint?: (tint: IconTint) => void;
  /** Called on Escape. The parent takes the picker away. */
  onClose?: () => void;
  /** Move keyboard focus to the chosen icon when it appears, and back when it goes. */
  autoFocus?: boolean;
  /** What the icon is for. */
  "aria-label"?: string;
}

export interface TintRowProps {
  tints: readonly TintOption[];
  tint: IconTint;
  onTint?: ((tint: IconTint) => void) | undefined;
}

const COLUMNS = 6; // as many as components.css puts in a row
const STEPS: Readonly<Record<string, number>> = { ArrowLeft: -1, ArrowRight: 1, ArrowUp: -COLUMNS, ArrowDown: COLUMNS };

/** The icon a key leads to, held at the ends; undefined for a key that does not move. */
export function iconStep(key: string, at: number, count: number): number | undefined {
  if (key === "Home") return 0;
  if (key === "End") return count - 1;
  const by = Object.hasOwn(STEPS, key) ? STEPS[key] : undefined;
  return by === undefined ? undefined : Math.max(0, Math.min(count - 1, at + by));
}

/** The arrow keys, Home and End move among the icons; the picker's keys go no further, Escape closes it. */
function onKey(event: KeyboardEvent, onClose: (() => void) | undefined): void {
  if (event.key === "Escape") {
    if (!onClose) return;
    event.stopPropagation();
    event.preventDefault();
    onClose();
    return;
  }
  event.stopPropagation();
  const { currentTarget, target } = event;
  if (!(currentTarget instanceof HTMLElement) || !(target instanceof HTMLElement)) return;
  const stops = Array.from(currentTarget.querySelectorAll<HTMLElement>(".ap-iconpick__grid button"));
  const at = stops.indexOf(target);
  const to = at < 0 ? undefined : iconStep(event.key, at, stops.length);
  if (to === undefined) return;
  event.preventDefault();
  stops[to]?.focus();
}

/** The swatches of the colours under the icons. */
function TintRow({ tints, tint, onTint }: TintRowProps): JSX.Element {
  return (
    <div class="ap-iconpick__tints">
      {tints.map((o) => (
        <button
          key={o.value}
          type="button"
          class={`ap-iconpick__tint--${o.value}`}
          title={o.label}
          aria-label={o.label}
          aria-pressed={o.value === tint}
          onClick={() => onTint?.(o.value)}
        />
      ))}
    </div>
  );
}

/** A choice of an icon, and of its colour, for a thing the owner names, such as a pin. */
export function IconPicker({
  icons,
  value,
  onChange,
  iconLabel,
  tints = [],
  tint = "ink",
  onTint,
  onClose,
  autoFocus = false,
  "aria-label": ariaLabel,
}: IconPickerProps): JSX.Element {
  const reachable = icons.includes(value) ? value : icons[0];
  const root = useTakeFocus<HTMLDivElement>(autoFocus, (el) => el.querySelector<HTMLElement>('[aria-pressed="true"]'));
  return (
    <div
      ref={root}
      class={cx("ap-iconpick", tint !== "ink" && `ap-iconpick--${tint}`)}
      role="group"
      aria-label={ariaLabel}
      onKeyDown={(e) => onKey(e, onClose)}
    >
      <div class="ap-iconpick__grid">
        {icons.map((name) => (
          <button
            key={name}
            type="button"
            title={iconLabel(name)}
            aria-label={iconLabel(name)}
            aria-pressed={name === value}
            tabIndex={name === reachable ? 0 : -1}
            onClick={() => onChange(name)}
          >
            <Icon name={name} />
          </button>
        ))}
      </div>
      {tints.length > 0 ? <TintRow tints={tints} tint={tint} onTint={onTint} /> : null}
    </div>
  );
}
