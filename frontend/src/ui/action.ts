import type { IconName } from "./Icon";

/** The one shape of an action handed to a component (Toast, JobCard): its words, what it does, its look as a Button. */
export interface UiAction {
  label: string;
  onClick: () => void;
  /** As Button. Default quiet. A Toast draws its actions alike and reads neither this nor icon. */
  variant?: "primary" | "quiet" | "plain" | "danger";
  icon?: IconName;
  /** As Button: makes it a toggle that says aria-pressed. A Toast does not read this. */
  pressed?: boolean;
  /** Tooltip; with keys, the label and the keys, as "Undo (Ctrl Z)". */
  title?: string;
  /** The key that does the same, one text per key as KeyHints writes them (["Ctrl", "Z"]): a Toast draws them after the label in a key face (board 184). */
  keys?: readonly string[];
}
