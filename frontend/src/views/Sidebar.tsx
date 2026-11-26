// The panel at the left: the pins (board 34), the folder tree under a heading
// per group of roots with the sites and batches of the library below its
// library folders (board 36), and the tags of the open folder with the way
// to the tag manager. Every heading folds, and the folds are kept.

import type { JSX } from "preact";
import type { DirNode } from "../api";
import * as folds from "../folds";
import { formatNumber, t } from "../i18n";
import * as missing from "../missing";
import * as s from "../state";
import { openTags } from "../tabs";
import * as tagging from "../tagging";
import { SidebarRow, Status } from "../ui";
import { FolderTree } from "./FolderTree";
import { Pins } from "./Pins";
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
          <MissingRow />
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

/** The tags of the files the open folder shows, most common first, and "Manage tags" at the foot (board 32); nothing while the library has no tag. */
function TagsInView(): JSX.Element | null {
  const counts = tagging.inView.value;
  if (counts.length === 0 && tagging.vocabulary.value.length === 0) return null;
  return (
    <section class="sidebar__group" aria-label={t("sidebar.tagsInView")}>
      <SidebarHeading heading="tags" title={t("sidebar.tagsInView")} />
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
