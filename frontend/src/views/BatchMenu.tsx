// The menu of a batch in the sidebar (design board 36): open it here or in a
// new tab, rename its label or clear it.

import type { JSX } from "preact";
import type { Batch } from "../api";
import { t } from "../i18n";
import * as src from "../sources";
import { showBatch } from "../tabs";
import { Menu, type MenuEntry } from "../ui";
import { Popover } from "./Popover";

type BatchCommand = "open" | "openTab" | "rename" | "clear";

/** The items, in the order of the board; Clear only for a labelled batch. */
const items = (b: Batch): MenuEntry<BatchCommand>[] => [
  { value: "open", label: t("sources.menu.open"), active: true },
  { value: "openTab", label: t("sources.menu.openTab") },
  "-",
  { value: "rename", label: t("sources.menu.rename") },
  { value: "clear", label: t("sources.menu.clear"), disabled: b.label === "" },
];

function choose(b: Batch, command: BatchCommand): void {
  src.closeMenu();
  if (command === "open") src.open(b);
  else if (command === "openTab") void showBatch(b);
  else if (command === "rename") src.rename(b);
  else void src.clearLabel(b);
}

/** The open menu of a batch, or nothing. A press outside closes it. */
export function BatchMenu(): JSX.Element | null {
  const open = src.menu.value;
  if (!open) return null;
  return (
    <Popover at={open.at} onClose={src.closeMenu}>
      <Menu
        autoFocus
        aria-label={t("sources.batch.menu", { name: src.batchName(open.batch) })}
        items={items(open.batch)}
        onSelect={(command) => choose(open.batch, command)}
        onClose={src.closeMenu}
      />
    </Popover>
  );
}
