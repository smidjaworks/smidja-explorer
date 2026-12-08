// The pill in the window strip (boards 6 and 61): the state of the
// background work in one Status, with its one button; a click on the pill
// opens the queue; while work runs, the one Pause menu (board 174). How it looks in each state is pillLook.ts.

import type { JSX } from "preact";
import { openQueue } from "../tabs";
import { Status } from "../ui";
import { PauseMenu } from "./PauseMenu";
import { pillLook, type PillState } from "./pillLook";

export interface WorkPillProps {
  pill: PillState;
}

/** The background work's pill. */
export function WorkPill({ pill }: WorkPillProps): JSX.Element {
  const { tone, icon, text, action, pause } = pillLook(pill);
  return (
    <Status
      shape="pill"
      tone={tone}
      {...(icon ? { icon } : {})}
      {...(action ? { action: action.label, onAction: action.run } : {})}
      {...(pause ? { menu: <PauseMenu size="xs" /> } : {})}
      onOpen={openQueue}
    >
      {text}
    </Status>
  );
}
