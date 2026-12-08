// The overlaps of the library folders with the data folder and the models
// folder made before Go refused them (board 160): one banner each above
// the library folders, until it is gone. The button opens the section that
// moves the folder, where its own question is asked; nothing is moved here.

import type { JSX } from "preact";
import type { FolderOverlap } from "../api";
import { t } from "../i18n";
import * as lib from "../library";
import * as set from "../settings";
import { Banner } from "../ui";

/** The sentence of one overlap, by which folder holds the other. */
function overlapText(o: FolderOverlap): string {
  const values = { library: o.library, models: o.folder, data: o.folder };
  if (o.which === "models") {
    return o.inside
      ? t("settings.overlap.libraryHoldsModels", values)
      : t("settings.overlap.modelsHoldsLibrary", values);
  }
  return o.inside ? t("settings.overlap.libraryHoldsData", values) : t("settings.overlap.dataHoldsLibrary", values);
}

/** One warn banner per overlap, with the way to the section that moves the folder; nothing when there is none. */
export function FolderOverlaps(): JSX.Element | null {
  const list = lib.overlaps.value;
  if (list.length === 0) return null;
  return (
    <>
      {list.map((o) => (
        <Banner
          key={`${o.which}:${o.library}`}
          tone="warn"
          title={t("settings.overlap.title")}
          action={o.which === "models" ? t("settings.overlap.moveModels") : t("settings.overlap.moveData")}
          onAction={() => set.goTo(o.which === "models" ? "models" : "storage")}
        >
          {overlapText(o)}
        </Banner>
      ))}
    </>
  );
}
