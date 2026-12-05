// The viewer's Location (ADR 0067, board 149): a part of the panel like
// every other (board 88), drawn only for a photo whose metadata gives a
// place. Folded, it says the place on one line; open, the names as the
// file has them, the position and the altitude in one PropertyList. Its
// one control copies the position. No map and no lookup: nothing leaves
// the computer.

import type { JSX } from "preact";
import { t } from "../i18n";
import * as loc from "../location";
import * as meta from "../metadata";
import { Disclosure, PropertyList } from "../ui";

export interface ViewerLocationProps {
  /** The file shown, an image. */
  id: number;
}

/** Where the photo shown was taken, as its metadata says; nothing for a picture that is no photo or gives no place. */
export function ViewerLocation({ id }: ViewerLocationProps): JSX.Element | null {
  const place = loc.placeOf(id);
  if (!place) return null;
  return (
    <Disclosure
      title={t("location.title")}
      open={meta.isOpen("location")}
      onToggle={(open) => meta.setOpen("location", open)}
      summary={loc.summary(place)}
      action={place.hasPosition ? t("location.copy") : ""}
      onAction={() => loc.copyPosition(place)}
    >
      <PropertyList items={loc.rows(place)} />
    </Disclosure>
  );
}
