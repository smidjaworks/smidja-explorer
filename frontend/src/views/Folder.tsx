// The open folder: its path, its subfolders, then its files.

import type { DirNode, Location } from "../api";
import { t } from "../i18n";
import * as s from "../state";
import { Breadcrumbs, EmptyState, FolderTile } from "../ui";
import { FileGrid } from "./FileGrid";

export interface FolderProps {
  loc: Location;
}

export interface CrumbsProps {
  crumbs: readonly DirNode[];
}

export interface SubfoldersProps {
  dirs: readonly DirNode[];
}

export function Folder({ loc }: FolderProps) {
  const dirs = loc.dirs ?? [];
  const empty = s.ids.value.length === 0 && !s.busy.value;
  return (
    <main class="panel main">
      <Crumbs crumbs={loc.crumbs ?? []} />
      {dirs.length > 0 ? <Subfolders dirs={dirs} /> : null}
      {empty ? (
        <EmptyState plain title={t(dirs.length > 0 ? "folder.empty.onlyFolders" : "folder.empty.title")} />
      ) : (
        <div class="files">
          <FileGrid />
        </div>
      )}
    </main>
  );
}

/** Every part but the last opens its folder; the last is the folder on screen. */
function Crumbs({ crumbs }: CrumbsProps) {
  const open = (index: number): void => {
    const dir = crumbs[index];
    if (dir && index < crumbs.length - 1) void s.openDir(dir.id);
  };
  return <Breadcrumbs aria-label={t("folder.path.label")} items={crumbs.map((c) => c.name)} onNavigate={open} />;
}

function Subfolders({ dirs }: SubfoldersProps) {
  return (
    <div class="folders">
      {dirs.map((d) => (
        <FolderTile key={d.id} name={d.name} title={d.path} onClick={() => void s.openDir(d.id)} />
      ))}
    </div>
  );
}
