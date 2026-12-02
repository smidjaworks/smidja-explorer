// The pins at the top of the sidebar (design board 34): a row per folder or
// file the owner pinned, in their order, under a heading that folds: a
// section drawn as a level 3 Disclosure (board 65), since the whole of it,
// heading too, takes a drop. A drag
// onto the section pins what is dragged where the drop line is, and a pin
// dragged within it moves; files from Explorer reach Go by the window's
// drop, which reads data-drop-pin. Its keys work while a pin has the focus.

import type { JSX } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import type { Pin } from "../api";
import * as drag from "../dragging";
import * as folds from "../folds";
import { t, textFor } from "../i18n";
import * as pm from "../pinmenu";
import * as pins from "../pins";
import * as s from "../state";
import { Field, SidebarRow, type SidebarRowProps } from "../ui";
import { cx } from "../ui/cx";
import { SidebarHeading } from "./SidebarHeading";

export interface PinRowsProps {
  list: readonly Pin[];
}

export interface PinLineProps {
  pin: Pin;
  /** Its position, which a drop on it is worked out from. */
  index: number;
}

export interface PinNameFieldProps {
  pin: Pin;
}

/** The type a pin dragged within the section travels under. */
const PIN_TYPE = "application/x-reflib-pin";

/** The position a drag over the section would drop at: by the row under the pointer, else the end. */
function lineAt(event: DragEvent, count: number): number {
  const row = event.target instanceof Element ? event.target.closest<HTMLElement>("[data-pin-index]") : null;
  if (!row) return count;
  const box = row.getBoundingClientRect();
  return pins.dropAt(Number(row.dataset["pinIndex"]), box.top, box.height, event.clientY);
}

/** A drag over the section: a pin, items of the app or files from Explorer show the drop line, and a folded section opens. */
function onOver(event: DragEvent, count: number): void {
  const ours = pins.dragged.value !== null || drag.carriedItems() !== null;
  if (!ours && !(event.dataTransfer?.types.includes("Files") ?? false)) return;
  event.preventDefault();
  drag.hint.value = null;
  if (event.dataTransfer) event.dataTransfer.dropEffect = pins.dragged.value !== null ? "move" : "copy";
  pins.dropLine.value = lineAt(event, count);
}

/** The pointer left the section, not for a place inside it. */
function onLeave(event: DragEvent): void {
  const { currentTarget: place, relatedTarget: to } = event;
  if (place instanceof Node && to instanceof Node && place.contains(to)) return;
  pins.dropLine.value = null;
}

/** A drop on the section. Files from Explorer are left to the window's drop. */
function onDrop(event: DragEvent, count: number): void {
  const items = drag.carriedItems();
  const line = pins.dropLine.value ?? count;
  if (pins.dragged.value === null && items === null) {
    pins.endDrag();
    return;
  }
  event.preventDefault();
  drag.end();
  void pins.dropOn(line, items);
}

/** The pinned folders and files; the hint until the first pin; nothing once every pin was taken off. */
export function Pins(): JSX.Element | null {
  const list = pins.list.value;
  if (list.length === 0 && pins.used.value) return null;
  const line = pins.dropLine.value;
  const open = !folds.isFolded("pins") || line !== null;
  return (
    <section
      class={cx("ap-disclosure ap-disclosure--l3 pins", open && "is-open")}
      aria-label={t("pins.title")}
      data-file-drop-target=""
      data-drop-pin={String(line ?? list.length)}
      onDragOver={(e) => onOver(e, list.length)}
      onDragLeave={onLeave}
      onDrop={(e) => onDrop(e, list.length)}
    >
      <SidebarHeading heading="pins" title={t("pins.title")} />
      {open ? (
        <div class="ap-disclosure__body">
          <PinRows list={list} />
        </div>
      ) : null}
    </section>
  );
}

/** The rows of the pins with the drop line where a drop would go, or the hint while there is no pin. */
function PinRows({ list }: PinRowsProps): JSX.Element {
  const line = pins.dropLine.value;
  return (
    <div class="pins__rows">
      {list.length === 0 ? <p class="pins__hint">{t("pins.hint")}</p> : null}
      {list.map((pin, i) => (
        <PinLine key={pin.id} pin={pin} index={i} />
      ))}
      {line === list.length ? <div class="pins__drop" /> : null}
    </div>
  );
}

