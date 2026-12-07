// "In the pictures" in the sidebar (board 153, C): the ways in to what the
// models read in the pictures. People opens the Faces tab (board 151), its
// attention badge the groups of faces waiting for a name, shown once faces
// are in use; Descriptions opens its tab (board 96), no count, shown while
// descriptions are in use. The section shows while one of its rows does;
// the rows come in the owner's order (board 123), a drag or
// Ctrl+Shift+Up and Down moving them, the same order as Settings ›
// Sidebar's. The only markup written here is layout.

import type { JSX } from "preact";
import * as describing from "../describing";
import * as dv from "../descriptionsview";
import * as fv from "../faceview";
import { formatNumber, t } from "../i18n";
import * as order from "../itemorder";
import { descriptionsShown, facesShown, openDescriptions, openFaces } from "../tabs";
import { ReorderList, type IconName, type ReorderItem } from "../ui";
import { SidebarSection } from "./SidebarHeading";

/** The rows of In the pictures, in the default order. */
export const PICTURE_ROWS = ["people", "descriptions"] as const;
export type PictureRow = (typeof PICTURE_ROWS)[number];

/** What each row is drawn with and opens. */
export const PICTURE_LOOK: Readonly<Record<PictureRow, { icon: IconName; open: () => void }>> = {
  people: { icon: "users", open: () => openFaces() },
  descriptions: { icon: "book", open: () => openDescriptions() },
};

/** A row's name, in Settings › Sidebar too. */
export const pictureName = (key: PictureRow): string =>
  key === "people" ? t("sidebar.people") : t("sidebar.descriptions");

/** Whether descriptions are in use: a picture described, or the description model set up. */
const describedOrInUse = (): boolean => (dv.counts.value?.described ?? 0) > 0 || describing.inUse();

/** Whether a row is drawn now. */
const drawn = (key: PictureRow): boolean => (key === "people" ? fv.inUse.value : describedOrInUse());

/** Whether a row's tab is the one shown. */
const isCurrent = (key: PictureRow): boolean => (key === "people" ? facesShown() : descriptionsShown());

/** People's badge: the groups waiting for a name, an alert; none at zero. Descriptions has no count. */
function badgeOf(key: PictureRow): Pick<ReorderItem<PictureRow>, "count" | "alert" | "title"> {
  if (key !== "people") return {};
  const waiting = fv.count.value;
  return { ...(waiting > 0 ? { count: formatNumber(waiting), alert: true } : {}), title: t("sidebar.people.title") };
}

/** Every row in the owner's order. */
export const pictureOrder = (): PictureRow[] =>
  order.rowsOf("pictures", PICTURE_ROWS, { key: (k) => k, name: pictureName });

/** A row as the list draws it. */
const itemOf = (key: PictureRow): ReorderItem<PictureRow> => ({
  key,
  label: pictureName(key),
  icon: PICTURE_LOOK[key].icon,
  current: isCurrent(key),
  ...badgeOf(key),
});

/** "In the pictures": the rows in use, in the owner's order; nothing while none is. */
export function InThePictures(): JSX.Element | null {
  const all = pictureOrder();
  const shown = all.filter(drawn);
  if (shown.length === 0) return null;
  return (
    <SidebarSection heading="pictures" title={t("sidebar.name.pictures")}>
      <ReorderList
        aria-label={t("sidebar.name.pictures")}
        items={shown.map(itemOf)}
        onMove={(key, to) => void order.moveTo("pictures", all, shown, key, to)}
        onPress={(key) => PICTURE_LOOK[key].open()}
      />
    </SidebarSection>
  );
}
