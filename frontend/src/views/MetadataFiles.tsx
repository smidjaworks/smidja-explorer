// Writing metadata files beside the pictures (board 118): the dialog with
// what is written, what goes in the files and what a file already there
// gets, Go's counts under it; the job's progress, and the files that could
// not be written. The toast is Notice.tsx's, the pill Exchange.tsx's. The
// only markup written here is layout.

import type { JSX } from "preact";
import * as api from "../api";
import * as ex from "../exchange";
import { heldFor } from "../holds";
import { formatNumber, t } from "../i18n";
import * as meta from "../metafiles";
import {
  Checkbox,
  Dialog,
  Facts,
  Heading,
  Progress,
  PropertyList,
  SegmentedControl,
  Table,
  type FactItem,
  type PropertyItem,
  type TableColumn,
} from "../ui";

/** The width of the dialog, as board 118 draws it. */
const WIDTH = 560;

/** The last part of a path. */
const leafOf = (path: string): string => path.slice(path.lastIndexOf("\\") + 1) || path;

/** The dialog's title: beside how many pictures, and in which folder for a folder. */
function titleOf(scope: api.MetadataScope, plan: api.MetadataPlan | null): string {
  if (!plan) return t("metafiles.title");
  if (scope.dir !== 0 && plan.folder) {
    return t("metafiles.title.dir", { count: plan.pictures, name: leafOf(plan.folder) });
  }
  return t("metafiles.title.files", { count: plan.pictures });
}

/** What the files are for, and where they go. */
function scopeItems(scope: api.MetadataScope, plan: api.MetadataPlan): PropertyItem[] {
  const count = plan.pictures;
  let what = t("metafiles.for.files", { count });
  if (scope.sequence !== 0) what = t("metafiles.for.sequence", { name: plan.sequenceName, count });
  else if (scope.dir !== 0) what = t(scope.below ? "metafiles.for.dirBelow" : "metafiles.for.dir", { count });
  const where = plan.folder
    ? t("metafiles.where.one", { folder: plan.folder })
    : t("metafiles.where.many", { count: plan.folders });
  return [
    { label: t("metafiles.for"), value: what },
    { label: t("metafiles.where"), value: where },
  ];
}

export interface MetaPartProps {
  a: meta.Asking;
  plan: api.MetadataPlan;
}

/** XMP beside each picture, and under it whether another program's XMP files are merged (board 133). */
function XmpBoxes({ a, plan }: MetaPartProps): JSX.Element {
  const ch = a.choices;
  return (
    <>
      <Checkbox checked={ch.xmp} label={t("metafiles.files.xmp")} onChange={(on) => meta.setChoice("xmp", on)} />
      <div class="metafiles__indent">
        <Checkbox
          checked={meta.merging(plan, ch)}
          disabled={!ch.xmp || !plan.deleteAllowed}
          label={t("metafiles.files.xmpMerge")}
          onChange={(on) => meta.setChoice("mergeXmp", on)}
        />
        <span class="metafiles__note">
          {t(plan.deleteAllowed ? "metafiles.files.xmpMergeHint" : "metafiles.files.xmpMergeOff")}
        </span>
      </div>
    </>
  );
}

/** Which files: beside each picture, the sequences', and XMP. */
function FileBoxes({ a, plan }: MetaPartProps): JSX.Element {
  const ch = a.choices;
  return (
    <div class="metafiles__files">
      <Checkbox
        checked={ch.sidecars}
        label={t("metafiles.files.sidecars")}
        onChange={(on) => meta.setChoice("sidecars", on)}
      />
      <Checkbox
        checked={ch.sequenceFiles && plan.sequences > 0}
        disabled={plan.sequences === 0}
        label={t("metafiles.files.sequences", { count: plan.sequences })}
        onChange={(on) => meta.setChoice("sequenceFiles", on)}
      />
      <XmpBoxes a={a} plan={plan} />
    </div>
  );
}

/** What goes in the files, two columns of ticks. */
function ContentBoxes({ a }: Pick<MetaPartProps, "a">): JSX.Element {
  return (
    <div class="metafiles__content">
      {meta.CONTENT_CHOICES.map((c) => (
        <Checkbox
          key={c}
          checked={a.choices[c]}
          label={t(`metafiles.content.${c}`)}
          onChange={(on) => meta.setChoice(c, on)}
        />
      ))}
    </div>
  );
}

/** Skip it, or Write it again; under it, whose files are written again. */
function AgainChoice({ a }: Pick<MetaPartProps, "a">): JSX.Element {
  type Again = "skip" | "again";
  return (
    <>
      <SegmentedControl<Again>
        aria-label={t("metafiles.there")}
        options={[
          { value: "skip", label: t("metafiles.there.skip") },
          { value: "again", label: t("metafiles.there.again") },
        ]}
        value={a.choices.again ? "again" : "skip"}
        onChange={(v) => meta.setChoice("again", v === "again")}
      />
      <span class="metafiles__note">{t("metafiles.there.hint")}</span>
    </>
  );
}

/** What the files already there get: skipped, this app's own written again, or another program's XMP merged. */
function thereNote(plan: api.MetadataPlan, ch: api.MetadataChoices, c: api.MetadataCounts): string | undefined {
  if (c.ours + c.theirs === 0) return undefined;
  if (meta.merging(plan, ch) && plan.xmp.theirs > 0) return t("metafiles.facts.mergeNote", { count: plan.xmp.theirs });
  return ch.again && c.ours > 0 ? t("metafiles.facts.againNote", { count: c.ours }) : t("metafiles.facts.skipNote");
}

