// The panel at the left (board 65): a section per group, each a level 3
// Disclosure with its rows indented under its heading and space, not lines,
// between them. The pins (board 34), the collections and saved views (board
// 40), "To sort out": what waits for review (board 4), the duplicates (board
// 12), the look-alikes (board 11), the open folder's suggested sequences
// (board 124) and the missing files (board 18); the
// folder tree under a heading per group of roots, the library folders'
// ending with Descriptions (board 96), with the sites and batches of the
// library below them (board 36), the Medium section
// (board 58), and the tags of the open folder with the way to the tag
// manager. Every heading folds, and the folds are kept; the sections come
// in the owner's order, without those hidden, and each heading has a menu
// that moves or hides its section (board 103).

import type { ComponentChildren, JSX } from "preact";
import type { DirNode, SequenceBrief } from "../api";
import * as dupes from "../duplicates";
import { formatNumber, t } from "../i18n";
import * as missing from "../missing";
import * as review from "../review";
import * as s from "../state";
import * as describing from "../describing";
import * as dv from "../descriptionsview";
import { descriptionsShown, duplicatesShown, openDescriptions, openDuplicates, openReview, reviewShown } from "../tabs";
import { lookalikesShown, openLookalikes } from "../tabs";
import * as lookalikes from "../lookalikes";
import * as seq from "../sequences";
import * as v from "../viewer";
import { SidebarRow, Status } from "../ui";
import type * as folds from "../folds";
import { Collections } from "./Collections";
import { FolderTree } from "./FolderTree";
import { LibraryMenu } from "./LibraryMenu";
import { Pins } from "./Pins";
import { SavedViews } from "./SavedViews";
import { SidebarSection } from "./SidebarHeading";
import { SidebarMedium } from "./SidebarMedium";
import { BatchesGroup, SitesGroup } from "./Sources";
import { SidebarHeadingMenu } from "./SidebarSectionMenu";
import * as order from "../sidebarorder";
import { TagsInView } from "./SidebarTags";

export interface TreeGroupProps {
  heading: folds.Heading;
  title: string;
  roots: readonly DirNode[];
  /** One control at the heading's end: Library folders' menu (board 90). */
  end?: ComponentChildren;
  /** Rows under the tree: Library folders' Descriptions. */
  children?: ComponentChildren;
}

/** The library folders, once there are any, ending with Descriptions. */
function LibraryGroup(): JSX.Element | null {
  const roots = s.places.value?.library ?? [];
  return (
    <TreeGroup heading="library" title={t("sidebar.library")} roots={roots} end={<LibraryMenu />}>
      <DescriptionsRow />
    </TreeGroup>
  );
}

/**
 * Descriptions (board 96, D2): opens its tab and is current while it is
 * shown; the count is the pictures described. Shown once one is described
 * or a description model is in use.
 */
function DescriptionsRow(): JSX.Element | null {
  const described = dv.counts.value?.described ?? 0;
  if (described <= 0 && !describing.inUse()) return null;
  return (
    <SidebarRow
      icon="book"
      label={t("sidebar.descriptions")}
      {...(described > 0 ? { count: formatNumber(described) } : {})}
      current={descriptionsShown()}
      onClick={() => openDescriptions()}
    />
  );
}

/** The standard folders and the drives. */
const PcGroup = (): JSX.Element | null => <TreeGroup heading="pc" title={t("sidebar.thisPc")} roots={s.roots()} />;

/** Each section of the sidebar, by its name. */
const SECTION_DRAW: Readonly<Record<order.Section, () => JSX.Element | null>> = {
  pins: Pins,
  collections: Collections,
  views: SavedViews,
  work: ToSortOut,
  library: LibraryGroup,
  medium: SidebarMedium,
  sites: SitesGroup,
  batches: BatchesGroup,
  pc: PcGroup,
  tags: TagsInView,
};

/** The sections in the owner's order (board 103), those hidden left out, and the menu of a heading. */
export function Sidebar(): JSX.Element {
  return (
    <nav class="panel sidebar" aria-label={t("sidebar.label")}>
      {s.places.value ? (
        <>
          {order.shown().map((key) => {
            const Draw = SECTION_DRAW[key];
            return <Draw key={key} />;
          })}
          <SidebarHeadingMenu />
        </>
      ) : (
        <Status>{t("sidebar.loading")}</Status>
      )}
    </nav>
  );
}

/** The counts of "To sort out", each row shown while it has one. */
interface WorkCounts {
  review: number;
  dupes: number;
  lookalikes: number;
  /** The open folder's suggested sequences. */
  sequences: number;
  /** null while none is missing and they are not shown. */
  missing: number | null;
}

