// The question "Suggest tags" asks over SuggestAskOver files with checks to
// make (board 91, 1): the count, the pictures the description model looks
// at and about how long. Mounted once beside the pill.

import type { JSX } from "preact";
import { t } from "../i18n";
import * as suggesting from "../suggesting";
import { Dialog } from "../ui";
import { aboutText } from "./workText";

/** The question, while one is asked. */
export function SuggestAsk(): JSX.Element | null {
  const ask = suggesting.asking.value;
  if (!ask) return null;
  return (
    <Dialog
      title={t("suggest.ask.title", { count: ask.plan.files })}
      confirm={t("suggest.ask.confirm")}
      cancel={t("suggest.ask.cancel")}
      onConfirm={() => void suggesting.confirm()}
      onCancel={suggesting.cancel}
    >
      <p>{t("suggest.ask.checks", { count: ask.plan.checks, time: aboutText(ask.plan.seconds) })}</p>
      <p class="hint">{t("suggest.ask.note")}</p>
    </Dialog>
  );
}
