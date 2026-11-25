// The sections "Background work" and "Keyboard" of the settings (board 7).
// Background work holds the two switches of the governor built in phase 1a
// (ADR 0021); the modes, the program list and the GPU of other programs come
// in phase 4. Keyboard lists the key map, which is fixed in the first
// version. The only markup written here is layout.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import { t } from "../i18n";
import * as set from "../settings";
import { Checkbox } from "../ui";
import { KeyGroups, KeySearch } from "./KeysHelp";

/** The switches that pause the background work, and when it goes on again. */
export function BackgroundSection(): JSX.Element {
  const pauses = set.pauses();
  return (
    <section class="settings__section">
      <h2 class="settings__heading">{t("settings.section.background")}</h2>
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
    </section>
  );
}

/** Every key the app answers to, with the field that finds one. */
export function KeyboardSection(): JSX.Element {
  const [search, setSearch] = useState("");
  return (
    <section class="settings__section settings__section--wide">
      <div class="settings__head">
        <h2 class="settings__heading">{t("settings.section.keyboard")}</h2>
        <KeySearch value={search} onChange={setSearch} />
      </div>
      <p class="hint">{t("settings.keyboard.hint")}</p>
      <KeyGroups search={search} narrow />
      <p class="hint">{t("help.note")}</p>
    </section>
  );
}
