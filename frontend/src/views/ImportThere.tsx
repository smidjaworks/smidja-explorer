// An import whose every file is already in the library folder (design
// board 219): in place of Nothing to import, the preview offers to put the
// import's tags on the files that are there, each tag with how many get it
// and the files with how many tags each gets; the subfolder names wait for
// their answers as Import does. Every file having the tags already, or no
// tag chosen, it is a statement with Close and Back. The only markup written
// here is layout.

import type { JSX } from "preact";
import type { FolderImport, FolderImportPlan } from "../api";
import * as fi from "../folderimport";
import { formatNumber, formatSize, t } from "../i18n";
import { kindOf } from "../kinds";
import type { FactItem, IconName } from "../ui";
import { Chip, Dialog, EmptyState, Facts, FORM_WIDTH, Heading, Table, type TableColumn } from "../ui";
import { Names } from "./ImportPreview";

export interface ImportThereProps {
  now: FolderImport;
  plan: FolderImportPlan;
}

/** How many of the files the dialog lists; the rest are counted under them (board 219, 1). */
export const THERE_SHOWN = 5;

/** The preview of an import with nothing to copy: tag the files there, or say why there is nothing to do. */
export function ImportThere({ now, plan }: ImportThereProps): JSX.Element {
  const count = fi.toTag(plan);
  if (!fi.givesTags(plan)) {
    return (
      <Statement icon="folder" title={t("folderImport.nothing.title")}>
        {t("folderImport.nothing.noTags", { name: now.fromName, path: plan.library })}
      </Statement>
    );
  }
  if (count === 0) {
    return (
      <Statement icon="check" title={t("folderImport.there.allTagged.title")}>
        {t("folderImport.there.allTagged", { name: now.fromName, path: plan.library })}
      </Statement>
    );
  }
  return <TagThere now={now} plan={plan} count={count} />;
}

export interface StatementProps {
  icon: IconName;
  title: string;
  children: string;
}

/** Nothing to do: a statement with Close and Back (board 116, D3). */
function Statement({ icon, title, children }: StatementProps): JSX.Element {
  return (
    <Dialog
      title={t("folderImport.title")}
      confirm={t("folderImport.close")}
      cancel={t("folderImport.back")}
      onConfirm={() => (fi.planOpen.value = false)}
      onCancel={fi.back}
    >
      <EmptyState plain icon={icon} title={title}>
        {children}
      </EmptyState>
    </Dialog>
  );
}

export interface TagThereProps extends ImportThereProps {
  /** The files that get a tag. */
  count: number;
}

/** The title: the one tag named when there is one. */
function titleOf(plan: FolderImportPlan, count: number): string {
  const tags = tagsGiven(plan);
  const one = tags.length === 1 ? tags[0] : undefined;
  return one
    ? t("folderImport.there.titleOne", { count, path: plan.library, tag: one.name })
    : t("folderImport.there.title", { count, path: plan.library });
}

/** Tag N files: the counts, the tags with how many get each, the files, and the names still to answer. */
function TagThere({ now, plan, count }: TagThereProps): JSX.Element {
  const waiting = fi.unanswered(plan, fi.answers.value);
  return (
    <Dialog
      title={titleOf(plan, count)}
      confirm={t("folderImport.there.go", { count })}
      confirmDisabled={waiting > 0}
      {...(waiting > 0 ? { confirmReason: t("folderImport.there.waiting", { count: waiting }) } : {})}
      cancel={t("folderImport.back")}
      onConfirm={() => void fi.start(t("folderImport.batchLabel", { name: plan.fromName }))}
      onCancel={fi.back}
      width={FORM_WIDTH}
    >
      <div class="folder-import">
        <p class="folder-import__text">{t("folderImport.there.lead", { name: now.fromName, path: plan.library })}</p>
        <Facts columns={4} items={thereFacts(plan, count)} />
        <div class="folder-import--form">
          <TagsGiven plan={plan} />
          <ThereFiles plan={plan} />
        </div>
        <Names plan={plan} waiting={waiting} />
      </div>
    </Dialog>
  );
}

