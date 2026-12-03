// What says the text model is missing (boards 96 and 99): pictures are
// described, but no text model turns the descriptions into vectors, so
// search by meaning through them waits. A Banner with the text model's
// one step: Download, Accept for files in place, or Make it active; none
// while its download is under way. From another tab the step is taken in
// Settings › Models, where its questions are asked.

import type { JSX } from "preact";
import { actionOf, lookOf, TEXT, textModelMissing, type RowAction } from "../modelrows";
import { run } from "../modelactions";
import * as models from "../models";
import { openModels } from "../tabs";
import { t } from "../i18n";
import { Banner } from "../ui";
import { actionText } from "./modelText";

/** The steps the hint offers; any other is the model's row's. */
const STEPS: readonly RowAction[] = ["download", "accept", "activate"];

export interface TextModelHintProps {
  /** Shown outside Settings › Models: its step opens Models first. */
  away?: boolean;
}

/** "Search by meaning through descriptions needs the text model", with its step, while descriptions are not embedded. */
export function TextModelHint({ away = false }: TextModelHintProps): JSX.Element | null {
  const m = textModelMissing(models.list());
  if (!m) return null;
  const action = actionOf(lookOf(m, TEXT), m);
  const step = action !== null && STEPS.includes(action) ? action : null;
  const take = (): void => {
    if (step === null) return;
    if (away) openModels();
    run(step, m, TEXT, t("models.folder.pick"));
  };
  return (
    <Banner
      title={t("models.text.missing.title")}
      primary
      {...(step === null ? {} : { action: actionText(step), onAction: take })}
    >
      {t("models.text.missing.body", { name: m.name })}
    </Banner>
  );
}
