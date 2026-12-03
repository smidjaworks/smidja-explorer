import type { ComponentChildren, JSX } from "preact";
import { Button } from "./Button";
import { Icon } from "./Icon";

export interface InlineErrorProps {
  /** What failed and, when it helps, what still works, as the screen's text. Nothing is drawn without it. */
  children?: ComponentChildren;
  /** Label of one small plain button after the words, such as Try again. */
  action?: string;
  onAction?: () => void;
}

/** Whether there is something to say: an empty string, null or false says nothing. */
const says = (children: ComponentChildren): boolean =>
  children !== undefined && children !== null && children !== false && children !== "";

/** A failure of a form or a dialog as a whole, above its buttons: the alert mark in danger and the words, read at once. */
export function InlineError({ children, action, onAction }: InlineErrorProps): JSX.Element | null {
  if (!says(children)) return null;
  return (
    <p class="ap-inline-error" role="alert">
      <Icon name="alert" size={16} />
      <span class="ap-inline-error__text">{children}</span>
      {action ? (
        <Button size="xs" variant="plain" onClick={() => onAction?.()}>
          {action}
        </Button>
      ) : null}
    </p>
  );
}
