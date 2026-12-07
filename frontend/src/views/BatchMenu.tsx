// The menu of a batch (design board 36), in the sidebar and in the Batches
// tab (board 52): open it here or in a new tab, rename its label or clear it.

import type { JSX } from "preact";
import type { Batch } from "../api";
import { run, type CommandId } from "../commands";
import { t } from "../i18n";
import type { Point } from "../ui";
import * as src from "../sources";
import { showBatch } from "../tabs";
import type { MenuEntry } from "../ui";
import { commandItem } from "./commandLines";
import { MenuAt } from "./MenuAt";

/** What the menu runs: the commands of a batch (commands.ts). */
export type BatchCommand = CommandId<"batch">;

/** The items, in the order of the board; Clear only for a labelled batch. */
const items = (on: src.BatchTarget): MenuEntry<BatchCommand>[] => [
  commandItem("batch", "open", { active: true }, on),
  commandItem("batch", "openTab", {}, on),
  "-",
  commandItem("batch", "rename", {}, on),
  commandItem("batch", "clear", {}, on),
];

export interface BatchMenuAtProps {
  batch: Batch;
  at: Point;
  /** How the screen the menu is on opens a batch: here, in a new tab, or to rename its label. */
  onOpen: (how: src.BatchOpen) => void;
  onClose: () => void;
}

/** A batch's menu at a point. A press outside closes it. */
export function BatchMenuAt({ batch, at, onOpen, onClose }: BatchMenuAtProps): JSX.Element {
  const on: src.BatchTarget = { batch, open: onOpen };
  return (
    <MenuAt
      at={at}
      label={t("sources.batch.menu", { name: src.batchName(batch) })}
      items={items(on)}
      onSelect={(command) => run("batch", command, on)}
      onClose={onClose}
    />
  );
}

/** Opens a batch from the sidebar: in the tab, in a new tab, or with the cursor in its label's field. */
function openFrom(b: Batch, how: src.BatchOpen): void {
  if (how === "here") src.open(b);
  else if (how === "newTab") void showBatch(b);
  else src.rename(b);
}

/** The open menu of a batch in the sidebar, or nothing. */
export function BatchMenu(): JSX.Element | null {
  const open = src.menu.value;
  if (!open) return null;
  return (
    <BatchMenuAt batch={open.batch} at={open.at} onOpen={(how) => openFrom(open.batch, how)} onClose={src.closeMenu} />
  );
}
