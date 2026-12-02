import type { ComponentChildren, JSX } from "preact";
import { useEffect, useState } from "preact/hooks";
import { EmptyState } from "./EmptyState";
import type { IconName } from "./Icon";
import { Status } from "./Status";

/** How long a load runs before TabState says it is loading, so a quick one does not flash. */
export const TAB_LOADING_DELAY_MS = 300;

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

/** False until `ms` have passed since it was first drawn with `on`, then true; false again once `on` goes. */
function useAfter(on: boolean, ms: number): boolean {
  const [past, setPast] = useState<boolean>(false);
  useEffect(() => {
    setPast(false);
    if (!on) return undefined;
    const timer = setTimeout(() => setPast(true), ms);
    return () => clearTimeout(timer);
  }, [on, ms]);
  return on && past;
}

/**
 * What a tool tab shows in place of its content: loading (a Status, only once
 * the load has taken TAB_LOADING_DELAY_MS), nothing yet (an EmptyState with
 * the tab's icon), or what it needs first (the lock, never a tone). One look
 * and one place in every tab. A load that failed is LoadFailed.
 */
export function TabState({ state = "loading", title, children, icon, action, onAction }: TabStateProps): JSX.Element {
  const shown = useAfter(state === "loading", TAB_LOADING_DELAY_MS);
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
