// The bar of the files picked among files found (board 112): Find similar's
// and Palette like's results and a look-alike group's files. It is the
// browse grid's bar (FilesBar), from one file picked, with Show in Explorer
// for one; a screen's own button goes before Clear.

import type { ComponentChildren, JSX } from "preact";
import type { FileRow, SimilarFolder } from "../api";
import { findSimilarOf } from "../findsimilar";
import { t } from "../i18n";
import * as picked from "../pickedfiles";
import * as shellcalls from "../shellcalls";
import { FilesBar } from "./SelectionActions";

export interface FoundBarProps {
  /** The files picked, in the order found. */
  rows: readonly FileRow[];
  /** How many files the screen shows. */
  total: number;
  /** The scope's folder of Find similar from these files; none for the folder each file is in. */
  folder?: SimilarFolder | undefined;
  onClear: () => void;
  /** The screen's own buttons, before Clear. */
  children?: ComponentChildren;
}

/** The bar while files are picked; nothing while none is. */
export function FoundBar({ rows, total, folder, onClear, children }: FoundBarProps): JSX.Element | null {
  if (rows.length === 0) return null;
  const files = rows.map((r) => r.id);
  const one = rows.length === 1 ? rows[0] : undefined;
  return (
    <FilesBar
      summary={t("selection.count", { count: rows.length, total })}
      aria-label={t("selection.label")}
      files={files}
      rows={rows}
      onFindSimilar={() => void findSimilarOf(rows, folder)}
      onReveal={one ? () => void shellcalls.revealFile(one.id) : undefined}
      onCopyPath={() => void picked.copyPaths(files)}
      onClear={onClear}
    >
      {children}
    </FilesBar>
  );
}
