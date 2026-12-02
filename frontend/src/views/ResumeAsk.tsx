// The question "Resume now" and "Run now" ask first (board 61, rule 6):
// while the battery or a full-screen program holds the work, saying yes
// runs all background work past them until the run-now limit; "Resume now"
// leaves the models their other holds, "Run now" lifts them too. The two
// holds are worded apart (Q4). Mounted once, beside the pill, so the pill
// and the Queue's cards share it. The only markup written here is layout.

import type { JSX } from "preact";
import { formatTime, t } from "../i18n";
import * as resume from "../resumenow";
import { Dialog } from "../ui";

/** The words of the question: naming the kind pressed, or all work, for its action and hold. */
function askText(ask: resume.Ask, time: string): string {
  if (ask.action === "run") return t(`runNow.${ask.hold}.text`, { time });
  if (ask.hold === "game") return t("resume.game.text", { time });
  return ask.name === "" ? t("resume.battery.textAll", { time }) : t("resume.battery.text", { name: ask.name, time });
}

/** The question while one is asked; nothing otherwise. */
export function ResumeAsk(): JSX.Element | null {
  const ask = resume.asking.value;
  if (!ask) return null;
  const key = ask.action === "run" ? "runNow" : "resume";
  return (
    <Dialog
      title={t(`${key}.${ask.hold}.title`)}
      confirm={t(`${key}.${ask.hold}.confirm`)}
      cancel={t("resume.cancel")}
      onConfirm={() => void resume.confirm()}
      onCancel={resume.cancel}
    >
      {askText(ask, formatTime(resume.endsAt()))}
    </Dialog>
  );
}
