// What is done with one tag (design board 27): its menu, opened on a tag in
// the sidebar and on a file, and the dialog that edits its description. The
// only markup written here is layout.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import type { Tag } from "../api";
import { t } from "../i18n";
import * as s from "../state";
import * as tagging from "../tagging";
import { Dialog, Field, Menu, type MenuEntry } from "../ui";
import { Placed } from "./ContextMenu";

type TagCommand = "filter" | "describe";

/** The items: the filter by the tag, on or off, and the description. */
function items(tag: number): MenuEntry<TagCommand>[] {
  const filtered = s.filter.value.tags.includes(tag);
  return [
    { value: "filter", label: t(filtered ? "tags.menu.unfilter" : "tags.menu.filter"), active: true },
    "-",
    { value: "describe", label: t("tags.menu.describe") },
  ];
}

function choose(tag: number, command: TagCommand): void {
  tagging.closeMenu();
  if (command === "filter") s.toggleTagFilter(tag);
  else {
    const known = tagging.tagById(tag);
    if (known) tagging.describe(known);
  }
}

/** The open menu of a tag, or nothing. A press outside closes it. */
export function TagMenu(): JSX.Element | null {
  const open = tagging.menu.value;
  if (!open) return null;
  const outside = (event: MouseEvent): void => {
    if (event.target !== event.currentTarget) return;
    event.preventDefault();
    tagging.closeMenu();
  };
  return (
    <div class="overlay" onMouseDown={outside} onContextMenu={outside}>
      <Placed at={open.at}>
        <Menu
          autoFocus
          aria-label={t("tags.menu.label", { name: tagging.tagById(open.tag)?.name ?? "" })}
          items={items(open.tag)}
          onSelect={(command) => choose(open.tag, command)}
          onClose={tagging.closeMenu}
        />
      </Placed>
    </div>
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
      onClose={tagging.stopDescribing}
    >
      <div class="tag-describe">
        <Field multiline aria-label={t("tags.describe.label")} value={text} onChange={setText} />
        <p class="tag-describe__hint">{t("tags.describe.hint")}</p>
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
