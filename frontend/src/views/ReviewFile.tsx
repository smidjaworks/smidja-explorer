// The file under the cursor on the review screen (board 4): its picture,
// everything waiting on it, and why the group's item is there: each piece
// of evidence with where it was found and what it gives, the sum, and the
// rows that disagreed. "Confirm N suggested" confirms all its suggestions;
// "Open in the viewer" opens its folder in a new tab with the viewer on it.

import type { JSX } from "preact";
import type { Candidate, ReviewEntry, ReviewGroup } from "../api";
import { formatNumber, formatPercent, t } from "../i18n";
import { failedPictures, pictureFailed, pictureUrl } from "../picture";
import * as review from "../review";
import * as answers from "../reviewAnswers";
import { showFile } from "../tabs";
import { Button, GridTile, GroupHeader, ListRow, PropertyList, type PropertyItem } from "../ui";
import { entryKind, entryName, evidenceLabel, foundFrom, tagName } from "./reviewText";

/** What waits, its kind, how sure. Every row shares them. */
const COLUMNS = "minmax(0, 1fr) 72px 44px";

export interface ReviewFileProps {
  /** The group shown: its item on the file is the one explained. */
  group: ReviewGroup;
}

/** The file under the cursor, or an empty pane while there is none. */
export function ReviewFile({ group }: ReviewFileProps): JSX.Element {
  const id = review.cursorFile();
  const r = review.fileReview.value;
  return (
    <section class="panel review__file">
      {id === undefined ? null : <Picture id={id} />}
      {r && r.file === id ? <Waiting entries={r.entries} group={group} /> : null}
      {id === undefined ? null : <Actions id={id} entries={r?.file === id ? r.entries : []} />}
    </section>
  );
}

export interface PictureProps {
  id: number;
}

/** The file's picture and name. */
function Picture({ id }: PictureProps): JSX.Element {
  const row = review.rows.value.get(id);
  const src = row ? pictureUrl(row, failedPictures.value) : undefined;
  return (
    <GridTile
      ratio="4 / 3"
      state={row ? "default" : "loading"}
      name={row?.name ?? ""}
      title={row?.name ?? ""}
      {...(src === undefined ? {} : { src, onPictureError: () => pictureFailed(src) })}
    />
  );
}

export interface WaitingProps {
  entries: readonly ReviewEntry[];
  group: ReviewGroup;
}

/** Everything waiting on the file, and why the group's item is there. */
function Waiting({ entries, group }: WaitingProps): JSX.Element {
  const shown = entries.find((e) => e.key === group.key);
  return (
    <>
      <GroupHeader name={t("review.file.on")} count={formatNumber(entries.length)} />
      <div role="table" aria-label={t("review.file.table")}>
        {entries.map((e) => (
          <ListRow
            key={`${e.kind}:${e.key}`}
            columns={COLUMNS}
            cells={[entryName(e), entryKind(e.kind), { text: formatPercent(e.score), mono: true }]}
          />
        ))}
      </div>
      {shown ? (
        <>
          <GroupHeader name={t("review.why", { name: entryName(shown) })} />
          <PropertyList items={why(shown)} />
        </>
      ) : null}
    </>
  );
}

/** Why an item is on the file: the evidence of its candidate, the sum, and those that disagreed; for a conflict, each candidate. */
function why(e: ReviewEntry): PropertyItem[] {
  if (e.kind === "conflict") return e.candidates.map(candidateRow);
  const c = e.candidates[0];
  if (!c) return [];
  const pieces = c.evidence.map((p) => ({
    label: evidenceLabel(p),
    value: t("review.why.value", { text: p.text, score: formatPercent(p.score) }),
  }));
  const sum = {
    label: t("review.why.together"),
    value: t("review.why.sum", { score: formatPercent(e.score), count: c.evidence.length }),
  };
  const against = e.disagreed.map((d) => ({
    label: t("review.why.disagreed"),
    value: t("review.why.value", { text: tagName(d.tag), score: formatPercent(d.score) }),
  }));
  return [...pieces, sum, ...against];
}

/** A candidate of a conflict: its tag, where it was found and how sure. */
const candidateRow = (c: Candidate): PropertyItem => ({
  label: tagName(c.tag),
  value: t("review.why.value", { text: foundFrom(c), score: formatPercent(c.score) }),
});

export interface ActionsProps {
  id: number;
  entries: readonly ReviewEntry[];
}

/** Confirm every suggestion on the file, and open it in the viewer. */
function Actions({ id, entries }: ActionsProps): JSX.Element {
  const count = entries.filter((e) => e.kind === "suggested").length;
  return (
    <div class="review__actions review__file-actions">
      {count > 0 ? (
        <Button size="sm" variant="primary" onClick={() => void answers.confirmFile()}>
          {t("review.file.confirm", { count })}
        </Button>
      ) : null}
      <Button size="sm" variant="quiet" onClick={() => void showFile(id)}>
        {t("review.file.open")}
      </Button>
    </div>
  );
}
