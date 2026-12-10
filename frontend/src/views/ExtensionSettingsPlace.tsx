// Its settings on an extension's page (board 191, 6 and D10): the
// extension's settings place, only when it declares one, below the app's
// own rows under a level 2 Heading, in its frame at level 2: asked of the
// tool when the page opens, forgotten when it is left. The only markup
// written here is layout.

import { useEffect } from "preact/hooks";
import type { JSX } from "preact";
import type { Extension, ExtensionPlace } from "../api";
import * as x from "../extensions";
import { placesIn, placeTitle, shownFor } from "../extensionshown";
import { t } from "../i18n";
import { Heading } from "../ui";
import { ExtensionShownFrame } from "./ExtensionShownFrame";

export interface ExtensionSettingsPlaceProps {
  e: Extension;
}

/** Its settings, when it has a settings place granted. */
export function ExtensionSettingsPlace({ e }: ExtensionSettingsPlaceProps): JSX.Element | null {
  const first = placesIn([e], x.allOn.value, "settings")[0];
  return first ? <SettingsPlace key={first.place.id} e={e} place={first.place} /> : null;
}

export interface SettingsPlaceProps {
  e: Extension;
  place: ExtensionPlace;
}

/** The place's view under its heading, asked while the page shows it. */
function SettingsPlace({ e, place }: SettingsPlaceProps): JSX.Element {
  const shown = shownFor("settings", e, place);
  useEffect(() => {
    shown.show("shown");
    return () => shown.hide();
  }, [shown]);
  return (
    <div class="settings__part settings__part--ruled">
      <Heading level={2} title={t("ext.settingsPlace")}>
        {t("ext.settingsPlace.lead", { name: x.nameOf(e) })}
      </Heading>
      <ExtensionShownFrame shown={shown} e={e} title={placeTitle(place)} />
    </div>
  );
}
