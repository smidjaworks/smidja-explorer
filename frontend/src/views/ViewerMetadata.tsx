// The metadata part of the viewer's panel (design board 31): what the file
// carries, read-only, in parts; keywords as muted chips, which are not tags.

import type { JSX } from "preact";
import type { FileMetadata, MetadataField, MetadataPart } from "../api";
import { t } from "../i18n";
import * as meta from "../metadata";
import { Button, Chip, Disclosure, PropertyList, Heading } from "../ui";

export interface ViewerMetadataProps {
  /** The file shown: metadata read for another file is not drawn. */
  id: number;
  /** Its kind: a file that is no image has no metadata part. */
  kind: string;
}

export interface MetadataBodyProps {
  data: FileMetadata;
}

export interface FieldListProps {
  fields: readonly MetadataField[];
  /** The name a field is shown under. */
  label: (f: MetadataField) => string;
  /** Values in the mono face: text in the file and raw fields. */
  mono: boolean;
}

export interface LongValueProps {
  label: string;
  value: string;
  mono: boolean;
}

export interface PartViewProps {
  part: MetadataPart;
}

export interface KeywordsProps {
  keywords: readonly string[];
}

export interface OtherFieldsProps {
  fields: readonly MetadataField[];
}

/** A run of short fields in one list, or one long field on its own. */
type Run = { long: false; fields: MetadataField[] } | { long: true; field: MetadataField };

/** Splits the fields so that each long value stands alone, with its Copy button. */
function runs(fields: readonly MetadataField[]): Run[] {
  const out: Run[] = [];
  for (const f of fields) {
    const last = out.at(-1);
    if (meta.isLong(meta.fieldValue(f))) out.push({ long: true, field: f });
    else if (last && !last.long) last.fields.push(f);
    else out.push({ long: false, fields: [f] });
  }
  return out;
}

/** One long value: three lines, then Show all, and a button that copies it. */
function LongValue({ label, value, mono }: LongValueProps): JSX.Element {
  return (
    <div class="viewer__meta-long">
      <PropertyList items={[{ label, value, mono, clamp: 3 }]} moreLabel={t("metadata.showAll")} />
      <Button variant="plain" size="sm" onClick={() => meta.copy(value)}>
        {t("metadata.copy")}
      </Button>
    </div>
  );
}

/** Fields under their names, the long ones each with a Copy button. */
function FieldList({ fields, label, mono }: FieldListProps): JSX.Element {
  return (
    <>
      {runs(fields).map((run, i) =>
        run.long ? (
          <LongValue key={i} label={label(run.field)} value={meta.fieldValue(run.field)} mono={mono} />
        ) : (
          <PropertyList key={i} items={run.fields.map((f) => ({ label: label(f), value: meta.fieldValue(f), mono }))} />
        ),
      )}
    </>
  );
}

/** One part: camera, text in the file, or description and rights. */
function PartView({ part }: PartViewProps): JSX.Element {
  return (
    <div class="viewer__meta-part">
      <Heading level={3} flush title={meta.partTitle(part.code)} />
      <FieldList fields={part.fields} label={meta.fieldLabel} mono={part.code === "text"} />
    </div>
  );
}

/** The keywords the file carries, as muted chips: they are not tags. */
function Keywords({ keywords }: KeywordsProps): JSX.Element {
  return (
    <div class="viewer__meta-part">
      <Heading level={3} flush title={t("metadata.keywords")} />
      <div class="viewer__meta-chips">
        {keywords.map((k) => (
          <Chip key={k} muted>
            {k}
          </Chip>
        ))}
      </div>
    </div>
  );
}

/** Every other field under its own name, folded until opened. */
function OtherFields({ fields }: OtherFieldsProps): JSX.Element {
  return (
    <Disclosure
      title={t("metadata.other", { count: fields.length })}
      open={meta.otherOpen.value}
      onToggle={(open) => (meta.otherOpen.value = open)}
    >
      <FieldList fields={fields} label={meta.otherLabel} mono />
    </Disclosure>
  );
}

/** What the metadata part says: not read yet, none, or the parts. */
function MetadataBody({ data }: MetadataBodyProps): JSX.Element {
  if (data.state === "not_read") return <p class="viewer__meta-state">{t("metadata.notRead")}</p>;
  if (data.state !== "found") return <p class="viewer__meta-state">{t("metadata.none")}</p>;
  return (
    <div class="viewer__meta">
      {data.parts.map((p) => (
        <PartView key={p.code} part={p} />
      ))}
      {data.keywords.length > 0 ? <Keywords keywords={data.keywords} /> : null}
      {data.other.length > 0 ? <OtherFields fields={data.other} /> : null}
    </div>
  );
}

/** The folded part on one line: the names of its parts, as "Camera · Text in the file". */
function summary(data: FileMetadata | null): string {
  if (!data) return "";
  if (data.state === "not_read") return t("metadata.summary.notRead");
  if (data.state !== "found") return t("metadata.summary.none");
  return meta.joined(data.parts.map((p) => meta.partTitle(p.code)));
}

/** The metadata of the file shown, in a part of the panel that folds, folded at first (board 88). */
export function ViewerMetadata({ id, kind }: ViewerMetadataProps): JSX.Element | null {
  const now = meta.shown.value;
  const data = now?.file === id ? now.data : null;
  if (kind !== "image" || data?.state === "not_image") return null;
  return (
    <Disclosure
      title={t("metadata.title")}
      open={meta.panel.value.metadata}
      onToggle={(open) => meta.setOpen("metadata", open)}
      summary={summary(data)}
      action={data?.state === "found" ? t("metadata.copyAll") : ""}
      onAction={meta.copyAll}
    >
      {data ? <MetadataBody data={data} /> : null}
    </Disclosure>
  );
}
