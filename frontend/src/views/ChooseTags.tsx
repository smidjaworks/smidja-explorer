// "Choose tags" (board 89): a popover opened from the menu of the
// sidebar's "Tags in this view" to find tags and add them to those shown
// first, untick them or drag them into order; to say what follows them
// (the most used here, or nothing); and to tick the kinds among the most
// used. The medium is not offered: it has its own section. The same
// choices as Settings › Tags, nearer at hand; each takes effect at once and
// is kept. "Add a tag" in Settings is its first part alone. The only markup
// written here is layout.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import type { Tag, TagKind } from "../api";
import { t } from "../i18n";
import { KIND_ICONS, KINDS, kindOf } from "../kinds";
import * as set from "../settings";
import { openSettings } from "../tabs";
import * as show from "../tagdisplay";
import * as tagging from "../tagging";
import { Button, Checkbox, Field, Heading, Icon, Popover, SegmentedControl, type Point } from "../ui";
import { kindName } from "./kindText";

/** Where a popover opens: under the element, at its left edge; null without one. */
export function under(el: Element | null): Point | null {
  if (!el) return null;
  const box = el.getBoundingClientRect();
  return { x: box.left, y: box.bottom + 4 };
}

/** Opens Settings › Tags at a kind's row: the row is brought into sight and its first choice focused. */
export function openKindSettings(kind: TagKind | null): void {
  set.section.value = "tags";
  show.focusKind.value = kind;
  openSettings();
}

/** The kinds that can be among the most used: every one but the medium. */
export const LISTED_KINDS: readonly TagKind[] = KINDS.filter((k) => k !== "medium");

/** How many tags the find lists. */
const FOUND = 6;

/** A field to find a tag by its name or another name, and the tags found, ticked to show them first. */
function TagFinder(): JSX.Element {
  const [text, setText] = useState("");
  const found = tagging.offered(text, tagging.vocabulary.value, new Set(show.pinned()), FOUND);
  return (
    <>
      <Field
        search
        aria-label={t("tags.choose.find")}
        placeholder={t("tags.choose.find")}
        value={text}
        onChange={setText}
      />
      {text.trim() === "" ? null : (
        <div class="choosetags__list" role="group" aria-label={t("tags.choose.found")}>
          {found.length === 0 ? <span class="hint">{t("tags.choose.none")}</span> : null}
          {found.map((tag) => (
            <Checkbox key={tag.id} label={tag.name} checked={false} onChange={() => void show.togglePin(tag.id)} />
          ))}
        </div>
      )}
    </>
  );
}

export interface ChosenRowProps {
  tag: Tag;
  /** The chosen tag being dragged, if any. */
  dragged: number | null;
  onDrag: (tag: number | null) => void;
}

/** One chosen tag, ticked, with its kind's icon: unticking takes it off; a drag onto another moves it there. */
function ChosenRow({ tag, dragged, onDrag }: ChosenRowProps): JSX.Element {
  const drop = (e: DragEvent): void => {
    e.preventDefault();
    if (dragged !== null) void show.movePinned(dragged, tag.id);
    onDrag(null);
  };
  return (
    <div
      class="choosetags__chosen"
      draggable
      onDragStart={() => onDrag(tag.id)}
      onDragEnd={() => onDrag(null)}
      onDragOver={(e) => e.preventDefault()}
      onDrop={drop}
    >
      <Checkbox aria-label={tag.name} checked onChange={() => void show.togglePin(tag.id)} />
      <Icon name={KIND_ICONS[kindOf(tag.type)]} />
      <span class="choosetags__name">{tag.name}</span>
      <span class="choosetags__drag">{t("tags.choose.drag")}</span>
    </div>
  );
}

/** The chosen tags, in their order: the order they come first in. */
function ChosenTags(): JSX.Element | null {
  const [dragged, setDragged] = useState<number | null>(null);
  const tags = show.pinned().flatMap((id) => tagging.tagById(id) ?? []);
  if (tags.length === 0) return null;
  return (
    <>
      <Heading level={3} flush title={t("tags.choose.first")} />
      <div class="choosetags__list">
        {tags.map((tag) => (
          <ChosenRow key={tag.id} tag={tag} dragged={dragged} onDrag={setDragged} />
        ))}
      </div>
    </>
  );
}

/** What follows the chosen tags, saved at once; Settings › Tags shows the same. */
export function FillChoice(): JSX.Element {
  return (
    <SegmentedControl
      aria-label={t("tags.choose.then.label")}
      options={[
        { value: "top", label: t("tags.choose.then.top", { count: show.MOST_USED }) },
        { value: "none", label: t("tags.choose.then.none") },
      ]}
      value={show.fill()}
      onChange={(next) => void show.setFill(next)}
    />
  );
}

export interface KindCheckProps {
  kind: TagKind;
}

/** Whether a kind is among the most used, with its icon and name, saved at once; Settings › Tags shows the same. */
export function KindCheck({ kind }: KindCheckProps): JSX.Element {
  return (
    <Checkbox
      aria-label={t("settings.tags.sidebarOf", { kind: kindName(kind) })}
      checked={show.amongMostUsed(show.display(), kind)}
      onChange={(on) => void show.setAmongMostUsed(kind, on)}
    >
      <span class="choosetags__kindname">
        <Icon name={KIND_ICONS[kind]} />
        {kindName(kind)}
      </span>
    </Checkbox>
  );
}

/** Each kind but the medium, ticked when among the most used. */
function KindChecks(): JSX.Element {
  return (
    <>
      <Heading level={3} flush title={t("tags.choose.kinds")} />
      <div class="choosetags__kinds">
        {LISTED_KINDS.map((kind) => (
          <KindCheck key={kind} kind={kind} />
        ))}
      </div>
      <span class="hint">{t("tags.choose.medium")}</span>
    </>
  );
}

export interface ChooseTagsPopoverProps {
  at: Point;
  onClose: () => void;
}

/** "Choose tags": what comes first, what fills the rest, and the way to Settings › Tags. */
export function ChooseTagsPopover({ at, onClose }: ChooseTagsPopoverProps): JSX.Element {
  const more = (): void => {
    onClose();
    openKindSettings(null);
  };
  const footer = (
    <Button size="sm" variant="plain" onClick={more}>
      {t("tags.choose.more")}
    </Button>
  );
  return (
    <Popover
      title={t("tags.choose.title")}
      width={360}
      at={at}
      onClose={onClose}
      closeLabel={t("tags.choose.close")}
      footer={footer}
      autoFocus
    >
      <div class="choosetags">
        <TagFinder />
        <ChosenTags />
        <Heading level={3} flush title={t("tags.choose.then")} />
        <FillChoice />
        <KindChecks />
      </div>
    </Popover>
  );
}

/** "Add a tag" in Settings › Tags: the find alone. */
export function PinPopover({ at, onClose }: ChooseTagsPopoverProps): JSX.Element {
  return (
    <Popover
      title={t("tags.pin.title")}
      width={320}
      at={at}
      onClose={onClose}
      closeLabel={t("tags.choose.close")}
      autoFocus
    >
      <div class="choosetags">
        <TagFinder />
      </div>
    </Popover>
  );
}
