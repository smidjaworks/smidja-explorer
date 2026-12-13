// Settings › Sidebar (board 103), drawn as Settings › Viewer: the
// sidebar's sections in the owner's order, each open or folded (the same
// fold as its heading's), each hidden by its cross and ticked back from
// Hidden; then the rows inside each section (board 123); Back to the
// defaults. Each choice is saved at once. The only
// markup written here is layout.

import type { JSX } from "preact";
import * as folds from "../folds";
import { t } from "../i18n";
import * as order from "../sidebarorder";
import { Button, Heading } from "../ui";
import { PartsOrder, type Part, type ShownPart } from "./PartsOrder";
import { SidebarRowsSettings } from "./SidebarRowsSettings";
import { sectionName } from "./SidebarSectionMenu";
import { SectionGuide } from "./LearnMore";

/** When a section is drawn only at times, in mute (rule 2). */
const NOTES: Partial<Record<order.Section, "library" | "work" | "pictures">> = {
  sites: "library",
  batches: "library",
  work: "work",
  pictures: "pictures",
};

/** A section as the list names it. */
function partOf(key: order.Section): Part<order.Section> {
  const note = NOTES[key];
  return { key, label: sectionName(key), ...(note ? { note: t(`settings.sidebar.note.${note}`) } : {}) };
}

/** A section shown, with its fold. */
const shownOf = (key: order.Section): ShownPart<order.Section> => ({ ...partOf(key), open: !folds.isFolded(key) });

/** What hiding To sort out costs, in mute beside it (D3). */
const hiddenNote = (key: order.Section): string | undefined =>
  key === "work" ? t("settings.sidebar.work.hidden") : undefined;

/** The section: the list, the hidden ones, and Back to the defaults. */
export function SidebarSettings(): JSX.Element {
  return (
    <section class="settings__section">
      <Heading level={1} title={t("settings.section.sidebar")}>
        {t("settings.sidebar.lead")}
      </Heading>
      <SectionGuide section="sidebar" />
      <div class="settings__block">
        <PartsOrder
          label={t("settings.sidebar.sections")}
          shown={order.shown().map(shownOf)}
          hidden={order.hidden().map(partOf)}
          foldWords={{ open: t("settings.fold.open"), folded: t("settings.fold.folded") }}
          hiddenHint={t("settings.sidebar.hidden.hint")}
          hiddenNote={hiddenNote}
          onMove={(key, to) => void order.moveTo(key, to)}
          onFold={(key, open) => void folds.setFolded(key, !open)}
          onHide={(key) => void order.hide(key)}
          onShow={(key) => void order.show(key)}
        />
      </div>
      <SidebarRowsSettings />
      <span>
        <Button size="sm" onClick={() => void order.reset()}>
          {t("settings.defaults")}
        </Button>
      </span>
    </section>
  );
}
