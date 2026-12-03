// What the look-only viewer opened from Review keeps of it (board 57): the
// open group's item on the file shown, read only, and the file's tick in
// the group, which Space turns too. Confirm and Reject stay in Review.

import type { JSX } from "preact";
import { t } from "../i18n";
import * as review from "../review";
import { Checkbox, Chip, Heading } from "../ui";
import { entryName, entryScore } from "./reviewText";
import { SourceChips } from "./SourceChips";
import { evidenceSources } from "./sourceText";

export interface ViewerReviewProps {
  /** The file shown. */
  id: number;
}

/** "In Review: hatsune miku": the group's item on the file, its tick, and that the answers stay in Review. */
export function ViewerReview({ id }: ViewerReviewProps): JSX.Element | null {
  const group = review.current();
  if (!group) return null;
  const name = review.groupName(group);
  const read = review.fileReview.value;
  const entry = read?.file === id ? read.entries.find((e) => e.key === group.key) : undefined;
  const ticks = review.ticksFiles(group);
  return (
    <section class="viewer__review" aria-label={t("viewer.inReview", { name })}>
      <Heading level={3} flush title={t("viewer.inReview", { name })} />
      {entry ? (
        <div class="viewer__review-item">
          <Chip variant="suggested" confidence={entryScore(entry)}>
            {entryName(entry)}
          </Chip>
          <SourceChips
            items={evidenceSources(entry.candidates[0]?.evidence ?? [], entry.candidates[0]?.tag ?? 0)}
            aria-label={t("source.of", { name: entryName(entry) })}
          />
        </div>
      ) : null}
      {ticks ? (
        <Checkbox
          checked={review.ticked.value.has(id)}
          label={t("viewer.inReview.ticked")}
          onChange={() => review.toggleTick(id)}
        />
      ) : null}
      <span class="hint">{t(ticks ? "viewer.inReview.hint" : "viewer.inReview.hintPlain")}</span>
    </section>
  );
}
