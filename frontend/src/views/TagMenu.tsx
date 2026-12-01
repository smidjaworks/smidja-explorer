// What is done with one tag (design boards 27 and 32): its menu, opened on a tag in
// the sidebar and on a file, and the dialog that edits its description. The
// only markup written here is layout.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import type { Tag } from "../api";
import { t } from "../i18n";
import * as s from "../state";
import { findImagesFor, openTags } from "../tabs";
import * as tagging from "../tagging";
import * as scoring from "../tagscoring";
import { Dialog, Field, Menu, type MenuEntry } from "../ui";
import { isUndoCommand, runUndo, undoItems, type UndoCommand } from "./menuParts";
import { Popover } from "./Popover";

type TagCommand = "filter" | "find" | "describe" | "manage" | UndoCommand;

/** "Find images for this tag" (board 27), while an image similarity model is in use. */
const findItem = (): MenuEntry<TagCommand>[] => (scoring.shown() ? [{ value: "find", label: t("tagmatch.find") }] : []);

/** The items: undo's three (board 42), the filter by the tag, on or off, the description, and the tag manager on the tag. */
function items(tag: number): MenuEntry<TagCommand>[] {
  const filtered = s.filter.value.tags.includes(tag);
  return [
    ...undoItems(),
    { value: "filter", label: t(filtered ? "tags.menu.unfilter" : "tags.menu.filter"), active: true },
    ...findItem(),
    "-",
    { value: "describe", label: t("tags.menu.describe") },
    { value: "manage", label: t("tags.menu.manage") },
  ];
}

function choose(tag: number, command: TagCommand): void {
  tagging.closeMenu();
  if (isUndoCommand(command)) runUndo(command);
  else if (command === "filter") s.toggleTagFilter(tag, true);
  else if (command === "manage") openTags(tag);
  else if (command === "find") findImagesFor(tag);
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
    <Popover at={open.at} onClose={tagging.closeMenu}>
      <Menu
        autoFocus
        aria-label={t("tags.menu.label", { name: tagging.tagById(open.tag)?.name ?? "" })}
        items={items(open.tag)}
        onSelect={(command) => choose(open.tag, command)}
        onClose={tagging.closeMenu}
      />
    </Popover>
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

/** Where a right click on a tag opens its menu. */
export function onTagContextMenu(tag: number): (event: MouseEvent) => void {
  return (event) => {
    event.preventDefault();
    tagging.openMenu(tag, { x: event.clientX, y: event.clientY });
  };
}
