// The least level to install (board 211, 2), under Installed's list:
// Any by default; it covers sources, files and updates, and those
// installed below it keep running, named in a Banner. Go refuses an
// install or update below it. The only markup written here is layout.

import type { JSX } from "preact";
import type { Extension } from "../api";
import * as x from "../extensions";
import { formatList, t } from "../i18n";
import { Banner, Heading, MenuButton, SettingRow, type MenuEntry } from "../ui";
import { levelWord } from "./marketText";

/** The least levels to choose from, lowest first. */
const LEVELS = ["any", "signed", "verified-publisher", "reviewed"] as const;
type Least = (typeof LEVELS)[number];

/** The menu's entries, the one set checked; Any marked as the default. */
const entries = (least: string): MenuEntry<Least>[] =>
  LEVELS.map((value) => ({
    value,
    label: levelWord(value),
    checked: value === least,
    ...(value === "any" ? { hint: t("market.level.default") } : {}),
  }));

export interface LeastLevelProps {
  least: string;
  list: readonly Extension[];
}

/** The setting, and the installed extensions below it. */
export function LeastLevel({ least, list }: LeastLevelProps): JSX.Element {
  const below = list.filter((e) => e.belowLevel);
  return (
    <div class="settings__part">
      <Heading level={2} title={t("market.level.title")}>
        {t("market.level.lead")}
      </Heading>
      <SettingRow
        title={t("market.level.field")}
        hint={t("market.level.hint")}
        controlId="ext-least-level"
        control={
          <MenuButton value={levelWord(least)} items={entries(least)} onSelect={(level) => void x.setMinLevel(level)} />
        }
      />
      {below.length > 0 ? (
        <Banner tone="warn">
          {t("market.level.installedBelow", {
            count: below.length,
            level: levelWord(least),
            names: formatList(below.map(x.nameOf)),
          })}
        </Banner>
      ) : null}
    </div>
  );
}
