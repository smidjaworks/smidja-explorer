// What is done with one tag (design boards 27, 32 and 59): its menu, opened on a tag in
// the sidebar and on a file, the dialog that edits its description, and the
// question before a tag for images or videos goes on the other kind by
// hand. The only markup written here is layout.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import type { Tag, TagMedia } from "../api";
import { handle, isCommand, run, type CommandId } from "../commands";
import { t } from "../i18n";
import * as filtering from "../filtering";
import * as ask from "../describeask";
import { findImagesFor, openTags } from "../tabs";
import * as show from "../tagdisplay";
import * as tagging from "../tagging";
import * as scoring from "../tagscoring";
import { Dialog, Field, pointOf, type MenuEntry, type MenuItem } from "../ui";
import * as ctx from "../tagcontext";
import { commandItem, type LineLook } from "./commandLines";
import { MenuAt } from "./MenuAt";
import { isUndoCommand, runUndo, undoItems, type UndoCommand } from "./menuParts";
import { pictureHandlers, pictureItem } from "./TagPictureMenu";

/** What the menu runs: the commands of a tag (commands.ts), a pick of "Applies to", and undo's. */
type TagCommand = CommandId<"tag"> | `media:${TagMedia}` | UndoCommand;

/** What each line does to the tag; the filter's line says which way it goes. */
handle("tag", {
  about: ({ tag, at }) => ctx.openAbout(tag, at),
  filter: {
    run: ({ tag }) => filtering.toggleTagFilter(tag, true),
    label: ({ tag }) => t(filtering.filter.value.tags.includes(tag) ? "tags.menu.unfilter" : "tags.menu.filter"),
  },
  find: ({ tag }) => findImagesFor(tag),
  describePictures: ({ tag }) => ask.askTag(tag),
  describe: ({ tag }) => {
    const known = tagging.tagById(tag);
    if (known) tagging.describe(known);
  },
  ...pictureHandlers,
  manage: ({ tag }) => openTags(tag),
  pin: ({ tag }) => void show.togglePin(tag),
  out: ({ tag }) => void show.toggleLeftOut(tag),
});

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

/** Choose a picture…, or Picture › once the tag has one of the owner's (board 230). */
function pictureEntry(on: tagging.TagTarget): MenuEntry<TagCommand>[] {
  const known = tagging.tagById(on.tag);
  return known ? pictureItem(known, on.at) : [];
}

/** The items: undo's three (board 42), About this tag (board 111), the filter by the tag, on or off, the description, the picture, the tag manager on the tag, shown first in the sidebar or not, left out of the most used or not (board 89), and which files it applies to. */
function items(on: tagging.TagTarget): MenuEntry<TagCommand>[] {
  const line = (id: CommandId<"tag">, look?: LineLook): MenuItem<CommandId<"tag">> => commandItem("tag", id, look, on);
  return [
    ...undoItems(),
    line("about"),
    line("filter", { active: true }),
    ...(scoring.shown() ? [line("find")] : []), // board 27, while an image similarity model is in use
    ...(ask.inUse() ? [line("describePictures")] : []), // board 97, while a description model is in use
    "-",
    line("describe"),
    ...pictureEntry(on),
    line("manage"),
    { ...line("pin"), checked: show.isPinned(on.tag), toggle: true },
    { ...line("out"), checked: show.isLeftOut(on.tag), toggle: true },
    mediaMenu(on.tag),
  ];
}

/** The media a command of "Applies to" names; undefined for any other command. */
const mediaIn = (command: TagCommand): TagMedia | undefined => tagging.MEDIA.find((m) => command === `media:${m}`);

/** Runs what was chosen: one of undo's entries, a pick of "Applies to", or a command of the tag. */
function choose(on: tagging.TagTarget, command: TagCommand): void {
  const media = mediaIn(command);
  if (isUndoCommand(command)) runUndo(command);
  else if (media) void tagging.setMedia(on.tag, media);
  else if (isCommand("tag", command)) run("tag", command, on);
}

/** The open menu of a tag, or nothing. A press outside closes it. */
export function TagMenu(): JSX.Element | null {
  const open = tagging.menu.value;
  if (!open) return null;
  return (
    <MenuAt
      at={open.at}
      label={t("tags.menu.label", { name: tagging.tagById(open.tag)?.name ?? "" })}
      items={items(open)}
      onSelect={(command) => choose(open, command)}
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
