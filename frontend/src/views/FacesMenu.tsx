// A face's own menu in the People tab (board 212): a right click on a face,
// or the menu key on the face under the cursor. Open the photo, Find
// pictures with this face, and Not a face for that face alone, ticked or
// not; never on a face drawn by hand. A face of the row Marked not a face
// has It is a face. Only layout is written here.

import type { JSX } from "preact";
import type * as api from "../api";
import { isCommand, run } from "../commands";
import * as answers from "../faceanswers";
import * as fp from "../faceparts";
import { t } from "../i18n";
import type { MenuEntry } from "../ui";
import { commandItem } from "./commandLines";
import { MenuAt } from "./MenuAt";

/** The lines of a face's menu, by what it is. */
function linesOf(face: api.ShownFace): MenuEntry<string>[] {
  if (fp.chosen.value?.kind === "notface") return [commandItem("faces", "open"), "-", commandItem("faces", "isFace")];
  const open: MenuEntry<string>[] = [commandItem("faces", "open"), commandItem("faces", "findWith")];
  if (face.drawn) return open;
  return [...open, "-", commandItem("faces", "notFace", { label: t("faces.menu.notFace"), disabled: false })];
}

/** Runs a line: Not a face on this face alone, else the command on the face under the cursor, which is this one. */
function runLine(face: api.ShownFace, value: string): void {
  if (value === "notFace") void answers.notFaceOne(face);
  else if (isCommand("faces", value)) run("faces", value);
}

/** The menu of the face asked about, while it is open. */
export function FacesMenu(): JSX.Element | null {
  const open = answers.faceMenu.value;
  const face = open ? fp.faceAt(open.index) : undefined;
  if (!open || !face) return null;
  return (
    <MenuAt
      at={open.at}
      label={t("faceview.faceMenu")}
      items={linesOf(face)}
      onSelect={(value) => runLine(face, value)}
      onClose={() => (answers.faceMenu.value = null)}
    />
  );
}

/** A right click on a face, or the menu key: the menu of the face clicked, else of the face under the cursor, at its middle. */
export function onFaceMenu(event: MouseEvent): void {
  const target = event.target instanceof Element ? event.target : null;
  const cell = target?.closest<HTMLElement>(".faces__cell[data-index]");
  const index = cell ? Number(cell.dataset.index) : fp.cursor.value;
  if (index < 0 || !fp.faceAt(index)) return;
  event.preventDefault();
  const shown = cell ?? document.querySelector<HTMLElement>(".faces__cell.is-cursor");
  const r = shown?.getBoundingClientRect();
  const keyboard = event.clientX === 0 && event.clientY === 0;
  const at =
    keyboard && r ? { x: r.left + r.width / 2, y: r.top + r.height / 2 } : { x: event.clientX, y: event.clientY };
  answers.openFaceMenu(index, at);
}
