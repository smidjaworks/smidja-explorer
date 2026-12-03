// "Choose tags" (board 89): a popover opened from the menu of the
// sidebar's "Tags in this view" to find tags and add them to those shown
// first, untick them or put them in order (a drag with its drop line, or
// Ctrl+Shift+Up and Down as on a pin); to say what follows them
// (the most used here, or nothing); and to tick the kinds among the most
// used. The medium is not offered: it has its own section. The same
// choices as Settings › Tags, nearer at hand; each takes effect at once and
// is kept. "Add a tag" in Settings is its first part alone. The only markup
// written here is layout.

import type { JSX, RefObject } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import type { Tag, TagKind } from "../api";
import { t } from "../i18n";
import { KIND_ICONS, KINDS, kindOf } from "../kinds";
import * as set from "../settings";
import { pinKeyFor } from "../pins";
import { openSettings } from "../tabs";
import * as show from "../tagdisplay";
import * as tagging from "../tagging";
import {
  Button,
  Checkbox,
  Field,
  Heading,
  Icon,
  pointOf,
  Popover,
  SegmentedControl,
  sideOfMiddle,
  type Point,
} from "../ui";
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
  /** Its position among the chosen tags. */
  index: number;
  /** The drop line is drawn above it: a drop would put the tag dragged here. */
  lineAbove: boolean;
  drag: ChosenDrag;
  onKey: (event: KeyboardEvent, tag: number) => void;
}

/** A drag among the chosen tags: the tag dragged, the drop line, and what the rows hand it. */
export interface ChosenDrag {
  line: number | null;
  start: (tag: number) => void;
  over: (event: DragEvent, index: number) => void;
  drop: (event: DragEvent) => void;
  end: () => void;
}

/** The drop line a drag over the row at `index` shows: above it in its top half, under it in the bottom. */
function lineAt(event: DragEvent, index: number): number {
  const row = event.currentTarget instanceof Element ? event.currentTarget.getBoundingClientRect() : null;
  return row && sideOfMiddle(row, pointOf(event), "y") > 0 ? index + 1 : index;
}

/** The drag among the chosen tags: the drop line follows the pointer, a drop moves the tag dragged to it. */
function useChosenDrag(): ChosenDrag {
  const [dragged, setDragged] = useState<number | null>(null);
  const [line, setLine] = useState<number | null>(null);
  const end = (): void => {
    setDragged(null);
    setLine(null);
  };
  return {
    line,
    start: setDragged,
    over: (event, index) => {
      if (dragged === null) return;
      event.preventDefault();
      setLine(lineAt(event, index));
    },
    drop: (event) => {
      event.preventDefault();
      if (dragged !== null && line !== null) void show.placePinned(dragged, line);
      end();
    },
    end,
  };
}

/** One chosen tag, ticked, with its kind's icon: unticking takes it off; a drag or Ctrl+Shift+Up and Down move it. */
function ChosenRow({ tag, index, lineAbove, drag, onKey }: ChosenRowProps): JSX.Element {
  return (
    <>
      {lineAbove ? <div class="ap-drop-line" /> : null}
      <div
        class="choosetags__chosen"
        data-tag={tag.id}
        draggable
        onDragStart={() => drag.start(tag.id)}
        onDragEnd={drag.end}
        onDragOver={(e) => drag.over(e, index)}
        onDrop={drag.drop}
        onKeyDown={(e) => onKey(e, tag.id)}
      >
        <Checkbox aria-label={tag.name} checked onChange={() => void show.togglePin(tag.id)} />
        <Icon name={KIND_ICONS[kindOf(tag.type)]} />
        <span class="choosetags__name">{tag.name}</span>
      </div>
    </>
  );
}

/** Ctrl+Shift+Up and Down on a chosen tag, as on a pin: the keys that move it, with the focus kept on it. */
function useMoveByKey(): {
  list: RefObject<HTMLDivElement | null>;
  onKey: (event: KeyboardEvent, tag: number) => void;
} {
  const list = useRef<HTMLDivElement>(null);
  const refocus = useRef<number | null>(null);
  useLayoutEffect(() => {
    const tag = refocus.current;
    if (tag !== null) list.current?.querySelector<HTMLElement>(`[data-tag="${tag}"] input`)?.focus();
  });
  const onKey = (event: KeyboardEvent, tag: number): void => {
    const key = pinKeyFor(event);
    if (key !== "up" && key !== "down") return;
    event.preventDefault();
    refocus.current = tag;
    void show.movePinnedBy(tag, key === "up" ? -1 : 1).then(() => (refocus.current = null));
  };
  return { list, onKey };
}

/** The chosen tags, in their order: the order they come first in, changed by a drag or the keys. */
function ChosenTags(): JSX.Element | null {
  const drag = useChosenDrag();
  const { list, onKey } = useMoveByKey();
  const tags = show.pinned().flatMap((id) => tagging.tagById(id) ?? []);
  if (tags.length === 0) return null;
  return (
    <>
      <Heading level={3} flush title={t("tags.choose.first")} />
      <div class="choosetags__list" ref={list}>
        {tags.map((tag, i) => (
          <ChosenRow key={tag.id} tag={tag} index={i} lineAbove={drag.line === i} drag={drag} onKey={onKey} />
        ))}
        {drag.line === tags.length ? <div class="ap-drop-line" /> : null}
      </div>
      <span class="hint">{t("tags.choose.order")}</span>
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
