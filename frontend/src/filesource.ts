// Where the file the viewer shows came from, and its batch (design board
// 36): read when the file is shown, and again on sources.changed while it
// is. The rows of the panel's Source and Batch parts.

import * as api from "./api";
import { formatList, formatPercent, t, textFor } from "./i18n";
import { fileRead, type OfFile } from "./fileread";
import { namesOnSite } from "./foundby";
import * as problem from "./problem";
import { batchSpan } from "./sources";
import { live } from "./live";

/** The source of one file, as it was read. */
export type Shown = OfFile<api.FileSource>;

/** A label and its value, a row of the panel. */
export interface SourceRow {
  label: string;
  value: string;
  mono?: boolean;
  /** The value is a web address, opened in the browser on a click. */
  link?: boolean;
}

const reader = fileRead(
  (id) => api.fileSource(id),
  (err) => problem.complain(err),
);

/** The source of the file shown; null until it has been read. */
export const shown = reader.shown;

/** Reads the source of the file now shown. */
export function read(id: number): void {
  void reader.read(id);
}

/** The viewer closed: nothing is wanted. */
export const forget = (): void => reader.forget();

/** The sources changed (sources.changed): the file shown is read again, keeping what is drawn meanwhile. */
export function changed(): void {
  void reader.again();
}

/** What named the site, as a list: "Download record, File name"; an extension by its name (board 196). */
const foundText = (data: api.FileSource): string =>
  formatList(
    data.found.flatMap((code) =>
      code === "extension" ? namesOnSite(data) : [textFor(`viewer.source.found.${code}`) ?? code],
    ),
  );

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
  if (data.found.length > 0) rows.push({ label: t("viewer.source.found"), value: foundText(data) });
  return rows;
}

/** Opens a post in the system's browser; a refusal shows as the window's problem. */
export async function openPost(url: string): Promise<void> {
  await problem.attempt(async () => {
    await api.openURL(url);
  });
}

/** The line under the Batch group's heading: its span and count, without a label of its own (board 88). */
export const batchLine = (b: api.Batch): string => t("viewer.batch.value", { span: batchSpan(b), count: b.files });

/** The rows of the Batch group under its line: its label when it has one. */
export const batchRows = (b: api.Batch): SourceRow[] =>
  b.label !== "" ? [{ label: t("viewer.batch.label"), value: b.label }] : [];

// Kept up to date with Go (live.ts).
live("filesource", { readAgain: changed, onSources: changed });
