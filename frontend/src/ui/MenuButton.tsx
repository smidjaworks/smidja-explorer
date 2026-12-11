import type { JSX, RefObject } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import { buttonClass } from "./Button";
import { useControlled } from "./controlled";
import { cx, has } from "./cx";
import { Floating } from "./Floating";
import { Icon, type IconName } from "./Icon";
import { Menu, type MenuEntry } from "./Menu";
import { pickerClass } from "./Picker";
import { under, type Point } from "./place";

export interface MenuButtonProps<V extends string | number> {
  /** The button's words, or the Picker's label before the value. */
  label?: string;
  /** With it, the button looks like a Picker: the current choice in a well. */
  value?: string;
  /** The Menu's items. */
  items: readonly MenuEntry<V>[];
  /** Called with the item chosen; the menu closes. */
  onSelect: (value: V) => void;
  /** Whether the menu is open. Leave out to let it keep its own state. */
  open?: boolean;
  /** Open at first, keeping its own state; for a board. */
  defaultOpen?: boolean;
  /** Called with the state a press, a choice, Escape or a press outside asks for. */
  onOpenChange?: (open: boolean) => void;
  /** The Button's look when there is no value. Default quiet. */
  variant?: "quiet" | "plain";
  /** As Button, when there is no value. */
  size?: "md" | "sm" | "xs";
  /** Icon before the label. */
  icon?: IconName;
  /** Square icon button, such as a row's More; give it an aria-label. */
  iconOnly?: boolean;
  /** Picker look: stretch to the container. */
  fill?: boolean;
  /** Picker look: the value in mono type, for paths. */
  mono?: boolean;
  /** Which edge of the button the menu lines up with. Default start. */
  align?: "start" | "end";
  disabled?: boolean;
  /** Names the button and its menu; default the label (and the value). */
  "aria-label"?: string;
  /** Names the menu where the label stands outside the button; default aria-label, then label. */
  menuLabel?: string;
  /** Tooltip. With a value, default the value, so one cut with an ellipsis can be read whole. */
  title?: string;
  /** The button's id, for a label outside it (SettingRow's title). */
  id?: string;
  /** What describes the button (SettingRow's hint). */
  "aria-describedby"?: string;
}

export interface TriggerProps {
  open: boolean;
  label: string | undefined;
  value: string | undefined;
  variant: "quiet" | "plain";
  size: "md" | "sm" | "xs";
  icon: IconName | undefined;
  iconOnly: boolean;
  fill: boolean;
  mono: boolean;
  disabled: boolean | undefined;
  ariaLabel: string | undefined;
  title: string | undefined;
  id: string | undefined;
  describedBy: string | undefined;
  onPress: () => void;
  onKeyDown: (event: KeyboardEvent) => void;
}

/** The button: a Picker's look with a value, else a Button's with a small chevron, or an icon button. */
function Trigger({
  open,
  label,
  value,
  variant,
  size,
  icon,
  iconOnly,
  fill,
  mono,
  disabled,
  ariaLabel,
  title,
  id,
  describedBy,
  onPress,
  onKeyDown,
}: TriggerProps): JSX.Element {
  const picker = has(value);
  const classes = picker ? pickerClass({ fill }) : buttonClass({ variant, size, iconOnly });
  return (
    <button
      type="button"
      id={id}
      class={classes}
      aria-describedby={describedBy}
      aria-haspopup="menu"
      aria-expanded={open}
      aria-label={ariaLabel}
      title={title ?? (picker ? value : undefined)}
      disabled={disabled}
      onClick={onPress}
      onKeyDown={onKeyDown}
    >
      {icon ? <Icon name={icon} /> : null}
      {picker && has(label) ? <span class="ap-picker__label">{label}</span> : null}
      {picker ? <span class={cx("ap-picker__value", mono && "ap-mono")}>{value}</span> : null}
      {!picker && !iconOnly ? label : null}
      {iconOnly ? null : <Icon name="chevron-down" size={12} />}
    </button>
  );
}

/** The menu's name, when there is one. */
const nameOf = (name: string | undefined): { "aria-label"?: string } => (has(name) ? { "aria-label": name } : {});

/** Where the menu opens while it is shown: under the button, measured once it is drawn (so a menu open from the start has its place too). */
function useUnder(box: RefObject<HTMLSpanElement | null>, shown: boolean, align: "start" | "end"): Point | null {
  const [at, setAt] = useState<Point | null>(null);
  useLayoutEffect(() => setAt(shown ? under(box.current, align) : null), [shown, align]);
  return at;
}

/** A button that opens a Menu under itself; a choice, Escape or a press or right click outside closes it and gives the focus back. */
export function MenuButton<V extends string | number>(props: MenuButtonProps<V>): JSX.Element {
  const { label, items, onSelect, open, defaultOpen = false, onOpenChange, align = "start" } = props;
  const { "aria-label": ariaLabel, menuLabel } = props;
  const box = useRef<HTMLSpanElement>(null);
  const [shown, setShown] = useControlled<boolean>(open, defaultOpen, onOpenChange);
  const at = useUnder(box, shown, align);
  const choose = (v: V): void => {
    setShown(false);
    onSelect(v);
  };
  const onKeyDown = (event: KeyboardEvent): void => {
    if (event.key !== "ArrowDown" || shown) return;
    event.preventDefault();
    setShown(true);
  };
  return (
    <span
      ref={box}
      class={cx("ap-menubutton", align === "end" && "ap-menubutton--end", props.fill && "ap-menubutton--fill")}
    >
      <Trigger
        open={shown}
        label={label}
        value={props.value}
        variant={props.variant ?? "quiet"}
        size={props.size ?? "md"}
        icon={props.icon}
        iconOnly={props.iconOnly ?? false}
        fill={props.fill ?? false}
        mono={props.mono ?? false}
        disabled={props.disabled}
        ariaLabel={ariaLabel}
        title={props.title}
        id={props.id}
        describedBy={props["aria-describedby"]}
        onPress={() => setShown(!shown)}
        onKeyDown={onKeyDown}
      />
      {shown && at ? (
        <Floating at={at} align={align} onClose={() => setShown(false)}>
          <Menu
            autoFocus
            {...nameOf(menuLabel ?? ariaLabel ?? label)}
            items={items}
            onSelect={choose}
            onClose={() => setShown(false)}
          />
        </Floating>
      ) : null}
    </span>
  );
}
