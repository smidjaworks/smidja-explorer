// The sections "Background work" and "Keyboard" of the settings (board 7).
// Background work holds the two switches of the governor built in phase 1a
// (ADR 0021) and what closing the window does, with starting with Windows
// (ADR 0040, board 33); then the graphics card's part of phase 4 (BackgroundGpu.tsx)
// and the Limits (LimitsSettings.tsx, board 61). Keyboard lists the key map, which is fixed in the first
// version. The only markup written here is layout.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import { t } from "../i18n";
import * as set from "../settings";
import { Checkbox, SegmentedControl, Heading } from "../ui";
import { GpuPart } from "./BackgroundGpu";
import { LimitsPart } from "./LimitsSettings";
import { DescribeLibrary } from "./DescribeLibrary";
import { LibraryChecks } from "./LibraryChecks";
import { SequenceSettings } from "./SequenceSettings";
import { KeyGroups, KeySearch } from "./KeysHelp";

/** The switches that pause the background work, when it goes on again, and the app in the tray. */
export function BackgroundSection(): JSX.Element {
  const pauses = set.pauses();
  return (
    <section class="settings__section">
      <Heading level={1} title={t("settings.section.background")} />
      <p class="hint">{t("settings.background.hint")}</p>
      <Checkbox
        label={t("settings.background.fullScreen")}
        checked={pauses.fullScreen}
        onChange={(on) => void set.setPauses({ fullScreen: on })}
      />
      <Checkbox
        label={t("settings.background.battery")}
        checked={pauses.battery}
        onChange={(on) => void set.setPauses({ battery: on })}
      />
      <p class="hint">{t("settings.background.resume")}</p>
      <DescribeLibrary />
      <LibraryChecks />
      <SequenceSettings />
      <div class="settings__row settings__row--plain">
        <span class="settings__label">{t("settings.background.close")}</span>
        <SegmentedControl
          aria-label={t("settings.background.close")}
          options={set.closeActions.map((value) => ({ value, label: t(`settings.background.close.${value}`) }))}
          value={set.closeAction()}
          onChange={(next) => void set.setCloseAction(next)}
        />
      </div>
      <Checkbox
        label={t("settings.background.startWithWindows")}
        checked={set.startWithWindows()}
        onChange={(on) => void set.setStartWithWindows(on)}
      />
      <p class="hint">{t("settings.background.tray")}</p>
      <GpuPart />
      <LimitsPart />
    </section>
  );
}

/** Every key the app answers to, with the field that finds one. */
export function KeyboardSection(): JSX.Element {
  const [search, setSearch] = useState("");
  return (
    <section class="settings__section">
      <div class="settings__head">
        <Heading level={1} title={t("settings.section.keyboard")} />
        <KeySearch value={search} onChange={setSearch} />
      </div>
      <p class="hint">{t("settings.keyboard.hint")}</p>
      <KeyGroups search={search} narrow />
      <p class="hint">{t("help.note")}</p>
    </section>
  );
}
