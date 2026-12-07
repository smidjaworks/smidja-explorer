// "To sort out" in the sidebar (board 65): To review, Descriptions (board
// 153), Duplicates, Look-alikes, This might be a sequence (boards 124 and
// 125), Faces to name (board 151) and Missing files, each while it has a
// count, in the owner's order
// (board 123); Descriptions has no count, a way in to its tool shown while
// descriptions are in use (the model set up or a picture described): a
// drag of a row or Ctrl+Shift+Up and Down moves it, the same order as
// Settings › Sidebar's. A click opens the row's tab, the sequence row the
// Sequences tab of every suggestion; the missing files' count is an alert.
// The only markup written here is layout.

import type { JSX } from "preact";
import * as describing from "../describing";
import * as dv from "../descriptionsview";
import * as dupes from "../duplicates";
import * as fv from "../faceview";
import { formatNumber, t } from "../i18n";
import * as order from "../itemorder";
import * as lookalikes from "../lookalikes";
import * as missing from "../missing";
import * as review from "../review";
import * as seqlist from "../seqlist";
import {
  descriptionsShown,
  duplicatesShown,
  facesShown,
  lookalikesShown,
  openDescriptions,
  openDuplicates,
  openFaces,
  openLookalikes,
  openReview,
  openSequences,
  reviewShown,
  sequencesShown,
} from "../tabs";
import { ReorderList, type IconName, type ReorderItem } from "../ui";
import { SidebarSection } from "./SidebarHeading";

/** The rows of To sort out, in the default order. */
export const WORK_ROWS = ["review", "descriptions", "dupes", "lookalikes", "sequences", "faces", "missing"] as const;
export type WorkRow = (typeof WORK_ROWS)[number];

/** What each row is drawn with and opens. */
export const WORK_LOOK: Readonly<Record<WorkRow, { icon: IconName; open: () => void }>> = {
  review: { icon: "tag", open: () => void openReview() },
  descriptions: { icon: "book", open: () => openDescriptions() },
  dupes: { icon: "images", open: () => void openDuplicates() },
  lookalikes: { icon: "layers", open: () => void openLookalikes() },
  sequences: { icon: "film", open: openSequences },
  faces: { icon: "tag", open: () => openFaces() },
  missing: { icon: "file", open: () => missing.toggle() },
};

/** A row's name, in Settings › Sidebar too. */
export function workName(key: WorkRow): string {
  if (key === "review") return t("review.sidebar");
  if (key === "descriptions") return t("sidebar.descriptions");
  if (key === "dupes") return t("dupes.title");
  if (key === "lookalikes") return t("lookalikes.tab");
  if (key === "sequences") return t("sequence.sidebar");
  if (key === "faces") return t("faceview.sidebar");
  return t("missing.label");
}

/** Whether descriptions are in use: a picture described, or the description model set up (board 153). */
const describedOrInUse = (): boolean => (dv.counts.value?.described ?? 0) > 0 || describing.inUse();

/**
 * Each row's count; null for a row not drawn now, and 0 for Descriptions while it is drawn, which shows no count.
 * The missing files' row also stays while they are shown.
 */
function countOf(key: WorkRow): number | null {
  if (key === "descriptions") return describedOrInUse() ? 0 : null;
  if (key === "review") return review.counts.value.total > 0 ? review.counts.value.total : null;
  if (key === "dupes") return dupes.count.value > 0 ? dupes.count.value : null;
  if (key === "lookalikes") return lookalikes.count.value > 0 ? lookalikes.count.value : null;
  if (key === "sequences") return seqlist.count.value > 0 ? seqlist.count.value : null;
  if (key === "faces") return fv.count.value > 0 ? fv.count.value : null;
  return missing.count.value > 0 || missing.shown.value ? missing.count.value : null;
}

/** Whether a row's tab or view is the one shown. */
function isCurrent(key: WorkRow): boolean {
  if (key === "review") return reviewShown();
  if (key === "descriptions") return descriptionsShown();
  if (key === "dupes") return duplicatesShown();
  if (key === "lookalikes") return lookalikesShown();
  if (key === "sequences") return sequencesShown();
  if (key === "faces") return facesShown();
  return missing.shown.value;
}

/** A row's tooltip: the sequence row's. */
function extrasOf(key: WorkRow): Pick<ReorderItem<WorkRow>, "title"> {
  if (key === "faces") return { title: t("faceview.sidebar.title") };
  return key === "sequences" ? { title: t("sequence.sidebar.title") } : {};
}

/** Every row in the owner's order. */
export const workOrder = (): WorkRow[] => order.rowsOf("work", WORK_ROWS, { key: (k) => k, name: workName });

/** A row as the list draws it. */
const itemOf = (key: WorkRow, count: number): ReorderItem<WorkRow> => ({
  key,
  label: workName(key),
  icon: WORK_LOOK[key].icon,
  ...(key === "descriptions" ? {} : { count: formatNumber(count) }),
  alert: key === "missing" && count > 0,
  current: isCurrent(key),
  ...extrasOf(key),
});

/** "To sort out": the rows with a count, in the owner's order; nothing while none has one. */
export function ToSortOut(): JSX.Element | null {
  const all = workOrder();
  const drawn = all.filter((k) => countOf(k) !== null);
  if (drawn.length === 0) return null;
  return (
    <SidebarSection heading="work" title={t("sidebar.work")}>
      <ReorderList
        aria-label={t("sidebar.work")}
        items={drawn.map((k) => itemOf(k, countOf(k) ?? 0))}
        onMove={(key, to) => void order.moveTo("work", all, drawn, key, to)}
        onPress={(key) => WORK_LOOK[key].open()}
      />
    </SidebarSection>
  );
}
