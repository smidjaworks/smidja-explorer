// The review screen (design board 4, ADR 0045 §7): a tab of its own, like
// the duplicates. The bar with the kinds and their counts; the groups at the
// left (ReviewGroups.tsx); the group chosen with its files in the middle
// (ReviewGroup.tsx); the file under the cursor at the right (ReviewFile.tsx).
// Escape closes it; the keys of the key hints act on the group. The only
// markup written here is layout.

import type { JSX } from "preact";
import { enabled, handle, run } from "../commands";
import { REVIEW_KINDS, type FileRow, type ReviewKind } from "../api";
import { findSimilarOf } from "../findsimilar";
import { t } from "../i18n";
import { wantFind } from "../listfind";
import { commandFor } from "../keymap";
import * as models from "../models";
import * as review from "../review";
import * as answers from "../reviewAnswers";
import { lookInReview } from "../looks";
import { closeReview, openModels, reviewShown } from "../tabs";
import { Banner, Chip, Heading, SegmentedControl, type SegmentOption } from "../ui";
import { NsfwHidden } from "./NsfwHidden";
import { Problem } from "./Problem";
import { ToolFailed, ToolState, ToolTab } from "./ToolTab";
import { ReviewFile } from "./ReviewFile";
import { ReviewGroup } from "./ReviewGroup";
import { ReviewGroups } from "./ReviewGroups";
import { noTaggingModel } from "./reviewText";
import { toolKeys, unpickOrClose } from "./takesKeys";
import { learnMoreOf } from "./LearnMore";

/** The file under the cursor, when it is read. */
function cursorRow(): FileRow | undefined {
  const id = review.cursorFile();
  return id === undefined ? undefined : review.rowOf(id);
}

/** What each key of the key hints does. Shift+S (board 71): find similar on the file under the cursor alone; the ticks answer a tag and are no selection. */
handle("review", {
  tick: review.tickCursor,
  confirm: () => void answers.keyTicked("confirm"),
  reject: () => void answers.keyTicked("reject"),
  nextGroup: () => void review.step(1),
  previousGroup: () => void review.step(-1),
  open: () => {
    const id = review.cursorFile();
    if (id !== undefined) lookInReview(id);
  },
  similar: {
    run: () => {
      const row = cursorRow();
      if (row) void findSimilarOf([row]);
    },
    enabled: () => cursorRow() !== undefined,
  },
  find: wantFind,
  pickFirst: () => void answers.pickNth(0),
  pickSecond: () => void answers.pickNth(1),
});

/** Space and Enter on a button are the button's. */
const isButton = (target: EventTarget | null): boolean => target instanceof HTMLButtonElement;

/** Escape goes back; Shift+S finds similar; the keys of the key hints act, and Ctrl+ and Ctrl- step the size of the tiles, unless a question is open or the key is a field's or a button's. */
const onKey = toolKeys({ close: unpickOrClose(review.unpickNames, closeReview), tiles: true, act: onHintKey });

/** A key of the key hints, or Shift+S, which is left alone with no file under the cursor. */
function onHintKey(event: KeyboardEvent): void {
  const command = commandFor("review", event);
  if (command === undefined || ((command === "tick" || command === "open") && isButton(event.target))) return;
  if (command === "similar" && !enabled("review", "similar")) return;
  event.preventDefault();
  run("review", command);
}

/** The review over the browser while its tab is shown, or nothing. */
export function Review(): JSX.Element | null {
  return reviewShown() ? <OpenReview /> : null;
}

/** The open screen. It takes the keyboard while it is open and gives it back after. */
function OpenReview(): JSX.Element {
  return (
    <ToolTab name="review" onKey={onKey}>
      <NoTagger />
      <Bar />
      <Problem />
      <Failed />
      <Body />
    </ToolTab>
  );
}

/** A kind with how many wait, for the choice of kinds. */
function kindOption(kind: ReviewKind): SegmentOption<ReviewKind> {
  const count = review.countOf(kind);
  if (kind === "suggested") return { value: kind, label: t("review.kind.suggested", { count }) };
  if (kind === "unsure") return { value: kind, label: t("review.kind.unsure", { count }) };
  if (kind === "conflict") return { value: kind, label: t("review.kind.conflict", { count }) };
  if (kind === "recheck") return { value: kind, label: t("review.kind.recheck", { count }) };
  return { value: kind, label: t("review.kind.unresolved", { count }) };
}

/** While no tagging model is in use, a quiet line that says why only the files' own data suggests tags, Open Models its button (board 171); none while the models are not read. */
function NoTagger(): JSX.Element | null {
  const st = models.state.value;
  if (!st || !noTaggingModel(st) || review.counts.value.total === 0) return null;
  return (
    <Banner tone="info" action={t("review.openModels")} onAction={openModels}>
      {t("review.noTagger")}
    </Banner>
  );
}

/** The title with how many wait (what it is about as its tooltip), and the kinds with their counts. */
function Bar(): JSX.Element {
  return (
    <div class="panel tool__bar">
      <span title={t("review.about", { count: review.counts.value.files })}>
        <Heading title={t("review.title")} count={t("review.waitingCount", { count: review.counts.value.total })} />
      </span>
      <span class="dupes__push">
        <SegmentedControl
          options={REVIEW_KINDS.map(kindOption)}
          value={review.kind.value}
          aria-label={t("review.kinds")}
          onChange={(k) => void review.setKind(k)}
        />
      </span>
      {review.fromSites.value ? (
        <Chip variant="filter" removeLabel={t("review.fromSites.off")} onRemove={() => void review.setFromSites(false)}>
          {t("review.fromSites")}
        </Chip>
      ) : null}
    </div>
  );
}

/** A read of the groups that failed, with Try again: in place of the list while none was read, above it after. */
function Failed(): JSX.Element | null {
  const failed = review.loadFailed.value;
  if (!failed) return null;
  return <ToolFailed title={t("review.failed")} error={failed} onRetry={() => void review.load()} />;
}

/** While the groups are read, when none waits, or the three panes. */
function Body(): JSX.Element | null {
  const list = review.groups.value;
  if (list === null) return review.loadFailed.value ? null : <ToolState title={t("review.reading")} />;
  const group = review.current();
  if (!group && review.narrowed()) {
    return (
      <div class="tool__body">
        <ReviewGroups groups={list} chosen="" />
      </div>
    );
  }
  if (!group) return <Nothing />;
  return (
    <div class="tool__body">
      <ReviewGroups groups={list} chosen={group.key} />
      <ReviewGroup key={group.key} group={group} />
      <ReviewFile group={group} />
    </div>
  );
}

/** Nothing to review at all, or nothing of the kind shown; with no tagging model chosen, why so little comes and Open Models (board 162), else Learn more (board 138). */
function Nothing(): JSX.Element {
  const all = review.counts.value.total === 0;
  const noModel = all && noTaggingModel(models.state.value);
  const open = noModel ? { action: t("review.openModels"), onAction: openModels } : learnMoreOf("review");
  return (
    <ToolState state="empty" icon="tag" title={all ? t("review.none") : t("review.none.kind")} {...open}>
      <NsfwHidden />
      {all ? t(noModel ? "review.noneBody.noModel" : "review.noneBody") : null}
    </ToolState>
  );
}
