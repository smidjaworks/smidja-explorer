// What a tag's picture offers (board 230): in the tag's menu one line,
// "Choose a picture…", or a submenu once the tag has a picture of the
// owner's; the same lines under the button of the tag manager's panel. The
// lines are commands of the tag's scope, whose handlers TagMenu registers
// with these.

import type { Tag } from "../api";
import type { CommandId } from "../commands";
import { t } from "../i18n";
import * as problem from "../problem";
import * as tagging from "../tagging";
import * as tf from "../tagfaces";
import * as tp from "../tagpicture";
import * as edit from "../tagpictureedit";
import type { MenuEntry } from "../ui";
import { showFile } from "../viewer";
import { commandItem, type LineLook } from "./commandLines";

/** A line of a tag's picture: a command of the tag. */
type Line = MenuEntry<CommandId<"tag">>;

/** "Open the file it is from": in the viewer; a face's file with its faces marked. */
async function openFile(tag: number): Promise<void> {
  const known = tagging.tagById(tag);
  if (!known) return;
  const file = known.picture ? known.picture.file : tp.faceOf(known)?.file.id;
  if (!file) return;
  await problem.attempt(() => (known.picture ? showFile(file) : tf.openPicture(file)));
}

const known = (tag: number): Tag | undefined => tagging.tagById(tag);

/** What the commands do, for `handle("tag", …)`. */
export const pictureHandlers = {
  pictureChoose: {
    run: ({ tag }: tagging.TagTarget): void => void edit.choose(tag),
    label: ({ tag }: tagging.TagTarget): string => t(known(tag)?.picture ? "tagpic.another" : "tagpic.choose"),
  },
  pictureSquare: ({ tag }: tagging.TagTarget): void => void edit.changeSquare(tag),
  pictureOpen: ({ tag }: tagging.TagTarget): void => void openFile(tag),
  pictureOff: {
    run: ({ tag }: tagging.TagTarget): void => void edit.remove(tag),
    label: ({ tag }: tagging.TagTarget): string => {
      const on = known(tag);
      return t(on && tp.faceOf(on) ? "tagpic.backToFace" : "tagpic.remove");
    },
  },
};

const off = (reason: string | undefined): LineLook => (reason === undefined ? {} : { reason, disabled: true });

/** Why the file a picture is from cannot be opened: it is gone, or was a file on disk. */
function whyNotOpened({ picture }: Tag): string | undefined {
  if (!picture) return undefined;
  if (picture.gone) return t("tagpic.gone");
  return picture.file === 0 ? t("tagpic.fromDisk") : undefined;
}

/** The lines of a tag's picture: what it can be given, and what is done with the one it has. */
export function pictureLines(tag: Tag, at: tagging.TagTarget["at"]): Line[] {
  const line = (id: CommandId<"tag">, look?: LineLook): Line => commandItem("tag", id, look, { tag: tag.id, at });
  const choose = line("pictureChoose");
  const open = line("pictureOpen", off(whyNotOpened(tag)));
  if (!tag.picture) return tp.faceOf(tag) ? [choose, open] : [choose];
  const square = line("pictureSquare", off(tag.picture.gone ? t("tagpic.gone") : undefined));
  return [choose, square, open, "-", line("pictureOff")];
}

/** The tag's menu: one line while the tag has no picture of the owner's, else "Picture ›" (board 230, 2). */
export function pictureItem(tag: Tag, at: tagging.TagTarget["at"]): Line[] {
  const lines = pictureLines(tag, at);
  return tag.picture ? [{ label: t("tagpic.menu"), items: lines }] : lines.slice(0, 1);
}
