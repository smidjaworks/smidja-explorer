// Where browsing starts when no folder is open: the known folders and the drives.

import type { DirNode } from "../api";
import { t } from "../i18n";
import * as s from "../state";
import { SidebarRow, Status } from "../ui";

export interface PlaceListProps {
  title: string;
  dirs: readonly DirNode[];
}

export function Places() {
  const p = s.places.value;
  if (!p) {
    return (
      <main class="panel main">
        <Status>{t("places.loading")}</Status>
      </main>
    );
  }
  return (
    <main class="panel main main--scroll">
      <PlaceList title={t("places.folders")} dirs={p.known ?? []} />
      <PlaceList title={t("places.drives")} dirs={p.drives ?? []} />
    </main>
  );
}

function PlaceList({ title, dirs }: PlaceListProps) {
  if (dirs.length === 0) return null;
  return (
    <section class="places">
      <h2 class="section-label">{title}</h2>
      {dirs.map((d) => (
        <SidebarRow key={d.id} icon="folder" label={d.name} title={d.path} onClick={() => void s.openDir(d.id)} />
      ))}
    </section>
  );
}
