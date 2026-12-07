// The sites and the batches of the library (ADR 0043, design board 36): the
// sidebar lists them while the open folder is in the library, a click
// filters the view by one across the library, and a batch can be labelled.
// The sidebar lists the latest 8 batches and the total; every batch is in
// the Batches tab (board 52, batchlist.ts). They are read at the start, when the library folders change and on
// sources.changed, which also lists a view across the library again.

import { computed, signal } from "@preact/signals";
import * as api from "./api";
import { handle } from "./commands";
import * as flt from "./filter";
import { formatShortDateTime, formatSpan, t } from "./i18n";
import { latest } from "./latest";
import { menuState } from "./menus";
import * as s from "./state";
import * as problem from "./problem";
import * as filtering from "./filtering";
import { live } from "./live";

/** The sites with files, "not known" last. */
export const sites = signal<readonly api.SiteCount[]>([]);
/** The latest batches, newest first. */
export const batches = signal<readonly api.Batch[]>([]);
/** How many batches there are in all. */
export const total = signal(0);
/** The batches opened, by ID, for their headings while the list does not hold them: each tab may show another. */
const opened = signal<ReadonlyMap<number, api.Batch>>(new Map());
/** The label being typed for a batch; null while none is. */
export const draft = signal<{ batch: number; text: string } | null>(null);
/** Goes up when a batch's label is to be renamed, so its field takes the keys. */
export const labelFocus = signal(0);
/** The last request for the label's field that a field took. */
let labelFocusTaken = 0;

/** Whether the label's field is to take the keys now: once for each request, not on every heading drawn after it. */
export function takeLabelFocus(): boolean {
  if (labelFocus.value === labelFocusTaken) return false;
  labelFocusTaken = labelFocus.value;
  return true;
}
/** The open menu of a batch, at the pointer; null while none is open. */
export const { menu, open: openMenu, close: closeMenu } = menuState<{ batch: api.Batch }>();

/** How a batch's menu opens it: in the tab, in a new one, or with the cursor in its label's field. */
export type BatchOpen = "here" | "newTab" | "rename";

/** What the commands of a batch's menu act on (commands.ts): the batch, and how the screen the menu is on opens one. */
export interface BatchTarget {
  batch: api.Batch;
  open: (how: BatchOpen) => void;
}

/** How many batches the sidebar lists: a library may have thousands, and "All batches" opens them all (board 52). */
export const LATEST = 8;

/** Sites and batches cover the library folders only (ADR 0043): the sidebar shows them while the open folder is one, or in one, and not excluded. */
export function applies(): boolean {
  const dir = s.location.value?.dir;
  return dir !== undefined && dir.library && !dir.excluded;
}

const siteReads = latest();
const batchReads = latest();

/** Reads the sites and the latest batches again, with how many batches there are. */
export function load(): Promise<void> {
  return Promise.all([readSites(), readBatches()]).then(() => undefined);
}

/** Reads the sites Go holds, at once. */
function readSites(): Promise<void> {
  return siteReads.read(api.sites, sitesCame, problem.complain);
}

/** Reads the latest batches, with how many there are. */
function readBatches(): Promise<void> {
  const take = (page: api.BatchPage): void => {
    batches.value = page.batches;
    total.value = page.total;
  };
  return batchReads.read(() => api.batches(0, LATEST), take, problem.complain);
}

/** The sites with their files, as Go counted them (counts.changed, ADR 0051); a read under way, older, is not taken. */
export function sitesCame(found: readonly api.SiteCount[]): void {
  siteReads.drop(); // a read under way is older
  sites.value = found;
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

/** A batch in full, for a row's tooltip: its span, its site and its folder inside its library folder. */
export function batchTitle(b: api.Batch): string {
  const span = batchSpan(b);
  return b.siteName === ""
    ? t("sources.batch.titleNoSite", { span, folder: b.place })
    : t("sources.batch.title", { span, site: b.siteName, folder: b.place });
}

/** Where a batch came from and went: its site and its folder. */
export const batchWhere = (b: api.Batch): string =>
  b.siteName === ""
    ? t("sources.batch.whereNoSite", { folder: b.place })
    : t("sources.batch.where", { site: b.siteName, folder: b.place });

// ---- the filter ----

/** The batch the view is filtered by, as listed or as opened; null with none. */
export const shown = computed<api.Batch | null>(() => {
  const id = filtering.filter.value.batch;
  if (id === 0) return null;
  const listed = batches.value.find((b) => b.id === id);
  return listed ?? opened.value.get(id) ?? null;
});

/** Keeps a batch opened, for its heading. */
function remember(b: api.Batch): void {
  opened.value = new Map(opened.value).set(b.id, b);
}

/** Forgets a batch that is gone. */
function forget(id: number): void {
  const next = new Map(opened.value);
  next.delete(id);
  opened.value = next;
}

/** Reads the batch shown again by its ID; one that is gone leaves the filter, and the folder shows again. */
async function readShown(): Promise<void> {
  const id = filtering.filter.value.batch;
  if (id === 0) return;
  try {
    remember(await api.batch(id));
  } catch (err) {
    if (api.toApiError(err).reason !== api.REASON_BATCH_UNKNOWN) return problem.complain(err);
    forget(id);
    if (filtering.filter.value.batch === id) filtering.toggleBatchFilter(id);
  }
}

/** The sources changed (sources.changed): the batches are read again, the batch shown too, and a view across the library is listed again; the sites come with counts.changed. */
export async function changed(): Promise<void> {
  const before = filtering.filter.value;
  await Promise.all([readBatches(), readShown()]);
  if (filtering.filter.value === before && flt.acrossLibrary(before)) await s.relistShown();
}

/** Shows the files of a site across the library, or the folder again when it is the one shown. */
export const toggleSite = (site: string): void => filtering.toggleSiteFilter(site);

/** Shows the files of a batch across the library, or the folder again when it is the one shown. */
export function toggleBatch(b: api.Batch): void {
  remember(b);
  filtering.toggleBatchFilter(b.id);
}

/** Shows the files of a batch, whatever was shown. */
export function open(b: api.Batch): void {
  remember(b);
  filtering.showBatch(b.id);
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
  const kept = opened.value.get(id);
  if (kept) remember(change(kept));
}

/** Stores a batch's label, trimmed; an empty one takes it off. */
async function store(b: api.Batch, label: string): Promise<void> {
  await problem.attempt(async () => {
    await api.setBatchLabel(b.id, label);
    relabelled(b.id, label.trim());
    if (draft.value?.batch === b.id && draft.value.text === label) draft.value = null;
  });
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

// ---- the menu of a batch (board 36) ----

/** What each line of a batch's menu does; Clear only for a labelled batch. */
handle("batch", {
  open: ({ open: openIt }) => openIt("here"),
  openTab: ({ open: openIt }) => openIt("newTab"),
  rename: ({ open: openIt }) => openIt("rename"),
  clear: { run: ({ batch }) => void clearLabel(batch), enabled: ({ batch }) => batch.label !== "" },
});

// Kept up to date with Go (live.ts).
live("sources", {
  listen: () => void load(),
  readAgain: () => void load(),
  onCounts: (change) => {
    if (change.sites) sitesCame(change.sites);
  },
  onSources: () => void changed(),
});
