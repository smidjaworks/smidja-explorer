// The review screen (design board 4, ADR 0045 §7): a tab of its own, like
// the duplicates. The bar with the kinds and their counts; the groups at the
// left (ReviewGroups.tsx); the group chosen with its files in the middle
// (ReviewGroup.tsx); the file under the cursor at the right (ReviewFile.tsx).
// Escape closes it; the keys of the key hints act on the group. The only
// markup written here is layout.

import type { JSX } from "preact";
import { REVIEW_KINDS, type ReviewKind } from "../api";
import { t } from "../i18n";
import { isTyping, reviewCommandFor, type ReviewCommand } from "../keymap";
import * as review from "../review";
import * as answers from "../reviewAnswers";
import { closeReview, reviewShown, showFile } from "../tabs";
import { Chip, Dialog, EmptyState, SegmentedControl, Status, type SegmentOption } from "../ui";
import { Problem } from "./Problem";
import { ReviewFile } from "./ReviewFile";
import { ReviewGroup } from "./ReviewGroup";
import { ReviewGroups } from "./ReviewGroups";
import { escapeCloses, questionOpen, useTakesKeys } from "./takesKeys";

/** What each key of the key hints does. */
const commands: Readonly<Record<ReviewCommand, () => void>> = {
  tick: review.tickCursor,
  confirm: () => void answers.onTicked("confirm"),
  reject: () => void answers.onTicked("reject"),
  nextGroup: () => void review.step(1),
  previousGroup: () => void review.step(-1),
  open: () => {
    const id = review.cursorFile();
    if (id !== undefined) void showFile(id);
  },
};

const escape = escapeCloses(closeReview);

/** Space and Enter on a button are the button's. */
const isButton = (target: EventTarget | null): boolean => target instanceof HTMLButtonElement;

/** Escape goes back; the keys of the key hints act, unless a question is open or the key is a field's or a button's. */
function onKey(event: KeyboardEvent): void {
  escape(event);
  if (event.defaultPrevented || questionOpen() || isTyping(event.target)) return;
  const command = reviewCommandFor(event);
  if (command === undefined || ((command === "tick" || command === "open") && isButton(event.target))) return;
  event.preventDefault();
  commands[command]();
}

/** The review over the browser while its tab is shown, or nothing. */
export function Review(): JSX.Element | null {
  return reviewShown() ? <OpenReview /> : null;
}

/** The open screen. It takes the keyboard while it is open and gives it back after. */
function OpenReview(): JSX.Element {
  const root = useTakesKeys(onKey);
  return (
    <div class="tagman review" ref={root} tabIndex={-1}>
      <Bar />
      <Problem />
      <Body />
      <AskDialog />
    </div>
  );
}

/** A kind with how many wait, for the choice of kinds. */
function kindOption(kind: ReviewKind): SegmentOption<ReviewKind> {
  const count = review.countOf(kind);
  if (kind === "suggested") return { value: kind, label: t("review.kind.suggested", { count }) };
  if (kind === "unsure") return { value: kind, label: t("review.kind.unsure", { count }) };
  if (kind === "conflict") return { value: kind, label: t("review.kind.conflict", { count }) };
  return { value: kind, label: t("review.kind.unresolved", { count }) };
}

/** The title, what it is about, and the kinds with their counts. */
function Bar(): JSX.Element {
  return (
    <div class="panel tagman__bar review__bar">
      <span class="tagman__title">{t("review.title")}</span>
      <span class="hint">{t("review.about", { count: review.counts.value.files })}</span>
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

/** While the groups are read, when none waits, or the three panes. */
function Body(): JSX.Element {
  const list = review.groups.value;
  if (list === null) {
    return (
      <div class="panel dupes__state">
        <Status>{t("review.reading")}</Status>
      </div>
    );
  }
  const group = review.current();
  if (!group) return <Nothing />;
  return (
    <div class="tagman__body review__body">
      <ReviewGroups groups={list} chosen={group.key} />
      <ReviewGroup key={group.key} group={group} />
      <ReviewFile group={group} />
    </div>
  );
}

/** Nothing to review at all, or nothing of the kind shown. */
function Nothing(): JSX.Element {
  const all = review.counts.value.total === 0;
  return (
    <div class="panel dupes__state">
      <EmptyState plain icon="tag" title={all ? t("review.none") : t("review.none.kind")}>
        {all ? t("review.noneBody") : null}
      </EmptyState>
    </div>
  );
}

/** The words of the question for an answer of many files. */
function asked(a: answers.Answer): { title: string; confirm: string; body: string } {
  const v = { name: a.name, count: a.files.length };
  if (a.act === "confirm") {
    return {
      title: t("review.ask.confirm.title", v),
      confirm: t("review.ask.confirm.button", v),
      body: t("review.ask.confirm.body"),
    };
  }
  if (a.act === "reject") {
    return {
      title: t("review.ask.reject.title", v),
      confirm: t("review.ask.reject.button", v),
      body: t("review.ask.reject.body"),
    };
  }
  return {
    title: t("review.ask.pick.title", v),
    confirm: t("review.ask.pick.button", v),
    body: t("review.ask.pick.body"),
  };
}

/** The question before an answer of more than 100 files; Cancel comes first. Nothing while none is asked. */
function AskDialog(): JSX.Element | null {
  const a = answers.asking.value;
  if (!a) return null;
  const words = asked(a);
  return (
    <Dialog
      title={words.title}
      cancel={t("review.ask.cancel")}
      confirm={words.confirm}
      onCancel={answers.cancel}
      onConfirm={() => void answers.confirmAsked()}
    >
      {words.body}
    </Dialog>
  );
}
