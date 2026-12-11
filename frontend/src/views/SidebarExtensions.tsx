// Extensions in the sidebar (board 223, X3): the row that opens the
// Extensions tab, its count the updates waiting as an alert, and under it
// each extension's tab place (board 197), opening its tab. Hidden and
// moved as the other sections (board 103). The only markup written here
// is layout.

import type { JSX } from "preact";
import * as x from "../extensions";
import { placesIn, placeTitle } from "../extensionshown";
import { waitingUpdates } from "../extensionsview";
import { formatNumber, t } from "../i18n";
import * as tabs from "../tabs";
import { SidebarRow } from "../ui";
import { iconOf } from "./ExtensionParts";
import { SidebarSection } from "./SidebarHeading";

/** The section: Extensions, then each tab place of an extension switched on. */
export function SidebarExtensions(): JSX.Element {
  const waiting = waitingUpdates.value;
  const front = tabs.activeTab();
  const places = placesIn(x.list.value?.extensions ?? [], x.allOn.value, "tab");
  return (
    <SidebarSection heading="extensions" title={t("sidebar.name.extensions")}>
      <SidebarRow
        label={t("extab.title")}
        icon="extension"
        {...(waiting > 0 ? { count: formatNumber(waiting), alert: true } : {})}
        title={waiting > 0 ? t("sidebar.extensions.waiting", { count: waiting }) : t("sidebar.extensions.title")}
        current={front?.kind === "extensions"}
        onClick={() => tabs.openExtensions()}
      />
      {places.map(({ e, place }) => {
        const on = { extension: e.id, place: place.id, aim: "" };
        const path = tabs.extensionTabPath(on);
        return (
          <SidebarRow
            key={path}
            label={placeTitle(place)}
            icon={iconOf(e)}
            level={1}
            title={x.nameOf(e)}
            current={front?.kind === "extension" && front.path === path}
            onClick={() => tabs.openExtensionTab(on, placeTitle(place))}
          />
        );
      })}
    </SidebarSection>
  );
}
