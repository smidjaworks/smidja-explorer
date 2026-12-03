import type { ComponentChildren, JSX } from "preact";
import { EmptyState } from "./EmptyState";
import type { IconName } from "./Icon";
import { Status } from "./Status";
import { useWaited, WAIT_SLOW_MS } from "./wait";

/** How long a load runs before TabState says it is loading, so a quick one does not flash: the wait-slow token. */
export const TAB_LOADING_DELAY_MS = WAIT_SLOW_MS;

export interface TabStateProps {
  /** loading: the content is on its way. empty: nothing to show yet, and why. needs: the tab needs something first, a model, a supported graphics card or a switch in Settings. Default loading. */
  state?: "loading" | "empty" | "needs";
  /** One sentence: Loading the duplicate groups…, No duplicates found, Look-alike groups need the image similarity model. */
  title: string;
  /** Empty and needs: what to do about it, in mute. */
  children?: ComponentChildren;
  /** Empty: the tab's own icon. Needs: always the lock, so it is not read. */
  icon?: IconName;
  /** The one button: Open Models, Open Settings, Clear the filter. */
  action?: string;
  onAction?: () => void;
}

/**
 * What a tool tab shows in place of its content: loading (a Status, only once
 * the load has taken TAB_LOADING_DELAY_MS), nothing yet (an EmptyState with
 * the tab's icon), or what it needs first (the lock, never a tone). One look
 * and one place in every tab. A load that failed is LoadFailed.
 */
export function TabState({ state = "loading", title, children, icon, action, onAction }: TabStateProps): JSX.Element {
  const shown = useWaited(state === "loading");
  if (state === "loading") {
    return (
      <div class="ap-tabstate ap-tabstate--loading" role="status">
        {shown ? <Status>{title}</Status> : null}
      </div>
    );
  }
  const mark = state === "needs" ? "lock" : icon;
  return (
    <div class={`ap-tabstate ap-tabstate--${state}`}>
      <EmptyState
        plain
        title={title}
        {...(mark ? { icon: mark } : {})}
        {...(action ? { action } : {})}
        {...(onAction ? { onAction } : {})}
      >
        {children}
      </EmptyState>
    </div>
  );
}