/** What "To sort out" counts now; the missing files' row also stays while they are shown. */
function workCounts(): WorkCounts {
  return {
    review: review.counts.value.total,
    dupes: dupes.count.value,
    lookalikes: lookalikes.count.value,
    sequences: seq.suggestedHere.value.length,
    missing: missing.count.value > 0 || missing.shown.value ? missing.count.value : null,
  };
}

/** Whether "To sort out" has nothing to show. */
const nothingToSort = (n: WorkCounts): boolean =>
  n.review <= 0 && n.dupes <= 0 && n.lookalikes <= 0 && n.sequences <= 0 && n.missing === null;

/** "To sort out" (boards 65 and 124): To review, Duplicates, Look-alikes, This might be a sequence and Missing files, in that order; nothing while none has a count. */
function ToSortOut(): JSX.Element | null {
  const n = workCounts();
  if (nothingToSort(n)) return null;
  return (
    <SidebarSection heading="work" title={t("sidebar.work")}>
      {n.review > 0 ? <ReviewRow count={n.review} /> : null}
      {n.dupes > 0 ? <DuplicatesRow count={n.dupes} /> : null}
      {n.lookalikes > 0 ? <LookalikesRow count={n.lookalikes} /> : null}
      {n.sequences > 0 ? <SequenceRows /> : null}
      {n.missing === null ? null : <MissingRow count={n.missing} />}
    </SidebarSection>
  );
}

export interface SequenceRowProps {
  brief: SequenceBrief;
}

/** Whether the viewer walks this sequence alone. */
const filmed = (id: number): boolean => v.filming() && seq.film.value?.id === id;

/** One suggestion of the open folder, under the row: a click opens it as a film. */
function SequenceRow({ brief }: SequenceRowProps): JSX.Element {
  return (
    <SidebarRow
      label={brief.name}
      count={formatNumber(brief.steps)}
      level={1}
      title={t("sequence.sidebar.one", { name: brief.name, count: brief.steps })}
      current={filmed(brief.id)}
      onClick={() => void v.openFilm(brief.id)}
    />
  );
}

/** "This might be a sequence" (board 124): the open folder's suggestions; the row opens the first, and with two or more each has a row under it. */
function SequenceRows(): JSX.Element | null {
  const here = seq.suggestedHere.value;
  const first = here[0];
  if (!first) return null;
  return (
    <>
      <SidebarRow
        icon="film"
        label={t("sequence.sidebar")}
        count={formatNumber(here.length)}
        title={t("sequence.sidebar.title")}
        current={here.length === 1 && filmed(first.id)}
        onClick={() => void v.openFilm(first.id)}
      />
      {here.length > 1 ? here.map((b) => <SequenceRow key={b.id} brief={b} />) : null}
    </>
  );
}

export interface WorkRowProps {
  count: number;
}

/** What waits for review (board 4): a click opens its tab; the count is every item, no alert. */
function ReviewRow({ count }: WorkRowProps): JSX.Element {
  return (
    <SidebarRow
      icon="tag"
      label={t("review.sidebar")}
      count={formatNumber(count)}
      current={reviewShown()}
      onClick={openReview}
    />
  );
}

/** The duplicates of the library (board 12): a click opens their tab; the count is no alert. */
function DuplicatesRow({ count }: WorkRowProps): JSX.Element {
  return (
    <SidebarRow
      icon="images"
      label={t("dupes.title")}
      count={formatNumber(count)}
      current={duplicatesShown()}
      onClick={openDuplicates}
    />
  );
}

/** The look-alike groups (board 11): a click opens their tab; the count is no alert. */
function LookalikesRow({ count }: WorkRowProps): JSX.Element {
  return (
    <SidebarRow
      icon="layers"
      label={t("lookalikes.tab")}
      count={formatNumber(count)}
      current={lookalikesShown()}
      onClick={openLookalikes}
    />
  );
}

/** The missing files of the library (board 18): a click shows them over the open folder, or the folder again; the count is an alert. */
function MissingRow({ count }: WorkRowProps): JSX.Element {
  return (
    <SidebarRow
      icon="file"
      label={t("missing.label")}
      count={formatNumber(count)}
      alert={count > 0}
      current={missing.shown.value}
      onClick={missing.toggle}
    />
  );
}

/** One titled tree and the rows under it, folded or not; nothing when it has no roots. */
function TreeGroup({ heading, title, roots, end, children }: TreeGroupProps): JSX.Element | null {
  if (roots.length === 0) return null;
  return (
    <SidebarSection heading={heading} title={title} end={end}>
      <FolderTree roots={roots} />
      {children}
    </SidebarSection>
  );
}
