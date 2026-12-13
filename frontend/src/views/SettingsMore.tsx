// The sections "Window and tray", "Background work" and "Keyboard" of the
// settings (boards 7, 162). Window and tray, first under App, holds what
// closing the window does and starting with Windows (ADR 0040, board 33).
// Background work holds the two switches of the governor built in phase 1a
// (ADR 0021), the sequences' search, then the graphics card's part of phase 4
// (BackgroundGpu.tsx) and the Limits (LimitsSettings.tsx, board 61); the
// whole-library describing is in Models, the suggesting from described tags
// in Tags (board 162). Keyboard is SettingsKeyboard.tsx. The only markup
// written here is layout.

import type { JSX } from "preact";
import { t } from "../i18n";
import * as set from "../settings";
import { SegmentedControl, SettingRow, Switch, Heading } from "../ui";
import { GpuPart } from "./BackgroundGpu";
import { LimitsPart } from "./LimitsSettings";
import { SequenceSettings } from "./SequenceSettings";
import { SectionGuide } from "./LearnMore";

/** The switches that pause the background work, when it goes on again, the sequences, the graphics card and the limits. */
export function BackgroundSection(): JSX.Element {
  const pauses = set.pauses();
  return (
    <section class="settings__section">
      <Heading level={1} title={t("settings.section.background")} />
      <p class="hint">{t("settings.background.hint")}</p>
      <SectionGuide section="background" />
      <SettingRow
        title={t("settings.background.fullScreen")}
        controlId="background-full-screen"
        control={<Switch checked={pauses.fullScreen} onChange={(on) => void set.setPauses({ fullScreen: on })} />}
      />
      <SettingRow
        title={t("settings.background.battery")}
        controlId="background-battery"
        control={<Switch checked={pauses.battery} onChange={(on) => void set.setPauses({ battery: on })} />}
      />
      <p class="hint">{t("settings.background.resume")}</p>
      <SequenceSettings />
      <GpuPart />
      <LimitsPart />
    </section>
  );
}

/** What closing the window does and starting with Windows, in the tray (board 162). */
export function WindowSection(): JSX.Element {
  return (
    <section class="settings__section">
      <Heading level={1} title={t("settings.section.window")} />
      <SectionGuide section="window" />
      <SettingRow
        title={t("settings.window.close")}
        control={
          <SegmentedControl
            aria-label={t("settings.window.close")}
            options={set.closeActions.map((value) => ({ value, label: t(`settings.window.close.${value}`) }))}
            value={set.closeAction()}
            onChange={(next) => void set.setCloseAction(next)}
          />
        }
      />
      <SettingRow
        title={t("settings.window.startWithWindows")}
        controlId="window-start-with-windows"
        control={<Switch checked={set.startWithWindows()} onChange={(on) => void set.setStartWithWindows(on)} />}
      />
      <p class="hint">{t("settings.window.tray")}</p>
    </section>
  );
}
