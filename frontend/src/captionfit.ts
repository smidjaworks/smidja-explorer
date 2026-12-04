// What the tags from descriptions are scored by (board 134, ADR 0036): the
// owner's answers on the match's suggestions once there are enough, until
// then the text model's own scale, else the similarity as it is. Settings ›
// Background work says it in one line, as the sequences' rules say theirs.

import { signal } from "@preact/signals";
import * as api from "./api";
import { formatDate, formatNumber, t } from "./i18n";
import { latest } from "./latest";

/** What was read; null before, or when it could not be. */
export const calibration = signal<api.CaptionCalibration | null>(null);

const reads = latest();

/** Reads it again. */
export const read = (): Promise<void> =>
  reads.read(
    () => api.captionCalibration(),
    (c) => {
      calibration.value = c;
    },
    () => {
      calibration.value = null;
    },
  );

/** The line in words; null while no text model is in use. */
export function lineOf(c: api.CaptionCalibration): string | null {
  const wanted = { needed: formatNumber(c.needed), count: c.answers };
  switch (c.using) {
    case "answers":
      return t("captionfit.answers", { count: c.fittedOn, date: formatDate(c.fittedMs) });
    case "model":
      return t("captionfit.model", wanted);
    case "cosine":
      return t("captionfit.cosine", wanted);
  }
  return null;
}
