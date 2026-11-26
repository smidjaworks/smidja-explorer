// Where the file the viewer shows came from, and its batch (design board
// 36): read when the file is shown, and again on sources.changed while it
// is. The rows of the panel's Source and Batch parts.

import { signal } from "@preact/signals";
import * as api from "./api";
import { formatList, formatPercent, t, textFor } from "./i18n";
import { latest } from "./latest";
import * as s from "./state";
import { batchSpan } from "./sources";

/** The source of one file, as it was read. */
export interface Shown {
  file: number;
  data: api.FileSource;
}

/** A label and its value, a row of the panel. */
export interface SourceRow {
  label: string;
  value: string;
  mono?: boolean;
  /** The value is a web address, opened in the browser on a click. */
  link?: boolean;
}

/** The source of the file shown; null until it has been read. */
export const shown = signal<Shown | null>(null);

/** The file whose source is wanted; an answer for another is dropped. */
let wanted: number | undefined;

const reads = latest();

function fetchFor(id: number): void {
  const take = (data: api.FileSource): void => {
    if (wanted === id) shown.value = { file: id, data };
  };
  const fail = (err: unknown): void => {
    if (wanted === id) s.report(err);
  };
  void reads.read(() => api.fileSource(id), take, fail);
}

/** Reads the source of the file now shown. */
export function read(id: number): void {
  wanted = id;
  shown.value = null;
  fetchFor(id);
}

/** The viewer closed: nothing is wanted. */
export function forget(): void {
  wanted = undefined;
  shown.value = null;
}

/** The sources changed (sources.changed): the file shown is read again, keeping what is drawn meanwhile. */
export function changed(): void {
  if (wanted !== undefined) fetchFor(wanted);
}

/** What named the site, as a list: "Download record, File name". */
const foundText = (found: readonly string[]): string =>
  formatList(found.map((code) => textFor(`viewer.source.found.${code}`) ?? code));

/** The post and the artist the file's site gave, where known; another site's post is not this site's. */
function post(data: api.FileSource): { url: string; artist: string } {
  const own = data.sources.find((p) => p.site === data.site);
  return { url: own?.postUrl ?? "", artist: own?.artist ?? "" };
}

/** The rows of the Source part: the site, its post and artist, how sure and why; "Not known" and no post for a file with no site. */
export function sourceRows(data: api.FileSource): SourceRow[] {
  const unknown = t("viewer.source.unknown");
  if (data.site === "") return [{ label: t("viewer.source.site"), value: unknown }];
  const { url, artist } = post(data);
  const rows: SourceRow[] = [{ label: t("viewer.source.site"), value: data.siteName || data.site }];
  if (url !== "") rows.push({ label: t("viewer.source.post"), value: url, mono: true, link: true });
  rows.push({ label: t("viewer.source.artist"), value: artist || unknown });
  rows.push({ label: t("viewer.source.sure"), value: formatPercent(data.confidence) });
  if (data.found.length > 0) rows.push({ label: t("viewer.source.found"), value: foundText(data.found) });
  return rows;
}

/** Opens a post in the system's browser; a refusal shows as the window's problem. */
export async function openPost(url: string): Promise<void> {
  try {
    await api.openURL(url);
  } catch (err) {
    s.complain(err);
  }
}

/** The rows of the Batch part: its span and count, and its label when it has one. */
export function batchRows(b: api.Batch): SourceRow[] {
  const rows: SourceRow[] = [
    { label: t("viewer.batch"), value: t("viewer.batch.value", { span: batchSpan(b), count: b.files }) },
  ];
  if (b.label !== "") rows.push({ label: t("viewer.batch.label"), value: b.label });
  return rows;
}
