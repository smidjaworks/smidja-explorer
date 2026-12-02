// The frame of a tool's tab over the browser (the tag manager, the
// duplicates, the file log...): it takes the keyboard while it is open and
// gives it back after. What is inside, the problem line too, is the tab's.

import type { ComponentChildren, JSX } from "preact";
import { useTakesKeys } from "./takesKeys";

export interface ToolTabProps {
  /** The tab's own class beside `tagman`, such as `dupes`; none for the tag manager. */
  name?: string;
  /** The window's keys while the tab is open. */
  onKey: (event: KeyboardEvent) => void;
  children: ComponentChildren;
}

/** An open tool tab: focused when it opens, hearing the window's keys while it is open. */
export function ToolTab({ name, onKey, children }: ToolTabProps): JSX.Element {
  const root = useTakesKeys(onKey);
  return (
    <div class={name === undefined ? "tagman" : `tagman ${name}`} ref={root} tabIndex={-1}>
      {children}
    </div>
  );
}
