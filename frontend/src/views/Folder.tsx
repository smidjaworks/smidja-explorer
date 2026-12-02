// The open folder: its path, the banner of its state, the batch it is filtered by, then its entries
// or the state it is in, then the bar of the selection, and at the foot what stops the background work.

import type { JSX } from "preact";
import { count } from "../actions";
import type { DirNode } from "../api";
import { isActive, listsCollection, searching } from "../filter";
import { t } from "../i18n";
import * as drag from "../dragging";
import * as missing from "../missing";
import { inLibrary } from "../searchfield";
import * as s from "../state";
import { Breadcrumbs } from "../ui";
import { BatchHeader } from "./BatchHeader";
import { CollectionEmpty, CollectionHeading } from "./CollectionView";
import { howKey } from "./DragHint";
import { Entries } from "./Entries";
import { MissingFiles } from "./Missing";
import { RenameBanner } from "./RenameNotices";
import { IndexBanner, SearchEmpty, SentenceBanner } from "./SearchStrip";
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

/** The panel of the open folder. Files dropped on it go into the folder; on a collection, nothing does. */
export function Folder(): JSX.Element {
  const loc = s.location.value;
  const inCollection = listsCollection(s.filter.value);
  const here = loc && !inCollection ? { id: loc.dir.id, name: loc.dir.name || loc.dir.path, whole: true } : null;
  return (
    <main
      {...(here ? drag.dropTarget({ id: here.id }) : {})}
      class="panel main"
      onDragOver={here ? (e) => drag.over(e, here) : undefined}
      onDragLeave={drag.leave}
      onDrop={here ? (e) => drag.drop(e, here) : undefined}
    >
      {inCollection ? <CollectionHeading /> : null}
      {loc && !inCollection ? <Crumbs crumbs={loc.crumbs ?? []} /> : null}
      <RenameBanner />
      <TransferBanner />
      <FolderBanner />
      {missing.shown.value ? null : <BatchHeader />}
      {missing.shown.value ? null : <IndexBanner />}
      {missing.shown.value ? null : <SentenceBanner />}
      <Content />
      <WalkProgress />
      <ListingProgress />
      <SelectionActions />
      <StopBanner />
      <DropOverlay />
    </main>
  );
}

/** Over the open folder while files from Explorer are held above it: what the drop will do (board 23). */
function DropOverlay(): JSX.Element | null {
  const now = drag.hint.value;
  if (!now?.whole) return null;
  return (
    <div class="drop-overlay">
      <div class="drop-overlay__text">
        <span class="drop-overlay__what">
          {t(now.op === "copy" ? "drop.copy" : "drop.move", { count: now.count, dest: now.dest })}
        </span>
        <span class="drop-overlay__how">{t(howKey(now))}</span>
      </div>
    </div>
  );
}

/** The entries, or what stands in for them: being read, being walked, cannot be shown, empty, all filtered out, or the missing files. */
function Content(): JSX.Element | null {
  if (missing.shown.value) return <MissingFiles />;
  if (s.loading.value) return <Loading />;
  const failed = s.failure.value;
  if (failed) return <FolderProblem error={failed} />;
  if (!s.location.value) return null;
  if (count() > 0) return <Entries />;
  if (listsCollection(s.filter.value) && !searching(s.filter.value)) return <CollectionEmpty />;
  if (walkHere()) return <WalkingEmpty />;
  if (!isActive(s.filter.value)) return <EmptyFolder />;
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
