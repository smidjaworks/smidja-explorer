// The panel at the left: the pins (board 34), the collections and saved
// views (board 40), the missing files (board 18)
// the duplicates (board 12) and what waits for review (board 4), the folder tree under a heading
// per group of roots with the sites and batches of the library below its
// library folders (board 36), and the tags of the open folder with the way
// to the tag manager. Every heading folds, and the folds are kept.

import type { JSX } from "preact";
import type { DirNode } from "../api";
import * as dupes from "../duplicates";
import * as folds from "../folds";
import { formatNumber, t } from "../i18n";
import * as missing from "../missing";
import * as review from "../review";
import * as s from "../state";
import { duplicatesShown, openDuplicates, openReview, openTags, reviewShown } from "../tabs";
import { lookalikesShown, openLookalikes } from "../tabs";
import * as lookalikes from "../lookalikes";
import * as tagging from "../tagging";
import { SidebarRow, Status } from "../ui";
import { Collections } from "./Collections";
import { FolderTree } from "./FolderTree";
import { Pins } from "./Pins";
import { SavedViews } from "./SavedViews";
import { SidebarHeading } from "./SidebarHeading";
import { SourcesGroups } from "./Sources";
import { onTagContextMenu } from "./TagMenu";

export interface TreeGroupProps {
  heading: folds.Heading;
  title: string;
  roots: readonly DirNode[];
}

/** The pins, then the folder tree: the library folders once there are any, their sites and batches while one is open, then the standard folders and the drives. */
export function Sidebar(): JSX.Element {
  const p = s.places.value;
  return (
    <nav class="panel sidebar" aria-label={t("sidebar.label")}>
      {p ? (
        <>
          <Pins />
          <Collections />
          <SavedViews />
          <MissingRow />
          <DuplicatesRow />
          <LookalikesRow />
          <ReviewRow />
          <TreeGroup heading="library" title={t("sidebar.library")} roots={p.library ?? []} />
          <SourcesGroups />
          <TreeGroup heading="pc" title={t("sidebar.thisPc")} roots={s.roots()} />
          <TagsInView />
        </>
      ) : (
        <Status>{t("sidebar.loading")}</Status>
      )}
    </nav>
  );
}

/** The missing files of the library (board 18): a click shows them over the open folder, or the folder again. Nothing while none is missing. */
function MissingRow(): JSX.Element | null {
  const count = missing.count.value;
  const shown = missing.shown.value;
  if (count === 0 && !shown) return null;
  return (
    <section class="sidebar__group">
      <SidebarRow
        label={t("missing.label")}
        count={formatNumber(count)}
        alert={count > 0}
        current={shown}
        onClick={missing.toggle}
      />
    </section>
  );
}

/** The duplicates of the library (board 12): a click opens their tab. Nothing while there is no group; the count is no alert. */
function DuplicatesRow(): JSX.Element | null {
  const count = dupes.count.value;
  if (count === 0) return null;
  return (
    <section class="sidebar__group">
      <SidebarRow
        icon="images"
        label={t("dupes.title")}
        count={formatNumber(count)}
        current={duplicatesShown()}
        onClick={openDuplicates}
      />
    </section>
  );
}

/** The look-alike groups (board 11): a click opens their tab. Nothing while there is none, as without the model; the count is no alert. */
function LookalikesRow(): JSX.Element | null {
  const count = lookalikes.count.value;
  if (count === 0) return null;
  return (
    <section class="sidebar__group">
      <SidebarRow
        icon="layers"
        label={t("lookalikes.tab")}
        count={formatNumber(count)}
        current={lookalikesShown()}
        onClick={openLookalikes}
      />
    </section>
  );
}

/** What waits for review (board 4): a click opens its tab. Nothing while nothing waits; the count is every item, no alert. */
function ReviewRow(): JSX.Element | null {
  const count = review.counts.value.total;
  if (count === 0) return null;
  return (
    <section class="sidebar__group">
      <SidebarRow
        icon="tag"
        label={t("review.sidebar")}
        count={formatNumber(count)}
        current={reviewShown()}
        onClick={openReview}
      />
    </section>
  );
}

/** One titled tree, folded or not; nothing when it has no roots. */
function TreeGroup({ heading, title, roots }: TreeGroupProps): JSX.Element | null {
  if (roots.length === 0) return null;
  return (
    <section class="sidebar__group">
      <SidebarHeading heading={heading} title={title} />
      {folds.isFolded(heading) ? null : <FolderTree roots={roots} />}
    </section>
  );
}

export interface TagRowProps {
  tag: number;
  count: number;
}

/** One tag of the open folder: a click shows only the files with it, or all again; a right click opens its menu. */
function TagRow({ tag, count }: TagRowProps): JSX.Element | null {
  const known = tagging.tagById(tag);
  if (!known) return null;
  return (
    <SidebarRow
      label={known.name}
      icon="tag"
      count={formatNumber(count)}
      current={s.filter.value.tags.includes(tag)}
      onClick={() => s.toggleTagFilter(tag)}
      onContextMenu={onTagContextMenu(tag)}
    />
  );
}

/** The tags of the files the open folder shows, most common first, and "Manage tags" at the foot (board 32); nothing while the library has no tag. While a search is shown, the tags of its results (board 37). */
function TagsInView(): JSX.Element | null {
  const counts = tagging.inView.value;
  if (counts.length === 0 && tagging.vocabulary.value.length === 0) return null;
  const title = t(s.searched.value.search.active ? "search.tagsInResults" : "sidebar.tagsInView");
  return (
    <section class="sidebar__group" aria-label={title}>
      <SidebarHeading heading="tags" title={title} />
      {folds.isFolded("tags") ? null : (
        <>
          {counts.map((c) => (
            <TagRow key={c.tag} tag={c.tag} count={c.count} />
          ))}
          <SidebarRow label={t("tags.manage")} onClick={() => openTags()} />
        </>
      )}
    </section>
  );
}
