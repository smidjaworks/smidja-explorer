// The panel at the left: the folder tree, under a heading per group of roots.

import type { JSX } from "preact";
import type { DirNode } from "../api";
import { t } from "../i18n";
import * as s from "../state";
import { Status } from "../ui";
import { FolderTree } from "./FolderTree";

export interface TreeGroupProps {
  title: string;
  roots: readonly DirNode[];
}

/** The folder tree: the library folders once there are any, then the standard folders and the drives. */
export function Sidebar(): JSX.Element {
  const p = s.places.value;
  return (
    <nav class="panel sidebar" aria-label={t("sidebar.label")}>
      {p ? (
        <>
          <TreeGroup title={t("sidebar.library")} roots={p.library ?? []} />
          <TreeGroup title={t("sidebar.thisPc")} roots={s.roots()} />
        </>
      ) : (
        <Status>{t("sidebar.loading")}</Status>
      )}
    </nav>
  );
}

/** One titled tree; nothing when it has no roots. */
function TreeGroup({ title, roots }: TreeGroupProps): JSX.Element | null {
  if (roots.length === 0) return null;
  return (
    <section class="sidebar__group">
      <h2 class="section-label">{title}</h2>
      <FolderTree roots={roots} />
    </section>
  );
}
