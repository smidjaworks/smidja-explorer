// The list of collections a button opens (board 41): "Add to a collection"
// on the selection bar, in the viewer's bar and in its panel. The same
// entries as the submenu of a file's menu.

import type { JSX } from "preact";
import * as coll from "../collections";
import { t } from "../i18n";
import { MenuButton } from "../ui";
import { collectionPicks, pickedId, type CollectionPick } from "./menuParts";

export interface PickerButtonProps {
  label: string;
  /** The files the collection picked takes. */
  files: () => readonly number[];
  size?: "xs" | "sm" | "md";
  variant?: "quiet" | "plain";
  icon?: "images" | "plus";
}

/** Adds the files to the collection picked, or asks the name of a new one. */
function pick(value: CollectionPick, files: readonly number[]): void {
  if (files.length === 0) return;
  const id = pickedId(value);
  if (id !== undefined) void coll.addTo(id, files);
  else coll.askNew(files);
}

/** "Add to a collection": a button that opens the list of collections under it. */
export function PickerButton({
  label,
  files,
  size = "sm",
  variant = "quiet",
  icon = "images",
}: PickerButtonProps): JSX.Element {
  return (
    <MenuButton
      label={label}
      size={size}
      variant={variant}
      icon={icon}
      menuLabel={t("action.addToCollection")}
      items={collectionPicks()}
      onSelect={(value) => pick(value, files())}
    />
  );
}
