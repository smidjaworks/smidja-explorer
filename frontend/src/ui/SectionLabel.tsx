import type { JSX } from "preact";
import { cx } from "./cx";
import { Icon } from "./Icon";

export interface SectionLabelProps {
  /** The name of the group, in the label type. */
  title: string;
  /** Whether the group is shown; read only with onToggle. Default true. */
  open?: boolean;
  /** Adds the button that folds the group, called with the state a press asks for. */
  onToggle?: (open: boolean) => void;
  /** Names the button by what a press does, such as Hide sites. Default the title. */
  toggleLabel?: string;
}

export interface FoldButtonProps {
  open: boolean;
  label: string;
  onToggle: (open: boolean) => void;
}

/** The smallest plain icon button: a chevron down while the group is open, right while it is folded. */
function FoldButton({ open, label, onToggle }: FoldButtonProps): JSX.Element {
  return (
    <button
      type="button"
      class="ap-btn ap-btn--plain ap-btn--xs ap-btn--icon"
      aria-expanded={open}
      aria-label={label}
      title={label}
      onClick={() => onToggle(!open)}
    >
      <Icon name={open ? "chevron-down" : "chevron-right"} />
    </button>
  );
}

/** The label over a group of a sidebar or a panel; with onToggle, the button that folds the group. */
export function SectionLabel({ title, open = true, onToggle, toggleLabel }: SectionLabelProps): JSX.Element {
  return (
    <div class={cx("ap-seclabel", onToggle && "ap-seclabel--fold")}>
      {onToggle ? <FoldButton open={open} label={toggleLabel ?? title} onToggle={onToggle} /> : null}
      <h2 class="ap-seclabel__title">{title}</h2>
    </div>
  );
}
