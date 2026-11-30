// The list of collections a button opens (board 41): "Add to a collection"
// on the selection bar, in the viewer's bar and in its panel. The same
// entries as the submenu of a file's menu.

import type { JSX } from "preact";
import * as coll from "../collections";
import { t } from "../i18n";
import { Button, Menu } from "../ui";
import { collectionPicks, pickedId, type CollectionPick } from "./menuParts";
import { Popover } from "./Popover";

export interface PickerButtonProps {
  label: string;
  /** The files the collection picked takes. */
  files: () => readonly number[];
  size?: "xs" | "sm" | "md";
  variant?: "quiet" | "plain";
  icon?: "images" | "plus";
}

/** The point under the button a click was on, where its list opens. */
export function under(event: MouseEvent): { x: number; y: number } {
  const button = event.target instanceof Element ? event.target.closest("button") : null;
  const box = button?.getBoundingClientRect();
  return box ? { x: box.left, y: box.bottom + 4 } : { x: event.clientX, y: event.clientY };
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
    <span class="picker-anchor" onClick={(e) => coll.openPicker(files(), under(e))}>
      <Button size={size} variant={variant} icon={icon}>
        {label}
      </Button>
    </span>
  );
}

/** Adds the files to the collection picked, or asks the name of a new one. */
function pick(value: CollectionPick, files: readonly number[]): void {
  coll.closePicker();
  const id = pickedId(value);
  if (id !== undefined) void coll.addTo(id, files);
  else coll.askNew(files);
}

/** The open list, or nothing. */
export function CollectionPicker(): JSX.Element | null {
  const open = coll.picking.value;
  if (!open) return null;
  return (
    <Popover at={open.at} onClose={coll.closePicker}>
      <Menu
        autoFocus
        aria-label={t("action.addToCollection")}
        items={collectionPicks()}
        onSelect={(value) => pick(value, open.files)}
        onClose={coll.closePicker}
      />
    </Popover>
  );
}
