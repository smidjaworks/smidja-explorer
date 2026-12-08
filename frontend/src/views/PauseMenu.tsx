// The one Pause menu (board 174): Pause for an hour, Pause until I resume,
// and the models' setting Run models only when I say, which is not a pause.
// The same menu in the pill and the Queue's heading.

import type { JSX } from "preact";
import { t } from "../i18n";
import * as jobs from "../jobs";
import * as lines from "../queuelines";
import { MenuButton, type MenuEntry } from "../ui";

/** The choices of the Pause menu. */
export type PauseChoice = "hour" | "untilResumed" | "manual";

/** The menu's items: the two lengths, then the models' setting, ticked while it is on. */
export function pauseItems(manual: boolean): readonly MenuEntry<PauseChoice>[] {
  return [
    { value: "hour", label: t("work.pauseAll.hour") },
    { value: "untilResumed", label: t("work.pauseAll.untilResumed") },
    "-",
    {
      value: "manual",
      label: t("work.pauseAll.manual"),
      hint: t("work.pauseAll.manualHint"),
      checked: manual,
      toggle: true,
    },
  ];
}

/** What a choice does: pauses all work for an hour or until resumed, or turns the models' setting on or off. */
export function choosePause(choice: PauseChoice): Promise<void> {
  if (choice === "hour") return jobs.pauseForAnHour();
  if (choice === "untilResumed") return jobs.pause();
  return lines.modelsPaused() ? jobs.resumeKind("describe") : jobs.pauseKind("describe");
}

export interface PauseMenuProps {
  /** xs in the pill; md in the Queue's heading. */
  size?: "md" | "xs";
}

/** Pause, a menu: for an hour, until I resume, and Run models only when I say. */
export function PauseMenu({ size = "md" }: PauseMenuProps): JSX.Element {
  return (
    <MenuButton<PauseChoice>
      label={t("work.pauseAll")}
      icon="pause"
      size={size}
      aria-label={t("work.pauseAll.label")}
      items={pauseItems(lines.modelsPaused())}
      onSelect={(v) => void choosePause(v)}
    />
  );
}