/** What a key does on a pin with the focus: rename, move, unpin, or the focus to the row above or below. */
function onPinKey(event: KeyboardEvent, pin: Pin): void {
  const key = pins.pinKeyFor(event);
  if (key === undefined) return;
  event.preventDefault();
  if (key === "previous" || key === "next") focusBeside(event.currentTarget, key === "next" ? 1 : -1);
  else if (key === "rename") pins.renaming.value = pin.id;
  else if (key === "unpin") void pins.unpin(pin);
  else void pins.moveBy(pin, key === "up" ? -1 : 1);
}

/** Moves the focus to the row of the pin above or below. */
function focusBeside(line: EventTarget | null, by: -1 | 1): void {
  if (!(line instanceof HTMLElement)) return;
  const lines = Array.from(line.parentElement?.querySelectorAll<HTMLElement>(".pins__line") ?? []);
  lines[lines.indexOf(line) + by]?.querySelector("button")?.focus();
}

/** What the row of a pin whose target is gone says at its right: not connected, or not found. */
function awayNote(pin: Pin): Pick<SidebarRowProps, "note"> {
  if (!pm.isAway(pin)) return {};
  return { note: textFor(`tree.away.${pin.away}`) ?? t("tree.away.folder") };
}

/** The tint of the row's icon, for a pin not in ink. */
function tinted(pin: Pin): Pick<SidebarRowProps, "tint"> {
  const tint = pins.tintOf(pin);
  return tint === "ink" ? {} : { tint };
}

/** A pin dragged within the section starts. */
function startDrag(event: DragEvent, pin: Pin): void {
  pins.dragged.value = pin.id;
  event.dataTransfer?.setData(PIN_TYPE, String(pin.id));
  if (event.dataTransfer) event.dataTransfer.effectAllowed = "move";
}

/** One pin: a click opens it, a middle click opens it in a new tab, a right click its menu; the drop line above it while a drop would go there. */
function PinLine({ pin, index }: PinLineProps): JSX.Element {
  if (pins.renaming.value === pin.id) return <PinNameField pin={pin} />;
  return (
    <>
      {pins.dropLine.value === index ? <div class="pins__drop" /> : null}
      <div
        class="pins__line"
        data-pin-index={index}
        draggable
        onDragStart={(e) => startDrag(e, pin)}
        onDragEnd={pins.endDrag}
        onMouseDown={(e) => e.button === 1 && e.preventDefault()}
        onAuxClick={(e) => {
          if (e.button === 1) void pins.openInNewTab(pin);
        }}
        onKeyDown={(e) => onPinKey(e, pin)}
        onContextMenu={(e) => {
          e.preventDefault();
          pm.open(pin, { x: e.clientX, y: e.clientY });
        }}
      >
        <SidebarRow
          icon={pins.iconOf(pin)}
          label={pins.labelOf(pin)}
          title={pin.path}
          current={pins.isHere(pin, s.location.value)}
          muted={pm.isAway(pin)}
          onClick={() => void pins.open(pin)}
          {...tinted(pin)}
          {...awayNote(pin)}
        />
      </div>
    </>
  );
}

/** Enter keeps the name, Escape goes back; every key stays in the field. */
function onNameKey(event: KeyboardEvent, keep: () => void): void {
  event.stopPropagation();
  if (event.key === "Escape") {
    event.preventDefault();
    pins.cancelRename();
  } else if (event.key === "Enter") {
    event.preventDefault();
    keep();
  }
}

/** The pin's name as a field, with what renaming it does under it. Leaving the field keeps the name. */
function PinNameField({ pin }: PinNameFieldProps): JSX.Element {
  const [draft, setDraft] = useState<string>(pins.labelOf(pin));
  const box = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    const input = box.current?.querySelector("input");
    input?.focus();
    input?.select();
  }, []);
  const keep = (): void => void pins.finishRename(pin, draft);
  const hint = t(pin.kind === "dir" ? "pins.rename.hint.dir" : "pins.rename.hint.file", { name: pin.name });
  return (
    <div class="pins__rename" ref={box} onKeyDown={(e) => onNameKey(e, keep)} onFocusOut={keep}>
      <Field aria-label={t("pins.rename.label")} value={draft} spellcheck={false} hint={hint} onChange={setDraft} />
    </div>
  );
}
