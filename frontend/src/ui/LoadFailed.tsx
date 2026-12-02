import type { ComponentChildren, JSX } from "preact";
import { Banner } from "./Banner";

export interface LoadFailedProps {
  /** What could not be loaded, as a lead-in: The licences could not be loaded. */
  title: string;
  /** Why, in the error's words: The data folder cannot be read. */
  children?: ComponentChildren;
  /** The one button, Try again, where trying again can help; a file the app cannot open has none. */
  action?: string;
  onAction?: () => void;
}

/**
 * A tab's content could not be loaded: one danger Banner (role alert) with
 * what, why and Try again, never warn. In place of the content when nothing
 * was loaded, above it when only a reload failed. The same in every tab.
 */
export function LoadFailed({ title, children, action, onAction }: LoadFailedProps): JSX.Element {
  return (
    <Banner tone="danger" title={title} {...(action ? { action } : {})} {...(onAction ? { onAction } : {})}>
      {children}
    </Banner>
  );
}
