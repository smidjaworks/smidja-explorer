// The open folder: its path, then its entries or the state it is in, then
// the bar of the selection, and at the foot what stops the background work.

import type { JSX } from "preact";
import { count } from "../actions";
import type { DirNode } from "../api";
import { isActive } from "../filter";
import { t } from "../i18n";
import * as s from "../state";
import { Breadcrumbs } from "../ui";
import { Entries } from "./Entries";
import { RenameBanner } from "./RenameNotices";
import { TransferBanner } from "./Transfers";
import { SelectionActions } from "./SelectionActions";
import { StopBanner } from "./StopBanner";
import { EmptyFolder, FolderProblem, Loading, NoMatch } from "./States";

export interface CrumbsProps {
  crumbs: readonly DirNode[];
}

/** The panel of the open folder. */
export function Folder(): JSX.Element {
  const loc = s.location.value;
  return (
    <main class="panel main">
      {loc ? <Crumbs crumbs={loc.crumbs ?? []} /> : null}
      <RenameBanner />
      <TransferBanner />
      <Content />
      <SelectionActions />
      <StopBanner />
    </main>
  );
}

/** The entries, or what stands in for them: being read, cannot be shown, empty, all filtered out. */
function Content(): JSX.Element | null {
  if (s.loading.value) return <Loading />;
  const failed = s.failure.value;
  if (failed) return <FolderProblem error={failed} />;
  if (!s.location.value) return null;
  if (count() > 0) return <Entries />;
  return isActive(s.filter.value) ? <NoMatch /> : <EmptyFolder />;
}

/** Every part but the last opens its folder; the last is the folder on screen. */
function Crumbs({ crumbs }: CrumbsProps): JSX.Element {
  const open = (index: number): void => {
    const dir = crumbs[index];
    if (dir && index < crumbs.length - 1) void s.openDir(dir.id);
  };
  return <Breadcrumbs aria-label={t("folder.path.label")} items={crumbs.map((c) => c.name)} onNavigate={open} />;
}
