import type { ComponentChildren, JSX } from "preact";
import { cloneElement, isValidElement } from "preact";
import { cx } from "./cx";

export interface SettingRowProps {
  /** What the setting is, in 500. With controlId it is the control's label, so a click on it presses the switch. */
  title: string;
  /** What it does, one or two short sentences under the title in mute, held to the measure. */
  hint?: string;
  /** The one control at the row's right end: a Switch, a SegmentedControl, a MenuButton, a Slider, a small Button. */
  control?: ComponentChildren;
  /** The control's id: the title becomes its label and the hint its description (`<id>-hint`). */
  controlId?: string;
  /** raised (default): its own raised ground, a setting on a section's panel. plain: inside a Card or a panel with a ground. */
  variant?: "raised" | "plain";
  /** The title in mute; the control takes its own disabled and reason. */
  disabled?: boolean;
  /** What belongs to this setting alone, under its hint: a Status, an InlineError, a path. Not another setting. */
  children?: ComponentChildren;
}

/** The control with the row's id and hint, when the row names it. */
function labelled(control: ComponentChildren, id: string | undefined, hintId: string | undefined): ComponentChildren {
  if (id === undefined || !isValidElement(control)) return control;
  return cloneElement(control, { id, "aria-describedby": hintId });
}

/** One setting: its title with its hint under it, and its one control at the row's right end. */
export function SettingRow({
  title,
  hint,
  control,
  controlId,
  variant = "raised",
  disabled = false,
  children,
}: SettingRowProps): JSX.Element {
  const hasHint = hint !== undefined && hint !== "";
  const hintId = controlId !== undefined && hasHint ? `${controlId}-hint` : undefined;
  return (
    <div class={cx("ap-setrow", `ap-setrow--${variant}`, disabled && "is-disabled")}>
      <div class="ap-setrow__text">
        {controlId !== undefined ? (
          <label class="ap-setrow__title" for={controlId}>
            {title}
          </label>
        ) : (
          <span class="ap-setrow__title">{title}</span>
        )}
        {hasHint ? (
          <span class="ap-setrow__hint" id={hintId}>
            {hint}
          </span>
        ) : null}
        {children !== undefined && children !== null ? <div class="ap-setrow__more">{children}</div> : null}
      </div>
      {control !== undefined && control !== null ? (
        <div class="ap-setrow__control">{labelled(control, controlId, hintId)}</div>
      ) : null}
    </div>
  );
}
