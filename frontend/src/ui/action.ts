import type { IconName } from "./Icon";

/** The one shape of an action handed to a component (Toast, JobCard): its words, what it does, its look as a Button. */
export interface UiAction {
  label: string;
  onClick: () => void;
  /** As Button. Default quiet. A Toast draws its actions alike and reads neither this nor icon. */
  variant?: "primary" | "quiet" | "plain" | "danger";
  icon?: IconName;
  /** As Button: makes it a toggle that says aria-pressed. A Toast reads neither this nor title. */
  pressed?: boolean;
  /** Tooltip. */
  title?: string;
}
