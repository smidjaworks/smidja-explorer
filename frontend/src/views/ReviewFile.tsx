// The file under the cursor on the review screen (board 4): its picture,
// everything waiting on it, and why the group's item is there: each piece
// of evidence with where it was found and what it gives, the sum, and the
// rows that disagreed. "Confirm N suggested" confirms all its suggestions;
// "Open in the viewer" opens the look-only viewer over the group (board 57).
// Each item is followed by its sources (board 60).

import type { JSX } from "preact";
import type { ReviewEntry, ReviewGroup } from "../api";
import { formatNumber, t } from "../i18n";
import { pictureProps } from "../picture";
import * as review from "../review";
import * as answers from "../reviewAnswers";
import { lookInReview } from "../looks";
import { showMenu } from "../picturemenu";
import { pointOf } from "../ui";
import { tileAction } from "./TileFind";
import { Button, GridTile, Heading, ListRow } from "../ui";
import { entryKind, entryName, entryScore } from "./reviewText";
import { WhyRows } from "./WhyRows";
import { SourceChips } from "./SourceChips";
import { evidenceSources } from "./sourceText";

/** What waits, its kind, how sure. Every row shares them. */
const COLUMNS = "minmax(0, 1fr) var(--column-short) var(--column-count)";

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
      {r && r.file === id ? <Waiting id={r.file} entries={r.entries} group={group} /> : null}
      {id === undefined ? null : <Actions id={id} entries={r?.file === id ? r.entries : []} />}
    </section>
  );
}

export interface PictureProps {
  id: number;
}

/** The file's picture and name, with Find similar on it and in its menu (board 71). */
function Picture({ id }: PictureProps): JSX.Element {
  const row = review.rowOf(id);
  const picture = pictureProps(row);
  const onMenu = (e: MouseEvent): void => {
    e.preventDefault();
    if (row) showMenu({ at: pointOf(e), screen: "review", rows: [row], open: () => lookInReview(id) });
  };
  return (
    <div onContextMenu={onMenu}>
      <GridTile
        ratio="4 / 3"
        state={row ? "default" : "loading"}
        name={row?.name ?? ""}
        title={row?.name ?? ""}
        onDblClick={() => lookInReview(id)}
        {...(row ? tileAction(row) : {})}
        {...picture}
      />
    </div>
  );
}

export interface WaitingProps {
  /** The file they wait on. */
  id: number;
  entries: readonly ReviewEntry[];
  group: ReviewGroup;
}

/** Everything waiting on the file, and why the group's item is there. */
function Waiting({ id, entries, group }: WaitingProps): JSX.Element {
  const shown = entries.find((e) => e.key === group.key);
  return (
    <>
      <Heading level={4} title={t("review.file.on")} count={formatNumber(entries.length)} />
      <div role="table" aria-label={t("review.file.table")}>
        {entries.map((e) => (
          <div key={`${e.kind}:${e.key}`} class="review__file-item">
            <ListRow columns={COLUMNS} cells={[entryName(e), entryKind(e.kind), { text: entryScore(e), mono: true }]} />
            <SourceChips
              items={evidenceSources(e.candidates[0]?.evidence ?? [], e.candidates[0]?.tag ?? 0)}
              aria-label={t("source.of", { name: entryName(e) })}
            />
          </div>
        ))}
      </div>
      {shown ? (
        <>
          <Heading level={4} title={t("review.why", { name: entryName(shown) })} />
          <WhyRows entry={shown} file={review.rowOf(id)} />
        </>
      ) : null}
    </>
  );
}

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
      <Button size="sm" variant="quiet" onClick={() => lookInReview(id)}>
        {t("review.file.open")}
      </Button>
    </div>
  );
}
