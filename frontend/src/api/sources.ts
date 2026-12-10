// The UI's calls to Go: sources: sites and batches (ADR 0043, board 36).
// Only the files of this folder talk to Go (ADR 0019).

import { SourcesChanged as SourcesChangedEvent } from "../../bindings/events";
import type { Batch, FileSource as FileSourceDTO, FoundBy, SiteCount } from "../../bindings/reflib/internal/api/models";
import * as SourceService from "../../bindings/reflib/internal/app/feature/origins/sourceservice";
import { on } from "./internal";

/** The site of the files whose sources were read and named none: "Not known". */
export const SITE_UNKNOWN = "-";
/** A batch: files saved close together, from one site, into one folder. */
export type { Batch };
/** An extension's claim of a file's source: which extension, the version that answered, its strongest claim capped (board 196). */
export type { FoundBy };
/** Where a file came from, and its batch. */
export interface FileSource extends Omit<FileSourceDTO, "sources" | "found" | "foundBy" | "batch"> {
  sources: NonNullable<FileSourceDTO["sources"]>;
  found: string[];
  foundBy: FoundBy[];
  batch: Batch | null;
}
/** Part of the batches, newest first, with how many there are. */
export interface BatchPage {
  batches: Batch[];
  total: number;
}
/** The sites files of the library came from, with their counts, "not known" last. */
export const sites = (): Promise<SiteCount[]> => SourceService.Sites().then((r) => r ?? []);
/** The batches newest first, from offset, at most limit (500 at most). */
export async function batches(offset: number, limit: number): Promise<BatchPage> {
  const page = await SourceService.Batches(offset, limit);
  return { batches: page.batches ?? [], total: page.total };
}
/** When a batch of the Batches tab started (board 52): local time, a week from Monday. */
export type BatchWhen = "all" | "today" | "week" | "month" | "year";
/** What the Batches tab is sorted by: the start, the site, the files, the label or folder. */
export type BatchSort = "date" | "site" | "files" | "name";
/** What the Batches tab lists: the find, the site (SITE_UNKNOWN for none, empty for every one), When and the sort. */
export interface BatchListQuery {
  find: string;
  site: string;
  when: BatchWhen;
  sort: BatchSort;
  ascending: boolean;
}
/** A month the batches of a list by date start in: its first moment, local time, and how many. */
export interface BatchMonth {
  startMs: number;
  batches: number;
}
/** A site with how many batches came from it; SITE_UNKNOWN with no name for none. */
export interface BatchSiteCount {
  site: string;
  name: string;
  batches: number;
}
/** What a list of batches counts: those picked, every one, by site, and by month while sorted by date. */
export interface BatchSummary {
  total: number;
  all: number;
  sites: BatchSiteCount[];
  months: BatchMonth[];
}
/** Counts the batches a query picks (board 52), once per query. */
export async function batchSummary(q: BatchListQuery): Promise<BatchSummary> {
  const got = await SourceService.BatchSummary(q);
  return { total: got.total, all: got.all, sites: got.sites ?? [], months: got.months ?? [] };
}
/** The batches a query picks, in its order, from offset, at most limit (500 at most). */
export const batchList = (q: BatchListQuery, offset: number, limit: number): Promise<Batch[]> =>
  SourceService.BatchList(q, offset, limit).then((r) => r ?? []);
/** A batch by its ID, for one shown that the list does not hold. Rejects with REASON_BATCH_UNKNOWN once a grouping replaced it. */
export const batch = (id: number): Promise<Batch> => SourceService.Batch(id);
/** The reason of a batch the library no longer has. */
export const REASON_BATCH_UNKNOWN = "batch_unknown";
/** Opens a web address, such as a file's post, in the system's browser; Go opens only http and https. */
export const openURL = (url: string): Promise<void> => SourceService.OpenURL(url);
/** Labels a batch; an empty label takes it off. A labelled batch is never split or merged again. */
export const setBatchLabel = (id: number, label: string): Promise<void> => SourceService.SetBatchLabel(id, label);
/** Where a file came from and its batch, for the viewer's panel. */
export async function fileSource(id: number): Promise<FileSource> {
  const got = await SourceService.FileSource(id);
  return {
    ...got,
    sources: got.sources ?? [],
    found: got.found ?? [],
    foundBy: got.foundBy ?? [],
    batch: got.batch ?? null,
  };
}
/** Calls back when the sites, the batches or a file's source may have changed (sources.changed). Returns the function that stops it. */
export const onSourcesChanged = (fn: () => void): (() => void) => on(SourcesChangedEvent, () => fn());