/** Found, already there, to copy (none), to tag with how many have every tag. */
export function thereFacts(plan: FolderImportPlan, count: number): FactItem[] {
  return [
    {
      label: t("folderImport.plan.found"),
      value: formatNumber(plan.files),
      note: t("folderImport.fact.foundNote", { count: plan.folders, size: formatSize(plan.bytes) }),
      mono: true,
    },
    {
      label: t("folderImport.there.already", { path: plan.library }),
      value: formatNumber(plan.same.length),
      note: t("folderImport.there.sameContent"),
      mono: true,
    },
    { label: t("folderImport.there.toCopy"), value: formatNumber(0), mono: true },
    {
      label: t("folderImport.there.toTag"),
      value: formatNumber(count),
      ...(plan.sameTagged > 0 ? { note: t("folderImport.there.haveAll", { count: plan.sameTagged }) } : {}),
      mono: true,
    },
  ];
}

/** A tag the import gives, as the dialog shows it. */
export interface GivenTag {
  key: string;
  name: string;
  kind: string;
  gets: number;
}

/** The tags the import gives: those for every file, then those of the subfolder names; Not a tag left out. */
export function tagsGiven(plan: FolderImportPlan): GivenTag[] {
  const typed = plan.tags.map((tag) => ({ key: `t/${tag.text}`, name: tag.name, kind: tag.kind, gets: tag.sameGets }));
  const named = plan.names
    .filter((n) => n.becomes !== "none")
    .map((n) => ({
      key: `n/${fi.nameKey(n)}`,
      name: n.becomes === "tag" || n.becomes === "alias" ? n.tagName : n.name,
      kind: n.becomes === "other_kind" ? n.tagKind : n.kind,
      gets: n.sameGets,
    }));
  return [...typed, ...named];
}

export interface TagsGivenProps {
  plan: FolderImportPlan;
}

/** Each tag with how many of the files get it; the rest have it already. */
function TagsGiven({ plan }: TagsGivenProps): JSX.Element {
  const total = plan.same.length;
  return (
    <div class="folder-import__group">
      <Heading level={4} title={t("folderImport.there.tags")} flush />
      <div class="folder-import__actions">
        {tagsGiven(plan).map((tag) => (
          <Chip
            key={tag.key}
            kind={t(`tags.kind.${kindOf(tag.kind)}`)}
            count={formatNumber(tag.gets)}
            title={t("folderImport.there.tagTitle", { name: tag.name, count: tag.gets, total })}
          >
            {tag.name}
          </Chip>
        ))}
      </div>
      <p class="hint">{t("folderImport.there.tagsHint")}</p>
    </div>
  );
}

/** Where in From, where in the library folder, how many tags it gets. */
const thereColumns = (from: string, library: string): TableColumn<"in" | "there" | "gets">[] => [
  { key: "in", label: t("folderImport.same.in", { name: from }), width: "minmax(0, 1fr)", mono: true },
  { key: "there", label: t("folderImport.same.there", { path: library }), width: "minmax(0, 1fr)", mono: true },
  { key: "gets", label: t("folderImport.there.gets"), width: "var(--column-short)", align: "end" },
];

/** The first files with how many tags each gets, and how many more there are. */
function ThereFiles({ plan }: TagsGivenProps): JSX.Element {
  const more = plan.same.length - THERE_SHOWN;
  return (
    <div class="folder-import__group">
      <Heading level={4} title={t("folderImport.there.files")} count={formatNumber(plan.same.length)} flush />
      <Table
        aria-label={t("folderImport.there.files")}
        columns={thereColumns(plan.fromName, plan.library)}
        rows={plan.same.slice(0, THERE_SHOWN)}
        draw={(f) => ({
          key: f.path,
          muted: f.gets === 0,
          cells: [
            f.path,
            f.there,
            f.gets === 0 ? t("folderImport.there.getsNone") : t("folderImport.there.getsCount", { count: f.gets }),
          ],
        })}
      />
      <p class="hint">
        {more > 0
          ? t("folderImport.there.more", { count: more, path: plan.library })
          : t("folderImport.there.each", { path: plan.library })}
      </p>
    </div>
  );
}
