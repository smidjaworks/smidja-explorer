// Where the file came from, in the viewer's panel (design boards 36 and
// 88): a Disclosure like every part, open at first and kept with the
// panel's folds: its site, post, artist, how sure and from what; what
// extensions found, with Ask again and Forget (board 196); then its
// batch, a flush level 3 group in the part. The post is a link that opens
// in the system's browser.

import type { JSX } from "preact";
import type { Batch, FileSource } from "../api";
import * as source from "../filesource";
import { formatPercent, t } from "../i18n";
import * as meta from "../metadata";
import * as src from "../sources";
import { Disclosure, Heading, PropertyList, type PropertyItem } from "../ui";
import { looking } from "../viewer";
import { FoundByPart } from "./ViewerFoundBy";

export interface ViewerSourceProps {
  /** The file shown: a source read for another file is not drawn. */
  id: number;
}

export interface SourceBodyProps {
  /** The file shown. */
  id: number;
  data: FileSource;
}

export interface PostLinkProps {
  url: string;
}

export interface BatchPartProps {
  batch: Batch;
}

/** A post's address: a click opens it in the browser, never in the app's window. */
function PostLink({ url }: PostLinkProps): JSX.Element {
  const onClick = (e: MouseEvent): void => {
    e.preventDefault();
    void source.openPost(url);
  };
  return (
    <a class="viewer__link" href={url} onClick={onClick}>
      {url}
    </a>
  );
}

/** A row of the Source part as the list shows it: a web address as a link. */
const asItem = (row: source.SourceRow): PropertyItem =>
  row.link ? { ...row, value: <PostLink url={row.value} /> } : row;

/** The batch of the file: its span and count, and its label. */
function BatchPart({ batch }: BatchPartProps): JSX.Element {
  return (
    <>
      <Heading level={3} flush title={t("viewer.batch")} />
      <span>{source.batchLine(batch)}</span>
      {batch.label !== "" ? <PropertyList items={source.batchRows(batch)} /> : null}
    </>
  );
}

/** The source read: "not read yet" until the background reading reached the file; what extensions found under it (board 196). */
function SourceBody({ id, data }: SourceBodyProps): JSX.Element {
  if (!data.read) return <span class="viewer__view-hint">{t("viewer.source.notRead")}</span>;
  return (
    <>
      <PropertyList items={source.sourceRows(data).map(asItem)} />
      <FoundByPart file={id} data={data} />
      {data.batch ? <BatchPart batch={data.batch} /> : null}
    </>
  );
}

/** The folded part on one line: the site and how sure, not known, or not read yet. */
function summary(data: FileSource): string {
  if (!data.read) return t("viewer.source.summary.notRead");
  if (data.site === "") return t("viewer.source.unknown");
  return meta.joined([data.siteName || data.site, formatPercent(data.confidence)]);
}

/** The Source part of the panel, Batch a group in it; nothing until the source is read, nor outside the library, whose files are never read (ADR 0043). The look-only viewer's lists are of library files, whatever folder the browser shows (board 57). */
export function ViewerSource({ id }: ViewerSourceProps): JSX.Element | null {
  const now = source.shown.value;
  if (now?.file !== id || !(looking() || src.applies())) return null;
  return (
    <Disclosure
      title={t("viewer.source")}
      open={meta.isOpen("source")}
      onToggle={(open) => meta.setOpen("source", open)}
      summary={summary(now.data)}
    >
      <SourceBody id={id} data={now.data} />
    </Disclosure>
  );
}
