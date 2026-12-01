// The menu of a batch (design board 36), in the sidebar and in the Batches
// tab (board 52): open it here or in a new tab, rename its label or clear it.

import type { JSX } from "preact";
import type { Batch } from "../api";
import { t } from "../i18n";
import type { Point } from "../popup";
import * as src from "../sources";
import { showBatch } from "../tabs";
import { Menu, type MenuEntry } from "../ui";
import { Popover } from "./Popover";

export type BatchCommand = "open" | "openTab" | "rename" | "clear";

/** The items, in the order of the board; Clear only for a labelled batch. */
const items = (b: Batch): MenuEntry<BatchCommand>[] => [
  { value: "open", label: t("sources.menu.open"), active: true },
  { value: "openTab", label: t("sources.menu.openTab") },
  "-",
  { value: "rename", label: t("sources.menu.rename") },
  { value: "clear", label: t("sources.menu.clear"), disabled: b.label === "" },
];

export interface BatchMenuAtProps {
  batch: Batch;
  at: Point;
  onChoose: (command: BatchCommand) => void;
  onClose: () => void;
}

/** A batch's menu at a point. A press outside closes it. */
export function BatchMenuAt({ batch, at, onChoose, onClose }: BatchMenuAtProps): JSX.Element {
  return (
    <Popover at={at} onClose={onClose}>
      <Menu
        autoFocus
        aria-label={t("sources.batch.menu", { name: src.batchName(batch) })}
        items={items(batch)}
        onSelect={(command) => {
          onClose();
          onChoose(command);
        }}
        onClose={onClose}
      />
    </Popover>
  );
}

function choose(b: Batch, command: BatchCommand): void {
  if (command === "open") src.open(b);
  else if (command === "openTab") void showBatch(b);
  else if (command === "rename") src.rename(b);
  else void src.clearLabel(b);
}

/** The open menu of a batch in the sidebar, or nothing. */
export function BatchMenu(): JSX.Element | null {
  const open = src.menu.value;
  if (!open) return null;
  return (
    <BatchMenuAt batch={open.batch} at={open.at} onChoose={(c) => choose(open.batch, c)} onClose={src.closeMenu} />
  );
}
