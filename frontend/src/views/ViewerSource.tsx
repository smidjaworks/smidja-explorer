// Where the file came from, in the viewer's panel (design board 36): its
// site, post, artist, how sure and from what; then its batch. The post is
// shown as text: the app has no way yet to open an address in the browser.

import type { JSX } from "preact";
import type { Batch, FileSource } from "../api";
import * as source from "../filesource";
import { t } from "../i18n";
import * as src from "../sources";
import { GroupHeader, PropertyList } from "../ui";

export interface ViewerSourceProps {
  /** The file shown: a source read for another file is not drawn. */
  id: number;
}

export interface SourceBodyProps {
  data: FileSource;
}

export interface BatchPartProps {
  batch: Batch;
}

/** The batch of the file: its span and count, and its label. */
function BatchPart({ batch }: BatchPartProps): JSX.Element {
  return (
    <>
      <GroupHeader name={t("viewer.batch")} />
      <PropertyList items={source.batchRows(batch)} />
    </>
  );
}

/** The source read: "not read yet" until the background reading reached the file. */
function SourceBody({ data }: SourceBodyProps): JSX.Element {
  if (!data.read) return <span class="viewer__view-hint">{t("viewer.source.notRead")}</span>;
  return (
    <>
      <PropertyList items={source.sourceRows(data)} />
      {data.batch ? <BatchPart batch={data.batch} /> : null}
    </>
  );
}

/** The Source and Batch parts of the panel; nothing until the source is read, nor outside the library, whose files are never read (ADR 0043). */
export function ViewerSource({ id }: ViewerSourceProps): JSX.Element | null {
  const now = source.shown.value;
  if (now?.file !== id || !src.applies()) return null;
  return (
    <section class="viewer__source" aria-label={t("viewer.source")}>
      <GroupHeader name={t("viewer.source")} />
      <SourceBody data={now.data} />
    </section>
  );
}
