// The sites and the batches of the library (ADR 0043, design board 36): the
// sidebar lists them while the open folder is in the library, a click
// filters the view by one across the library, and a batch can be labelled.
// They are read at the start, when the library folders change and on
// sources.changed.

import { computed, signal } from "@preact/signals";
import * as api from "./api";
import { formatShortDateTime, formatSpan, t } from "./i18n";
import { latest } from "./latest";
import type { Point } from "./popup";
import * as s from "./state";

/** The sites with files, "not known" last. */
export const sites = signal<readonly api.SiteCount[]>([]);
/** The batches listed, newest first. */
export const batches = signal<readonly api.Batch[]>([]);
/** How many batches there are in all. */
export const total = signal(0);
/** Every batch is listed, not only the newest few. */
export const all = signal(false);
/** The batch opened last, for its heading while the list does not hold it. */
const opened = signal<api.Batch | null>(null);
/** The label being typed for a batch; null while none is. */
export const draft = signal<{ batch: number; text: string } | null>(null);
/** Goes up when a batch's label is to be renamed, so its field takes the keys. */
export const labelFocus = signal(0);
/** The open menu of a batch, at the pointer; null while none is open. */
export const menu = signal<{ batch: api.Batch; at: Point } | null>(null);

/** How many batches the sidebar lists until all are asked for. */
export const FEW = 6;
/** How many batches one call reads while all are listed. */
export const PAGE = 500;

/** Sites and batches cover the library folders only (ADR 0043): the sidebar shows them while the open folder is one, or in one, and not excluded. */
export function applies(): boolean {
  const dir = s.location.value?.dir;
  return dir !== undefined && dir.library && !dir.excluded;
}

const reads = latest();

/** Every batch, read a page at a time. */
async function everyBatch(): Promise<api.BatchPage> {
  const first = await api.batches(0, PAGE);
  const got = [...first.batches];
  while (got.length < first.total) {
    const next = await api.batches(got.length, PAGE);
    if (next.batches.length === 0) break;
    got.push(...next.batches);
  }
  return { batches: got, total: first.total };
}

/** Reads the sites and the batches again: the newest few, or all of them once asked for. */
export function load(): Promise<void> {
  const read = async (): Promise<[api.SiteCount[], api.BatchPage]> =>
    Promise.all([api.sites(), all.value ? everyBatch() : api.batches(0, FEW)]);
  const take = ([found, page]: [api.SiteCount[], api.BatchPage]): void => {
    sites.value = found;
    batches.value = page.batches;
    total.value = page.total;
  };
  return reads.read(read, take, s.report);
}

/** Lists every batch. */
export function showAll(): Promise<void> {
  all.value = true;
  return load();
}

/** Lists the newest few again. */
export function showFewer(): void {
  all.value = false;
  batches.value = batches.value.slice(0, FEW);
}

// ---- what a site and a batch are called ----

/** A site's own name, or "Not known". */
export const siteName = (site: { site: string; name: string }): string =>
  site.site === api.SITE_UNKNOWN || site.name === "" ? t("sources.site.unknown") : site.name;

/** The name of a site by its ID, as listed; the ID itself for one not listed. */
export function siteNamed(id: string): string {
  const known = sites.value.find((k) => k.site === id);
  return siteName(known ?? { site: id, name: id });
}

/** A batch in a row of the sidebar: its label, else its start and its site. */
export function batchName(b: api.Batch): string {
  if (b.label !== "") return b.label;
  const when = formatShortDateTime(b.startMs);
  return b.siteName === ""
    ? t("sources.batch.rowNoSite", { when })
    : t("sources.batch.row", { when, site: b.siteName });
}

/** The time a batch spans, from its first file to its last. */
export const batchSpan = (b: api.Batch): string => formatSpan(b.startMs, b.endMs);

/** A batch in full, for a row's tooltip: its span, its site and its folder. */
export function batchTitle(b: api.Batch): string {
  const span = batchSpan(b);
  return b.siteName === ""
    ? t("sources.batch.titleNoSite", { span, folder: b.dir })
    : t("sources.batch.title", { span, site: b.siteName, folder: b.dir });
}

/** Where a batch came from and went: its site and its folder. */
export const batchWhere = (b: api.Batch): string =>
  b.siteName === ""
    ? t("sources.batch.whereNoSite", { folder: b.dir })
    : t("sources.batch.where", { site: b.siteName, folder: b.dir });

// ---- the filter ----

/** The batch the view is filtered by, as listed or as opened; null with none. */
export const shown = computed<api.Batch | null>(() => {
  const id = s.filter.value.batch;
  if (id === 0) return null;
  const listed = batches.value.find((b) => b.id === id);
  return listed ?? (opened.value?.id === id ? opened.value : null);
});

/** Shows the files of a site across the library, or the folder again when it is the one shown. */
export const toggleSite = (site: string): void => s.toggleSiteFilter(site);

/** Shows the files of a batch across the library, or the folder again when it is the one shown. */
export function toggleBatch(b: api.Batch): void {
  opened.value = b;
  s.toggleBatchFilter(b.id);
}

/** Shows the files of a batch, whatever was shown. */
export function open(b: api.Batch): void {
  opened.value = b;
  s.showBatch(b.id);
}

// ---- the label ----

/** The label as the field shows it: what is being typed, else the batch's own. */
export const draftOf = (b: api.Batch): string => (draft.value?.batch === b.id ? draft.value.text : b.label);

/** The label typed so far. */
export function editLabel(b: api.Batch, text: string): void {
  draft.value = { batch: b.id, text };
}

/** The batch with a new label, wherever it is listed. */
function relabelled(id: number, label: string): void {
  const change = (b: api.Batch): api.Batch => (b.id === id ? { ...b, label } : b);
  batches.value = batches.value.map(change);
  if (opened.value) opened.value = change(opened.value);
}

/** Stores a batch's label, trimmed; an empty one takes it off. */
async function store(b: api.Batch, label: string): Promise<void> {
  try {
    await api.setBatchLabel(b.id, label);
    relabelled(b.id, label.trim());
    if (draft.value?.batch === b.id) draft.value = null;
  } catch (err) {
    s.complain(err);
  }
}

/** Stores the label typed for a batch. */
export const saveLabel = (b: api.Batch): Promise<void> => store(b, draftOf(b));

/** Takes a batch's label off: it is named by its start, site and folder again. */
export const clearLabel = (b: api.Batch): Promise<void> => store(b, "");

/** Opens a batch with the cursor in its label's field. */
export function rename(b: api.Batch): void {
  open(b);
  labelFocus.value++;
}

// ---- the menu of a batch ----

export function openMenu(b: api.Batch, at: Point): void {
  menu.value = { batch: b, at };
}

export function closeMenu(): void {
  menu.value = null;
}
