// The question "Resume now" and "Run now" ask first (board 61, rule 6):
// while the battery or a full-screen program holds the work, saying yes
// runs all background work past them until the run-now limit; "Resume now"
// leaves the models their other holds, "Run now" lifts them too. The two
// holds are worded apart (Q4). "Describe now" asks it too, for the
// pictures picked only (board 83, Q4). Mounted once, beside the pill, so the pill
// and the Queue's cards share it. The only markup written here is layout.

import type { JSX } from "preact";
import { formatTime, t, type MessageKey } from "../i18n";
import * as resume from "../resumenow";
import { Dialog } from "../ui";

/** The title and the answer of a question, by its action and hold; each key written in full. */
const words = {
  resume: {
    battery: { title: "resume.battery.title", confirm: "resume.battery.confirm" },
    game: { title: "resume.game.title", confirm: "resume.game.confirm" },
  },
  run: {
    battery: { title: "runNow.battery.title", confirm: "runNow.battery.confirm" },
    game: { title: "runNow.game.title", confirm: "runNow.game.confirm" },
  },
  describe: {
    battery: { title: "describeNow.battery.title", confirm: "describeNow.battery.confirm" },
    game: { title: "describeNow.game.title", confirm: "describeNow.game.confirm" },
  },
} as const satisfies Record<resume.Action, Record<resume.Ask["hold"], { title: MessageKey; confirm: MessageKey }>>;

/** The words of the question: naming the kind pressed, or all work, for its action and hold. */
function askText(ask: resume.Ask, time: string): string {
  if (ask.action === "describe") {
    const count = ask.files.length;
    return ask.hold === "game" ? t("describeNow.game.text", { count }) : t("describeNow.battery.text", { count });
  }
  if (ask.action === "run")
    return ask.hold === "game" ? t("runNow.game.text", { time }) : t("runNow.battery.text", { time });
  if (ask.hold === "game") return t("resume.game.text", { time });
  return ask.name === "" ? t("resume.battery.textAll", { time }) : t("resume.battery.text", { name: ask.name, time });
}

/** The question while one is asked; nothing otherwise. */
export function ResumeAsk(): JSX.Element | null {
  const ask = resume.asking.value;
  if (!ask) return null;
  const w = words[ask.action][ask.hold];
  return (
    <Dialog
      title={t(w.title)}
      confirm={t(w.confirm)}
      cancel={t("resume.cancel")}
      onConfirm={() => void resume.confirm()}
      onCancel={resume.cancel}
    >
      {askText(ask, formatTime(resume.endsAt()))}
    </Dialog>
  );
}