/** Go's counts: to write, already there, cannot be written. */
function countFacts(plan: api.MetadataPlan, ch: api.MetadataChoices): FactItem[] {
  const c = meta.ticked(plan, ch);
  const all = meta.toWrite(plan, ch);
  const side = ch.sidecars ? plan.sidecars.new + (ch.again ? plan.sidecars.ours : 0) : 0;
  const xmp = meta.xmpToWrite(plan, ch);
  const there = thereNote(plan, ch, c);
  return [
    {
      label: t("metafiles.facts.write"),
      value: formatNumber(all),
      mono: true,
      note: t("metafiles.facts.writeNote", {
        side: formatNumber(side),
        xmp: formatNumber(xmp),
        count: all - side - xmp,
      }),
    },
    {
      label: t("metafiles.facts.there"),
      value: formatNumber(c.ours + c.theirs),
      mono: true,
      ...(there ? { note: there } : {}),
    },
    {
      label: t("metafiles.facts.cannot"),
      value: formatNumber(c.cannot),
      mono: true,
      ...(c.cannot > 0 ? { note: t("metafiles.facts.cannotNote") } : {}),
    },
  ];
}

/** The dialog's body once Go's counts are read. */
function MetaBody({ a, plan }: MetaPartProps): JSX.Element {
  return (
    <div class="metafiles__body">
      <PropertyList items={scopeItems(a.scope, plan)} />
      {a.scope.dir !== 0 ? (
        <Checkbox checked={a.scope.below} label={t("metafiles.below")} onChange={meta.setBelow} />
      ) : null}
      <Heading level={3} flush title={t("metafiles.files")} />
      <FileBoxes a={a} plan={plan} />
      <Heading level={3} flush title={t("metafiles.content")} />
      <ContentBoxes a={a} />
      <Heading level={3} flush title={t("metafiles.there")} />
      <AgainChoice a={a} />
      <Facts items={countFacts(plan, a.choices)} columns={3} />
    </div>
  );
}

/** The dialog of board 118, panel 1, while it is open. */
export function MetadataDialog(): JSX.Element | null {
  const a = meta.asking.value;
  if (!a) return null;
  const plan = a.plan;
  const count = plan ? meta.toWrite(plan, a.choices) : 0;
  return (
    <Dialog
      title={titleOf(a.scope, plan)}
      confirm={t("metafiles.confirm", { count })}
      confirmDisabled={!plan || count === 0 || !meta.canWrite(a.choices)}
      cancel={t("metafiles.cancel")}
      onConfirm={() => void meta.confirm()}
      onCancel={meta.cancel}
      width={WIDTH}
    >
      {plan ? <MetaBody a={a} plan={plan} /> : <span class="metafiles__note">{t("metafiles.reading")}</span>}
    </Dialog>
  );
}

export interface MetadataProgressProps {
  now: api.Exchange;
}

/** The writing's progress (panel 5): the pictures done, or why it waits; Hide and Stop. */
export function MetadataProgress({ now }: MetadataProgressProps): JSX.Element {
  const values = { done: formatNumber(now.done), count: now.total };
  const label = now.held
    ? t("metafiles.writing.held", { why: heldFor(now.held), ...values })
    : t("metafiles.writing.progress", values);
  return (
    <Dialog
      title={t("metafiles.writing.title")}
      confirm={t("exchange.hide")}
      cancel={t("exchange.stop")}
      onConfirm={ex.hide}
      onCancel={ex.stop}
      onClose={ex.hide}
    >
      <div class="exchange__form">
        <Progress value={now.done} max={Math.max(now.total, 1)} tone={now.held ? "warn" : "accent"} label={label} />
        <span class="exchange__hint">{t("metafiles.writing.body")}</span>
      </div>
    </Dialog>
  );
}

/** The columns of the files not written. */
const failureColumns = (): TableColumn<"path" | "why">[] => [
  { key: "path", label: t("metafiles.failures.file"), width: "minmax(0, 2fr)", mono: true },
  { key: "why", label: t("metafiles.failures.why"), width: "minmax(0, 1fr)" },
];

export interface MetaFailuresProps {
  d: ex.MetaFailuresDialog;
}

/** The files that could not be written, each with why (panel 8). */
export function MetaFailures({ d }: MetaFailuresProps): JSX.Element {
  const rows = d.result.failures ?? [];
  return (
    <Dialog
      title={t("metafiles.failures.title", { count: d.result.failed })}
      confirm={t("exchange.close")}
      onConfirm={ex.close}
      onClose={ex.close}
      width={WIDTH}
    >
      <div class="exchange__form">
        <div class="exchange__list--scroll">
          <Table
            aria-label={t("metafiles.failures.title", { count: d.result.failed })}
            columns={failureColumns()}
            rows={rows}
            draw={(f) => ({ key: f.path, cells: [f.path, t(`metafiles.reason.${api.metadataReasonOf(f.reason)}`)] })}
            sticky
          />
        </div>
        {d.result.failed > rows.length ? (
          <span class="exchange__hint">{t("metafiles.failures.shown", { shown: formatNumber(rows.length) })}</span>
        ) : null}
      </div>
    </Dialog>
  );
}
