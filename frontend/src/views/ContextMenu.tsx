// The context menu: on a file or a folder, and on the empty part of the
// folder. It floats over everything; a press anywhere else closes it.

import type { ComponentChildren, JSX } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import * as act from "../actions";
import { t } from "../i18n";
import { placeInside, type Point } from "../popup";
import { allowDelete } from "../settings";
import { Menu, type MenuEntry } from "../ui";

type MenuCommand = "open" | "reveal" | "copyPath" | "refresh" | "delete" | "tags";

export interface PlacedProps {
  /** Where it was asked for: the pointer. */
  at: Point;
  children: ComponentChildren;
}

/** Last in the menu, and only while deleting is switched on and a file is selected. */
function deleteItems(): MenuEntry<MenuCommand>[] {
  if (!allowDelete() || act.selectedFiles().length === 0) return [];
  return ["-", { value: "delete", label: t("action.recycle"), hint: t("key.delete"), danger: true }];
}

/** Tags, while a file is selected. */
function tagItems(): MenuEntry<MenuCommand>[] {
  if (act.selectedFiles().length === 0) return [];
  return ["-", { value: "tags", label: t("tags.title"), hint: t("key.tag") }];
}

/** On a file or a folder: what the selection bar offers, and Open. */
function entryItems(): MenuEntry<MenuCommand>[] {
  return [
    { value: "open", label: t("action.open"), hint: t("key.open"), active: true },
    { value: "reveal", label: t("action.reveal") },
    { value: "copyPath", label: t("action.copyPath"), hint: t("key.copyPath") },
    ...tagItems(),
    ...deleteItems(),
  ];
}

/** On the empty part: the open folder itself. */
function folderItems(): MenuEntry<MenuCommand>[] {
  return [
    { value: "reveal", label: t("action.reveal") },
    { value: "copyPath", label: t("action.copyFolderPath"), hint: t("key.copyPath") },
    "-",
    { value: "refresh", label: t("action.refresh"), hint: t("key.refresh") },
  ];
}

/** Takes the menu away and gives the keyboard back to the list of files. */
function close(): void {
  act.closeMenu();
  document.querySelector<HTMLElement>(".files [tabindex]")?.focus();
}

function choose(command: MenuCommand): void {
  close();
  if (command === "open") act.openTarget();
  else act.run(command);
}

/** Puts its children at a point, moved as far as needed to be on screen whole. */
export function Placed({ at, children }: PlacedProps): JSX.Element {
  const box = useRef<HTMLDivElement>(null);
  const [corner, setCorner] = useState<Point>(at);
  useLayoutEffect(() => {
    const size = box.current!.getBoundingClientRect();
    setCorner(placeInside(at, size, { width: window.innerWidth, height: window.innerHeight }));
  }, [at]);
  return (
    <div class="overlay__box" ref={box} style={{ left: `${corner.x}px`, top: `${corner.y}px` }}>
      {children}
    </div>
  );
}

/** The open context menu, or nothing. */
export function ContextMenu(): JSX.Element | null {
  const open = act.menu.value;
  if (!open) return null;
  const onEntry = open.on === "entry";
  const outside = (event: MouseEvent): void => {
    if (event.target !== event.currentTarget) return;
    event.preventDefault();
    close();
  };
  return (
    <div class="overlay" onMouseDown={outside} onContextMenu={outside}>
      <Placed at={open.at}>
        <Menu
          autoFocus
          aria-label={t(onEntry ? "menu.entry.label" : "menu.folder.label")}
          items={onEntry ? entryItems() : folderItems()}
          onSelect={choose}
          onClose={close}
        />
      </Placed>
    </div>
  );
}
