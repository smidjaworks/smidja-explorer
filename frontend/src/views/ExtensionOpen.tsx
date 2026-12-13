// Open on an installed extension's page (board 226, frame 3): its own tab
// (its tab place, board 197) in a tab of its own, as its row under
// Extensions in the sidebar opens it; a menu of them when it has several.
// One with no tab place has nothing of its own to open and no Open. While
// every extension is off, or its tab is not granted, Open stays, disabled,
// with why.

import type { JSX } from "preact";
import type { Extension, ExtensionPlace } from "../api";
import * as x from "../extensions";
import { placeTitle } from "../extensionshown";
import { t } from "../i18n";
import * as tabs from "../tabs";
import { Button, MenuButton } from "../ui";

export interface ExtensionOpenProps {
  e: Extension;
}

/** Opens a tab place of the extension in its tab. */
const openPlace = (e: Extension, place: ExtensionPlace): void =>
  tabs.openExtensionTab({ extension: e.id, place: place.id, aim: "" }, placeTitle(place));

/** Why Open cannot act now, in words; "" when it can. */
export function openReason(e: Extension, allOn: boolean): string {
  if (!allOn) return t("ext.open.allOff");
  if (!e.granted.includes("ui.tab")) return t("ext.open.notGranted");
  return "";
}

/** Open: the extension's tab, a menu of its tabs, or nothing when it has none. */
export function ExtensionOpen({ e }: ExtensionOpenProps): JSX.Element | null {
  const places = e.places.filter((p) => p.in === "tab");
  const first = places[0];
  if (first === undefined) return null;
  const reason = openReason(e, x.allOn.value);
  if (places.length > 1 && reason === "") {
    return (
      <MenuButton
        label={t("ext.open")}
        icon="layers"
        items={places.map((p) => ({ value: p.id, label: placeTitle(p) }))}
        onSelect={(id) => {
          const p = places.find((q) => q.id === id);
          if (p) openPlace(e, p);
        }}
      />
    );
  }
  return (
    <Button
      variant="primary"
      icon="layers"
      disabled={reason !== ""}
      {...(reason !== "" ? { reason } : {})}
      onClick={() => openPlace(e, first)}
    >
      {t("ext.open")}
    </Button>
  );
}
