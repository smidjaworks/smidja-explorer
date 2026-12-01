// The question "Resume now" asks first (board 61, rule 6): while the
// battery or a full-screen program holds the work, resuming now runs all
// background work past them until the run-now limit. The two holds are
// worded apart (Q4). Mounted once, beside the pill, so the pill and the
// Queue's cards share it. The only markup written here is layout.

import type { JSX } from "preact";
import { formatTime, t } from "../i18n";
import * as resume from "../resumenow";
import { Dialog } from "../ui";

/** The words of the battery's question: naming the kind pressed, or all work. */
function batteryText(ask: resume.Ask, time: string): string {
  return ask.name === "" ? t("resume.battery.textAll", { time }) : t("resume.battery.text", { name: ask.name, time });
}

/** The question while one is asked; nothing otherwise. */
export function ResumeAsk(): JSX.Element | null {
  const ask = resume.asking.value;
  if (!ask) return null;
  const time = formatTime(resume.endsAt());
  return (
    <Dialog
      title={t(`resume.${ask.hold}.title`)}
      confirm={t(`resume.${ask.hold}.confirm`)}
      cancel={t("resume.cancel")}
      onConfirm={() => void resume.confirm()}
      onCancel={resume.cancel}
    >
      {ask.hold === "battery" ? batteryText(ask, time) : t("resume.game.text", { time })}
    </Dialog>
  );
}
