// The tag manager's rarely used sections (board 243): How it is scored, How
// it is suggested, Series and Recognise by face, each a Disclosure closed at
// first with one line saying what it holds, its fold kept with the viewer's
// panel folds (metadata.ts). The only markup written here is layout.

import type { ComponentChildren, JSX } from "preact";
import type * as api from "../api";
import { formatList, formatPercent, t } from "../i18n";
import * as meta from "../metadata";
import { nameOf } from "../modelnames";
import * as tf from "../tagfaces";
import * as tm from "../tagmanager";
import type * as scoring from "../tagscoring";
import { Disclosure } from "../ui";

/** A rarely used section of the tag panel. */
export type TagFoldPart = "tagScoring" | "tagSuggested" | "tagSeries" | "tagFaces";

export interface TagFoldProps {
  part: TagFoldPart;
  title: string;
  /** The one line shown while it is closed. */
  summary: string;
  children: ComponentChildren;
}

/** A rarely used section: closed at first, its line at the right while closed, its fold kept between starts. */
export function TagFold({ part, title, summary, children }: TagFoldProps): JSX.Element {
  return (
    <Disclosure
      title={title}
      summary={summary}
      open={meta.panel.value[part]}
      onToggle={(open) => meta.setOpen(part, open)}
    >
      <div class="tagman__fold">{children}</div>
    </Disclosure>
  );
}

/** How it is scored in a line: from how many examples and from what score it suggests, from its description, or not yet. */
export function scoringSummary(sc: scoring.Scored): string {
  if (sc.how === "description") return t("tagman.scoring.summary.description", { need: sc.needed });
  if (sc.how === "trained") return t("tagman.scoring.summary.trained");
  if (sc.how === "none") return t("tagman.scoring.summary.none", { have: sc.examples, need: sc.needed });
  const at = sc.rule?.suggestsAt ?? 0;
  return at > 0
    ? t("tagman.scoring.summary.examplesFrom", { count: sc.examples, score: formatPercent(at) })
    : t("tagman.scoring.summary.examples", { count: sc.examples });
}

/** How it is suggested in a line: which model reads the descriptions, or that none does. */
export function suggestedSummary(how: api.TagSuggestedBy): string {
  if (how.model === "") return t("tagman.how.summary.noModel");
  return t(how.read ? "tagman.how.summary.read" : "tagman.how.reading", { model: nameOf(how.model) });
}

/** A character's series in a line: their names, or No series. */
export function seriesSummary(tag: api.Tag): string {
  const names = (tag.series ?? []).map((id) => tm.tagById(id)?.name ?? "").filter((n) => n !== "");
  return names.length > 0 ? formatList(names) : t("tagman.series.none");
}

/** Recognise by face in a line: on, waiting for a model, off, or that it is for a person. */
export function faceSummary(tag: api.Tag, stand: tf.Stand | null): string {
  if (stand === null) return t("tagman.face.summary.forPerson");
  if (!tag.byFace) return t("tagman.face.summary.off");
  return stand === "models" || stand === "imageModel" ? t("tagman.face.summary.waiting") : t("tagman.face.summary.on");
}
