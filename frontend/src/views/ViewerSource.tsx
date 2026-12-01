// Where the file came from, in the viewer's panel (design board 36): its
// site, post, artist, how sure and from what; then its batch. The post is a
// link that opens in the system's browser.

import type { JSX } from "preact";
import type { Batch, FileSource } from "../api";
import * as source from "../filesource";
import { t } from "../i18n";
import * as src from "../sources";
import { Heading, PropertyList, type PropertyItem } from "../ui";
import { looking } from "../viewer";

export interface ViewerSourceProps {
  /** The file shown: a source read for another file is not drawn. */
  id: number;
}

export interface SourceBodyProps {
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
      <Heading level={4} title={t("viewer.batch")} />
      <PropertyList items={source.batchRows(batch)} />
    </>
  );
}

/** The source read: "not read yet" until the background reading reached the file. */
function SourceBody({ data }: SourceBodyProps): JSX.Element {
  if (!data.read) return <span class="viewer__view-hint">{t("viewer.source.notRead")}</span>;
  return (
    <>
      <PropertyList items={source.sourceRows(data).map(asItem)} />
      {data.batch ? <BatchPart batch={data.batch} /> : null}
    </>
  );
}

/** The Source and Batch parts of the panel; nothing until the source is read, nor outside the library, whose files are never read (ADR 0043). The look-only viewer's lists are of library files, whatever folder the browser shows (board 57). */
export function ViewerSource({ id }: ViewerSourceProps): JSX.Element | null {
  const now = source.shown.value;
  if (now?.file !== id || !(looking() || src.applies())) return null;
  return (
    <section class="viewer__source" aria-label={t("viewer.source")}>
      <Heading level={4} title={t("viewer.source")} />
      <SourceBody data={now.data} />
    </section>
  );
}
