// The UI's calls to Go: the export and the import (board 43, ADR 0046 §4, §5).
// Only the files of this folder talk to Go (ADR 0019).

import { ExchangeProgress as ExchangeEvent } from "../../bindings/events";
import type {
  Exchange,
  ExportHeader as ExportHeaderDTO,
  ExportPlan,
  ExportRoot,
  LastExport,
  RootChoice,
  UnmatchedFile as UnmatchedFileDTO,
} from "../../bindings/reflib/internal/api/models";
import * as ExportService from "../../bindings/reflib/internal/app/feature/exchanges/exportservice";
import * as UndoService from "../../bindings/reflib/internal/app/feature/undo/undoservice";
import { on } from "./internal";
import { undo, type UndoResult } from "./undo";

export type { Exchange, ExportPlan, ExportRoot, LastExport, RootChoice };
/** What an export holds, and where each of its folders is here (empty when not found). */
export interface ExportHeader extends Omit<ExportHeaderDTO, "roots"> {
  roots: ExportRoot[];
}
/** A file the last import did not match: why, and what it carried. */
export interface UnmatchedFile extends Omit<UnmatchedFileDTO, "collections"> {
  collections: string[];
}

/** What an export of the library, or of one collection (not 0), would hold, and where it goes by default. */
export const exportPlan = (collection: number): Promise<ExportPlan> => ExportService.ExportPlan(collection);
/** Starts the export into the folder under the name; its progress arrives with onExchange. */
export const startExport = (collection: number, folder: string, name: string): Promise<void> =>
  ExportService.Export(collection, folder, name);
/** The last export of the library; an empty path when there is none. */
export const lastExport = (): Promise<LastExport> => ExportService.LastExport();
/** Asks for an export to import with the dialog of the system. Empty means cancelled. */
export const pickExport = (title: string, filter: string): Promise<string> => ExportService.PickExport(title, filter);
/** The export the start-up window chose to fill this new library from, once; empty when there is none. */
export const pendingImport = (): Promise<string> => ExportService.PendingImport();
/** What an export holds, and where its folders are on this computer. */
export async function exportHeader(path: string): Promise<ExportHeader> {
  const h = await ExportService.ReadHeader(path);
  return { ...h, roots: h.roots ?? [] };
}
/** Starts the import of an export, each of its folders where it is here; an empty path leaves one out. */
export const startImport = (path: string, roots: readonly RootChoice[]): Promise<void> =>
  ExportService.Import(path, [...roots]);
/** The export or import that runs or ran last. */
export const exchange = (): Promise<Exchange> => ExportService.Exchange();
/** Stops it: a stopped export leaves no file, a stopped import keeps what it wrote as one step. */
export const stopExchange = (): Promise<void> => ExportService.StopExchange();
/** The files the last import did not match, up to limit. */
export const unmatched = (limit: number): Promise<UnmatchedFile[]> =>
  ExportService.Unmatched(limit).then((u) => (u ?? []).map((f) => ({ ...f, collections: f.collections ?? [] })));
/** Imports the files the last import did not match, again. */
export const lookAgain = (): Promise<void> => ExportService.LookAgain();
/** Writes the list of them where the owner picks; the path, empty when cancelled. */
export const saveUnmatched = (title: string, name: string): Promise<string> => ExportService.SaveUnmatched(title, name);
/** Shows the last export in Explorer. */
export const revealExport = (): Promise<void> => ExportService.RevealExport();
/** Undoes the step, when it is still the one Ctrl+Z undoes, and says what that did; null when it was not. */
export async function undoStep(step: number): Promise<UndoResult | null> {
  const hist = await UndoService.History(1);
  return hist.undo.id === step ? undo() : null;
}
/** Calls back on every exchange.progress event. Returns the function that stops it. */
export const onExchange = (fn: (now: Exchange) => void): (() => void) => on(ExchangeEvent, fn);
