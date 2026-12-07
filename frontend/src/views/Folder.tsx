// The open folder: its path, the banner of its state, the batch it is filtered by, then its entries
// or the state it is in, then the bar of the selection, and at the foot what stops the background work.

import type { JSX } from "preact";
import { count } from "../actions";
import type { DirNode } from "../api";
import { isActive, listsCollection, searching } from "../filter";
import * as fi from "../folderimport";
import { t } from "../i18n";
import * as drag from "../dragging";
import * as missing from "../missing";
import { inLibrary } from "../searchfield";
import * as s from "../state";
import * as problem from "../problem";
import * as filtering from "../filtering";
import { Breadcrumbs, DropTarget, type DropTargetProps } from "../ui";
import { BatchHeader } from "./BatchHeader";
import { CollectionEmpty, CollectionHeading } from "./CollectionView";
import { dropLines } from "./DragHint";
import { Entries } from "./Entries";
import { MissingFiles } from "./Missing";
import { RenameBanner } from "./RenameNotices";
import { ColourBanner, IndexBanner, PersonBanner, SearchEmpty, SentenceBanner, SizeBanner } from "./SearchStrip";
import { TransferBanner } from "./Transfers";
import { SelectionActions } from "./SelectionActions";
import { StopBanner } from "./StopBanner";
import {
  EmptyFolder,
  FolderBanner,
  FolderProblem,
  Loading,
  NoMatch,
  WalkingEmpty,
  WalkProgress,
  ListingProgress,
  walkHere,
} from "./States";

export interface CrumbsProps {
  crumbs: readonly DirNode[];
}

/**
 * The panel of the open folder. Files dropped on it go into the folder; on a
 * collection, nothing does. While they are held over the folder itself, a
 * veil says what the drop will do (board 23).
 */
export function Folder(): JSX.Element {
  const loc = s.location.value;
  const inCollection = listsCollection(filtering.filter.value);
  const here =
    loc && !inCollection
      ? { id: loc.dir.id, name: loc.dir.name || loc.dir.path, whole: true, library: fi.takesImport(loc.dir) }
      : null;
  const drops: DropTargetProps = here
    ? {
        files: drag.dropTarget({ id: here.id }),
        onDragOver: (e) => drag.over(e, here),
        onDragLeave: drag.leave,
        onDrop: (e) => drag.drop(e, here),
      }
    : { onDragLeave: drag.leave };
  return (
    <DropTarget as="main" class="panel main" {...drops} {...veilOf(drag.hint.value)}>
      {inCollection ? <CollectionHeading /> : null}
      {loc && !inCollection ? <Crumbs crumbs={loc.crumbs ?? []} /> : null}
      <RenameBanner />
      <TransferBanner />
      <FolderBanner />
      {missing.shown.value ? null : <BatchHeader />}
      {missing.shown.value ? null : <IndexBanner />}
      {missing.shown.value ? null : <SentenceBanner />}
      {missing.shown.value ? null : <ColourBanner />}
      {missing.shown.value ? null : <SizeBanner />}
      {missing.shown.value ? null : <PersonBanner />}
      <Content />
      <WalkProgress />
      <ListingProgress />
      <SelectionActions />
      <StopBanner />
    </DropTarget>
  );
}

/** The veil over the open folder while items are held over the folder itself: what the drop will do, and how to change it (board 23). */
function veilOf(now: drag.Hint | null): Pick<DropTargetProps, "over" | "veil" | "how"> {
  if (!now?.whole) return {};
  const [veil, how] = dropLines(now);
  return { over: true, veil, how };
}

/** The entries, or what stands in for them: being read, being walked, cannot be shown, empty, all filtered out, or the missing files. */
function Content(): JSX.Element | null {
  if (missing.shown.value) return <MissingFiles />;
  if (s.loading.value) return <Loading />;
  const failed = problem.failure.value;
  if (failed) return <FolderProblem error={failed} />;
  if (!s.location.value) return null;
  if (count() > 0) return <Entries />;
  if (listsCollection(filtering.filter.value) && !searching(filtering.filter.value)) return <CollectionEmpty />;
  if (walkHere()) return <WalkingEmpty />;
  if (!isActive(filtering.filter.value)) return <EmptyFolder />;
  return s.searched.value.search.active && inLibrary() ? <SearchEmpty /> : <NoMatch />;
}

/** Every part but the last opens its folder; the last is the folder on screen. */
function Crumbs({ crumbs }: CrumbsProps): JSX.Element {
  const open = (index: number): void => {
    const dir = crumbs[index];
    if (dir && index < crumbs.length - 1) void s.openDir(dir.id);
  };
  return <Breadcrumbs aria-label={t("folder.path.label")} items={crumbs.map((c) => c.name)} onNavigate={open} />;
}
