// The open folder: its path, then its entries or the state it is in, then
// the bar of the selection.

import type { JSX } from "preact";
import { count } from "../actions";
import type { DirNode } from "../api";
import { t } from "../i18n";
import * as s from "../state";
import { Breadcrumbs } from "../ui";
import { Entries } from "./Entries";
import { SelectionActions } from "./SelectionActions";
import { EmptyFolder, FolderProblem, Loading } from "./States";

export interface CrumbsProps {
  crumbs: readonly DirNode[];
}

/** The panel of the open folder. */
export function Folder(): JSX.Element {
  const loc = s.location.value;
  return (
    <main class="panel main">
      {loc ? <Crumbs crumbs={loc.crumbs ?? []} /> : null}
      <Content />
      <SelectionActions />
    </main>
  );
}

/** The entries, or what stands in for them: being read, cannot be shown, empty. */
function Content(): JSX.Element | null {
  if (s.loading.value) return <Loading />;
  const failed = s.failure.value;
  if (failed) return <FolderProblem error={failed} />;
  if (!s.location.value) return null;
  return count() === 0 ? <EmptyFolder /> : <Entries />;
}

/** Every part but the last opens its folder; the last is the folder on screen. */
function Crumbs({ crumbs }: CrumbsProps): JSX.Element {
  const open = (index: number): void => {
    const dir = crumbs[index];
    if (dir && index < crumbs.length - 1) void s.openDir(dir.id);
  };
  return <Breadcrumbs aria-label={t("folder.path.label")} items={crumbs.map((c) => c.name)} onNavigate={open} />;
}
