// What is done with one tag (design boards 27, 32 and 59): its menu, opened on a tag in
// the sidebar and on a file, the dialog that edits its description, and the
// question before a tag for images or videos goes on the other kind by
// hand. The only markup written here is layout.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import type { Tag, TagMedia } from "../api";
import { t } from "../i18n";
import * as s from "../state";
import * as ask from "../describeask";
import { findImagesFor, openTags } from "../tabs";
import * as show from "../tagdisplay";
import * as tagging from "../tagging";
import * as scoring from "../tagscoring";
import { Dialog, Field, pointOf, type MenuEntry, type Point } from "../ui";
import * as ctx from "../tagcontext";
import { MenuAt } from "./MenuAt";
import { isUndoCommand, runUndo, undoItems, type UndoCommand } from "./menuParts";

type TagCommand =
  | "about"
  | "filter"
  | "find"
  | "describe"
  | "describePictures"
  | "manage"
  | "pin"
  | "out"
  | `media:${TagMedia}`
  | UndoCommand;

/** "Find images for this tag" (board 27), while an image similarity model is in use. */
const findItem = (): MenuEntry<TagCommand>[] => (scoring.shown() ? [{ value: "find", label: t("tagmatch.find") }] : []);

/** "Describe its pictures…" (board 97), while a description model is in use. */
const describePicturesItem = (): MenuEntry<TagCommand>[] =>
  ask.inUse() ? [{ value: "describePictures", label: t("describeAsk.menu.tag") }] : [];

/** "Applies to" (board 59): any, images or videos, the current one marked. */
function mediaMenu(tag: number): MenuEntry<TagCommand> {
  const known = tagging.tagById(tag);
  const now = known ? tagging.mediaOf(known) : "any";
  return {
    label: t("tags.media.label"),
    items: tagging.MEDIA.map((m): MenuEntry<TagCommand> => ({
      value: `media:${m}`,
      label: t(`tags.media.${m}`),
      checked: m === now,
    })),
  };
}

/** The items: undo's three (board 42), About this tag (board 111), the filter by the tag, on or off, the description, the tag manager on the tag, shown first in the sidebar or not, left out of the most used or not (board 89), and which files it applies to. */
function items(tag: number): MenuEntry<TagCommand>[] {
  const filtered = s.filter.value.tags.includes(tag);
  return [
    ...undoItems(),
    { value: "about", label: t("tags.menu.about") },
    { value: "filter", label: t(filtered ? "tags.menu.unfilter" : "tags.menu.filter"), active: true },
    ...findItem(),
    ...describePicturesItem(),
    "-",
    { value: "describe", label: t("tags.menu.describe") },
    { value: "manage", label: t("tags.menu.manage") },
    { value: "pin", label: t("tags.menu.pin"), checked: show.isPinned(tag), toggle: true },
    { value: "out", label: t("tags.menu.out"), checked: show.isLeftOut(tag), toggle: true },
    mediaMenu(tag),
  ];
}

/** The media a command of "Applies to" names; undefined for any other command. */
const mediaIn = (command: TagCommand): TagMedia | undefined => tagging.MEDIA.find((m) => command === `media:${m}`);

function choose(tag: number, command: TagCommand, at: Point): void {
  const media = mediaIn(command);
  if (isUndoCommand(command)) runUndo(command);
  else if (command === "about") ctx.openAbout(tag, at);
  else if (media) void tagging.setMedia(tag, media);
  else if (command === "pin") void show.togglePin(tag);
  else if (command === "out") void show.toggleLeftOut(tag);
  else if (command === "filter") s.toggleTagFilter(tag, true);
  else if (command === "manage") openTags(tag);
  else if (command === "find") findImagesFor(tag);
  else if (command === "describePictures") ask.askTag(tag);
  else {
    const known = tagging.tagById(tag);
    if (known) tagging.describe(known);
  }
}

/** The open menu of a tag, or nothing. A press outside closes it. */
export function TagMenu(): JSX.Element | null {
  const open = tagging.menu.value;
  if (!open) return null;
  return (
    <MenuAt
      at={open.at}
      label={t("tags.menu.label", { name: tagging.tagById(open.tag)?.name ?? "" })}
      items={items(open.tag)}
      onSelect={(command) => choose(open.tag, command, open.at)}
      onClose={tagging.closeMenu}
    />
  );
}

export interface DescribeProps {
  tag: Tag;
}

/** The dialog of one tag's description. */
function Describe({ tag }: DescribeProps): JSX.Element {
  const [text, setText] = useState(tag.description);
  return (
    <Dialog
      title={t("tags.describe.title", { name: tag.name })}
      confirm={t("tags.describe.save")}
      cancel={t("tags.describe.cancel")}
      onConfirm={() => void tagging.saveDescription(text)}
      onCancel={tagging.stopDescribing}
    >
      <div class="tag-describe">
        <Field
          multiline
          aria-label={t("tags.describe.label")}
          hint={t("tags.describe.hint")}
          value={text}
          onChange={setText}
        />
      </div>
    </Dialog>
  );
}

/** The description dialog while a tag is being described, or nothing. */
export function DescribeTag(): JSX.Element | null {
  const tag = tagging.describing.value;
  return tag ? <Describe key={tag.id} tag={tag} /> : null;
}

/** The question before a tag for images or videos goes on files of the other kind by hand (board 59, Q4), or nothing. */
export function MediaQuestion(): JSX.Element | null {
  const ask = tagging.mediaAsk.value;
  if (!ask) return null;
  return (
    <Dialog
      title={t("tags.media.ask.title", { name: ask.tag.name })}
      confirm={t("tags.media.ask.add")}
      cancel={t("tags.media.ask.cancel")}
      onConfirm={() => ask.answer(true)}
      onCancel={() => ask.answer(false)}
    >
      <p>{t(`tags.media.ask.${ask.media}`, { name: ask.tag.name, count: ask.count })}</p>
    </Dialog>
  );
}

/** Where a right click on a tag opens its menu. */
export function onTagContextMenu(tag: number): (event: MouseEvent) => void {
  return (event) => {
    event.preventDefault();
    tagging.openMenu({ tag }, pointOf(event));
  };
}
