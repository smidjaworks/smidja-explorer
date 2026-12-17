// Settings › Viewer (board 102): the viewer panel's parts in the owner's
// order, each open or folded at first (the same fold the viewer keeps),
// each hidden by its cross and ticked back from Hidden; the navigator's
// switch, which N also turns; Back to the defaults. Each choice is saved
// at once. The only markup written here is layout.

import type { JSX } from "preact";
import { t } from "../i18n";
import * as meta from "../metadata";
import * as parts from "../panelparts";
import { Button, Heading, SettingRow, Switch } from "../ui";
import { PartsOrder, type Part, type ShownPart } from "./PartsOrder";
import { SectionGuide } from "./LearnMore";

/** When a part shows only on some files, in mute. */
const NOTES: Partial<Record<parts.Part, "images" | "note" | "sequence" | "group" | "location" | "faces">> = {
  view: "images",
  location: "location",
  description: "images",
  sequence: "sequence",
  group: "group",
  faces: "faces",
  colours: "images",
  note: "note",
};

/** A part as the list names it. */
function partOf(key: parts.Part): Part<parts.Part> {
  const note = NOTES[key];
  return {
    key,
    label: t(`settings.viewer.part.${key}`),
    ...(note ? { note: t(`settings.viewer.note.${note}`) } : {}),
  };
}

/** A part shown, with its fold. */
const shownOf = (key: parts.Part): ShownPart<parts.Part> => ({ ...partOf(key), open: parts.isOpen(key) });

/** The panel's parts: the list, then the hidden ones. */
function PanelParts(): JSX.Element {
  const hidden = parts.hidden();
  return (
    <div class="settings__block">
      <Heading level={2} title={t("settings.viewer.parts")}>
        {t("settings.viewer.parts.lead")}
      </Heading>
      <PartsOrder
        label={t("settings.viewer.parts")}
        shown={parts
          .order()
          .filter((k) => !hidden.includes(k))
          .map(shownOf)}
        hidden={hidden.map(partOf)}
        foldWords={{ open: t("settings.fold.openAtFirst"), folded: t("settings.fold.foldedAtFirst") }}
        hiddenHint={t("settings.viewer.hidden.hint")}
        onMove={parts.move}
        onFold={parts.setOpen}
        onHide={parts.hide}
        onShow={parts.show}
      />
    </div>
  );
}

/** The picture: the navigator while the picture is larger than the stage (ADR 0042). */
function Picture(): JSX.Element {
  return (
    <div class="settings__block">
      <Heading level={2} title={t("settings.viewer.picture")} />
      <SettingRow
        title={t("settings.viewer.navigator")}
        hint={t("settings.viewer.navigator.hint")}
        controlId="viewer-navigator"
        control={<Switch checked={meta.panel.value.navigator} onChange={(on) => meta.setNavigator(on)} />}
      />
    </div>
  );
}

/** The section: the parts, the picture, and Back to the defaults. */
export function ViewerSettings(): JSX.Element {
  return (
    <section class="settings__section">
      <Heading level={1} title={t("settings.section.viewer")}>
        {t("settings.viewer.lead")}
      </Heading>
      <SectionGuide section="viewer" />
      <PanelParts />
      <Picture />
      <span>
        <Button size="sm" onClick={parts.reset}>
          {t("settings.defaults")}
        </Button>
      </span>
    </section>
  );
}
