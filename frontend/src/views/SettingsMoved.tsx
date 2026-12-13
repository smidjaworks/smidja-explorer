// Three sections of the settings that board 176 gathered from others:
// Browsing (Default order out of Files, the date groups and the tiles'
// size), Thumbnails (out of Data and thumbnails) and Updates (out of About).
// The only markup written here is layout.

import type { JSX } from "preact";
import { groupsOn, setGroupsOn } from "../grouping";
import { t } from "../i18n";
import * as set from "../settings";
import * as tiles from "../tilesize";
import { Heading, Slider, Switch } from "../ui";
import { OrderRows } from "./SortOrder";
import { ThumbSettings } from "./ThumbSettings";
import { UpdatesPart } from "./UpdatesPart";
import { SectionGuide } from "./LearnMore";

/** The tiles' size, as the browser's slider sets it: one size for every grid. */
function TileSizeRow(): JSX.Element {
  const choose = (index: number): void => {
    const next = tiles.sizes[index];
    if (next !== undefined) tiles.setSize(next);
  };
  return (
    <Slider
      label={t("toolbar.size")}
      value={tiles.sizes.indexOf(tiles.size.value)}
      min={0}
      max={tiles.sizes.length - 1}
      step={1}
      valueText={t("toolbar.size.value", { count: tiles.size.value })}
      onChange={choose}
    />
  );
}

/** Browsing: the order folders open in, the date groups and the size of the tiles. */
export function BrowsingSection(): JSX.Element {
  return (
    <section class="settings__section">
      <Heading level={1} title={t("settings.section.browsing")}>
        {t("settings.browsing.lead")}
      </Heading>
      <SectionGuide section="browsing" />
      <Heading level={3} flush title={t("settings.defaultOrder")} />
      <div class="settings__order">
        <OrderRows order={set.defaultOrder()} onChange={(next) => void set.setDefaultOrder(next)} />
      </div>
      <p class="hint">{t("settings.defaultOrder.hint")}</p>
      <Switch label={t("toolbar.groups")} checked={groupsOn()} onChange={(on) => void setGroupsOn(on)} />
      <TileSizeRow />
    </section>
  );
}

/** Thumbnails: their size and quality, the animations on the tiles, the refill and the clean-up. */
export function ThumbnailsSection(): JSX.Element {
  return (
    <section class="settings__section">
      <Heading level={1} title={t("settings.section.thumbnails")} />
      <SectionGuide section="thumbnails" />
      <ThumbSettings />
    </section>
  );
}

/** Updates: the version, Check for updates and Look for updates. */
export function UpdatesSection(): JSX.Element {
  return (
    <section class="settings__section">
      <Heading level={1} title={t("settings.section.updates")} />
      <SectionGuide section="updates" />
      <UpdatesPart />
    </section>
  );
}
