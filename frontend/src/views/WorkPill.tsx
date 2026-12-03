// The pill in the window strip (boards 6 and 61): the state of the
// background work in one Status, with its one button; a click on the pill
// opens the queue. How it looks in each state is pillLook.ts.

import type { JSX } from "preact";
import { openQueue } from "../tabs";
import { Status } from "../ui";
import { pillLook, type PillState } from "./pillLook";

export interface WorkPillProps {
  pill: PillState;
}

/** The background work's pill. */
export function WorkPill({ pill }: WorkPillProps): JSX.Element {
  const { tone, icon, text, action } = pillLook(pill);
  return (
    <Status
      shape="pill"
      tone={tone}
      {...(icon ? { icon } : {})}
      {...(action ? { action: action.label, onAction: action.run } : {})}
      onOpen={openQueue}
    >
      {text}
    </Status>
  );
}
