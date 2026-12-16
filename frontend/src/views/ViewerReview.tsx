// What the look-only viewer opened from Review keeps of it (boards 57 and
// 181): the open group's item on the file shown, the file's tick in the
// group, which Space turns too, and the answers for the picture shown
// only: Confirm and Reject (A and R) on a suggestion or a Not sure item,
// It is … (1 and 2) on a conflict. After an answer the part says it and the
// picture stays. New names and Check again stay read only.

import type { JSX } from "preact";
import type * as api from "../api";
import { hintPartsOf } from "../commandtext";
import { t } from "../i18n";
import * as review from "../review";
import { shownNameOf } from "../tagging";
import * as vr from "../viewerreview";
import { Button, Checkbox, Chip, Heading, KeyHints, Status, type KeyHint } from "../ui";
import { entryName, entryScore } from "./reviewText";
import { SourceChips } from "./SourceChips";
import { evidenceSources } from "./sourceText";

export interface ViewerReviewProps {
  /** The file shown. */
  id: number;
}

export interface ReviewPartProps extends ViewerReviewProps {
  group: api.ReviewGroup;
  name: string;
}

export interface SaidProps {
  said: vr.Said;
}

/** "In Review: hatsune miku": the group's item on the file, the answers for this picture or what was said, its tick, and the keys. */
export function ViewerReview({ id }: ViewerReviewProps): JSX.Element | null {
  const group = vr.group.value ?? review.current();
  if (!group || !review.current()) return null;
  const name = review.groupName(group);
  const said = vr.saidOn(id);
  return (
    <section class="viewer__review" aria-label={t("viewer.inReview", { name })}>
      <Heading level={3} flush title={t("viewer.inReview", { name })} />
      {said ? <SaidPart said={said} /> : <OpenPart id={id} group={group} name={name} />}
    </section>
  );
}

/** Whether the part draws its keys for the file: an open group's item not answered yet, with answers; the panel's own keys then stay out, so each key shows once. */
export function keysShown(id: number): boolean {
  const group = vr.group.value ?? review.current();
  if (!group || !review.current()) return false;
  return vr.saidOn(id) === undefined && vr.answersOf(group) !== "none";
}

/** The item on the file, the answers for it, its tick, and the keys or the line that says the part is read only. */
function OpenPart({ id, group, name }: ReviewPartProps): JSX.Element {
  const read = review.fileReview.value;
  const entry = read?.file === id ? read.entries.find((e) => e.key === group.key) : undefined;
  const ticks = review.ticksFiles(group) && review.current()?.key === group.key;
  const how = vr.answersOf(group);
  return (
    <>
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
      <Answers id={id} group={group} name={name} />
      {ticks ? (
        <Checkbox
          checked={review.ticked.value.has(id)}
          label={t("viewer.inReview.ticked")}
          onChange={() => review.toggleTick(id)}
        />
      ) : null}
      {how === "none" ? (
        <span class="hint">{t(ticks ? "viewer.inReview.hint" : "viewer.inReview.hintPlain")}</span>
      ) : (
        <KeyHints layout="column" items={keysOf(group, name, ticks)} aria-label={t("viewer.inReview.keys")} />
      )}
    </>
  );
}

/** Confirm and Reject, or a conflict's It is … for both candidates; nothing for a group the viewer does not answer. */
function Answers({ id, group, name }: ReviewPartProps): JSX.Element | null {
  const how = vr.answersOf(group);
  if (how === "none") return null;
  if (how === "pick") {
    return (
      <div class="viewer__review-actions">
        {group.tags.slice(0, 2).map((tag, at) => {
          const label = t("review.conflict.pick", { name: shownNameOf(tag) });
          const key = (at === 0 ? hintPartsOf("review", "pickFirst") : hintPartsOf("review", "pickSecond")).join(" ");
          return (
            <Button
              key={tag}
              size="sm"
              title={t("command.title", { label, key })}
              onClick={() => void vr.pickShown(id, at)}
            >
              {label}
            </Button>
          );
        })}
      </div>
    );
  }
  const confirm = t("viewer.inReview.confirmOn", { name });
  const reject = t("viewer.inReview.rejectOn", { name });
  return (
    <div class="viewer__review-actions">
      <Button
        size="sm"
        variant="primary"
        title={t("command.title", { label: confirm, key: hintPartsOf("review", "confirm").join(" ") })}
        onClick={() => void vr.answerShown(id, "confirm")}
      >
        {t("viewer.inReview.confirm")}
      </Button>
      <Button
        size="sm"
        title={t("command.title", { label: reject, key: hintPartsOf("review", "reject").join(" ") })}
        onClick={() => void vr.answerShown(id, "reject")}
      >
        {t("viewer.inReview.reject")}
      </Button>
    </div>
  );
}

/** The keys of the part: the answers, the tick where the group ticks, the group's other pictures, and back to Review. */
function keysOf(group: api.ReviewGroup, name: string, ticks: boolean): KeyHint[] {
  const answers: KeyHint[] =
    vr.answersOf(group) === "pick"
      ? group.tags.slice(0, 2).map((tag, at) => ({
          keys: hintPartsOf("review", at === 0 ? "pickFirst" : "pickSecond"),
          text: t("review.conflict.pick", { name: shownNameOf(tag) }),
        }))
      : [
          { keys: hintPartsOf("review", "confirm"), text: t("viewer.inReview.confirmOn", { name }) },
          { keys: hintPartsOf("review", "reject"), text: t("viewer.inReview.rejectIt") },
        ];
  return [
    ...answers,
    ...(ticks ? [{ keys: hintPartsOf("review", "tick"), text: t("viewer.inReview.tick") }] : []),
    {
      keys: [...hintPartsOf("viewer", "previous"), ...hintPartsOf("viewer", "next")],
      text: t("viewer.inReview.others"),
    },
    { keys: hintPartsOf("viewer", "back"), text: t("viewer.inReview.back") },
  ];
}

/** After an answer: the name, Confirmed or Rejected, and that Ctrl+Z takes it back and Right shows the next picture. */
function SaidPart({ said }: SaidProps): JSX.Element {
  const confirmed = said.said === "confirmed";
  return (
    <>
      <div class="viewer__review-item">
        <Chip>{said.name}</Chip>
        <Status tone={confirmed ? "ok" : "idle"}>
          {t(confirmed ? "viewer.inReview.confirmed" : "viewer.inReview.rejected")}
        </Status>
      </div>
      <span class="hint">{t(confirmed ? "viewer.inReview.confirmedHint" : "viewer.inReview.rejectedHint")}</span>
    </>
  );
}
