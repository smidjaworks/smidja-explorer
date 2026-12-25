// The import on screen (design board 43, panels 5 to 9): where the folders
// of the export are now, its progress, its result, the files not found,
// and an export refused. The only markup written here is layout.

import type { JSX } from "preact";
import type { Exchange, ExportHeader, SkippedAlias, UnmatchedFile } from "../api";
import * as ex from "../exchange";
import { heldFor } from "../holds";
import { errorText, formatDateTime, formatList, formatNumber, formatSize, t, textFor } from "../i18n";
import { tagById } from "../tagging";
import {
  Button,
  Checkbox,
  Dialog,
  Heading,
  InlineError,
  Picker,
  Progress,
  PropertyList,
  Table,
  type ListCell,
  type PropertyItem,
  type TableColumn,
} from "../ui";
import { kindName } from "./kindText";
import { lastPart } from "../folderpath";

/** Where a folder was, where it is here, its files at the right; nothing sorts, the export's order. */
const rootColumns = (): TableColumn<"was" | "here" | "files">[] => [
  { key: "was", label: t("exchange.roots.inExport"), width: "minmax(0, 1fr)", mono: true },
  { key: "here", label: t("exchange.roots.here"), width: "minmax(0, 1fr)" },
  { key: "files", label: t("exchange.roots.files"), width: "var(--column-word)", align: "end", mono: true },
];

/** Where a file was, its size at the right, what it carried; nothing sorts. */
const notFoundColumns = (): TableColumn<"was" | "size" | "carried">[] => [
  { key: "was", label: t("exchange.roots.inExport"), width: "minmax(0, 1fr)", mono: true },
  { key: "size", label: t("exchange.notFound.size"), width: "var(--column-short)", align: "end", mono: true },
  { key: "carried", label: t("exchange.notFound.carried"), width: "minmax(0, 1fr)" },
];

/** The import's dialogs that are not about the job that runs. */
export function ImportDialogs(): JSX.Element | null {
  const d = ex.dialog.value;
  if (d?.kind === "roots") return <RootsDialog d={d} />;
  if (d?.kind === "refused") return <RefusedDialog d={d} />;
  if (d?.kind === "notFound") return <NotFoundDialog d={d} />;
  return null;
}

/** When the export was made and what it holds. */
function headerItems(h: ExportHeader): PropertyItem[] {
  const holds = formatList([
    t("exchange.roots.holdsFiles", { count: h.files }),
    t("exchange.roots.holdsTags", { count: h.tags }),
    t("exchange.roots.holdsCollections", { count: h.collections }),
    t("exchange.roots.holdsViews", { count: h.views }),
  ]);
  const made = t("exchange.roots.madeValue", { date: formatDateTime(h.exportedMs), version: h.app });
  return [
    { label: t("exchange.roots.made"), value: made },
    {
      label: t("exchange.roots.holds"),
      value: h.collection ? t("exchange.roots.collection", { name: h.collection }) : holds,
    },
  ];
}

export interface RootsDialogProps {
  d: ex.RootsDialog;
}

/** Where each folder of the export is on this computer, chosen or left out, before the import. */
function RootsDialog({ d }: RootsDialogProps): JSX.Element {
  const open = d.header.roots.filter((r) => !r.here);
  return (
    <Dialog
      title={t("exchange.roots.title", { name: lastPart(d.header.path) })}
      confirm={t("exchange.roots.confirm")}
      cancel={t("exchange.roots.cancel")}
      onConfirm={() => void ex.confirmImport()}
      onCancel={ex.close}
    >
      <div class="exchange__form">
        <PropertyList items={headerItems(d.header)} />
        <Table
          aria-label={t("exchange.roots.table")}
          columns={rootColumns()}
          rows={d.header.roots}
          draw={(r) => ({ key: r.id, cells: rootCells(r, d.choices) })}
        />
        {open.map((r) => (
          <RootChooser key={r.id} path={r.path} choice={d.choices.find((c) => c.id === r.id)} />
        ))}
        <span class="exchange__hint">{t("exchange.roots.hint")}</span>
        <InlineError>{d.error ? errorText(d.error) : null}</InlineError>
      </div>
    </Dialog>
  );
}

/** A folder's row: where it was, where it is now, and how many files it holds. */
function rootCells(r: ExportHeader["roots"][number], choices: readonly ex.RootChoice[]): (string | ListCell)[] {
  const c = choices.find((x) => x.id === r.id);
  let here: string | ListCell = { text: c?.path ?? "", mono: true };
  if (c?.leftOut) here = t("exchange.roots.leftOut");
  else if (!c?.path) here = t("exchange.roots.notChosen");
  return [r.path, here, formatNumber(r.files)];
}

export interface RootChooserProps {
  path: string;
  choice: ex.RootChoice | undefined;
}

/** The picker of a folder not found at its path, and Leave it out. */
function RootChooser({ path, choice }: RootChooserProps): JSX.Element | null {
  if (!choice) return null;
  const name = lastPart(path);
  return (
    <div class="exchange__chooser">
      <Picker
        label={t("exchange.roots.isNow", { name })}
        value={choice.path || t("exchange.roots.choose")}
        mono
        onClick={() => void ex.chooseRoot(choice.id, t("exchange.roots.pick", { path }))}
      />
      <Checkbox
        checked={choice.leftOut}
        label={t("exchange.roots.leaveOut")}
        onChange={(on) => ex.leaveOut(choice.id, on)}
      />
    </div>
  );
}

export interface ImportProgressProps {
  now: Exchange;
}

/** The import's progress: the files read first, then matched and saved. */
export function ImportProgress({ now }: ImportProgressProps): JSX.Element {
  const reading = now.state === "reading" || now.state === "";
  const read = { done: formatNumber(now.hashed), total: formatNumber(now.toHash) };
  const readLabel = now.held
    ? t("exchange.importing.held", { why: heldFor(now.held), ...read })
    : t("exchange.importing.reading", read);
  const values = { done: formatNumber(now.done), count: now.total };
  let second = t("exchange.importing.matchWait");
  if (now.state === "matching") second = t("exchange.importing.matching", values);
  if (now.state === "saving") second = t("exchange.importing.saving", values);
  return (
    <Dialog
      title={t("exchange.importing.title")}
      confirm={t("exchange.hide")}
      cancel={t("exchange.stop")}
      onConfirm={ex.hide}
      onCancel={ex.stop}
      onClose={ex.hide}
    >
      <div class="exchange__form">
        <Progress
          value={reading ? now.hashed : 1}
          max={reading ? Math.max(now.toHash, 1) : 1}
          tone={now.held ? "warn" : "accent"}
          label={readLabel}
        />
        <Progress value={reading ? 0 : now.done} max={Math.max(now.total, 1)} label={second} />
        <span class="exchange__hint">{t("exchange.importing.hint")}</span>
      </div>
    </Dialog>
  );
}

type Result = NonNullable<Exchange["import"]>;

/** What the result lists: matched, and each count of files not matched that is not 0. */
export function resultItems(r: Result): PropertyItem[] {
  const items: PropertyItem[] = [
    { label: t("exchange.result.matched"), value: t("exchange.result.matchedValue", { count: r.matched }) },
  ];
  const add = (count: number, label: string, value: string): void => {
    if (count > 0) items.push({ label, value });
  };
  add(r.notFound, t("exchange.result.notFound"), t("exchange.result.files", { count: r.notFound }));
  add(r.changed, t("exchange.result.changed"), t("exchange.result.changedValue", { count: r.changed }));
  add(r.several, t("exchange.result.several"), t("exchange.result.severalValue", { count: r.several }));
  add(r.leftOut, t("exchange.result.leftOut"), t("exchange.result.leftOutValue", { count: r.leftOut }));
  add(r.notesKept, t("exchange.result.notesKept"), t("exchange.result.notesKeptValue", { count: r.notesKept }));
  const kept = r.descriptionsKept;
  add(kept, t("exchange.result.descriptionsKept"), t("exchange.result.descriptionsKeptValue", { count: kept }));
  add(r.pinsAdded, t("exchange.result.pins"), pinsText(r));
  add(r.pinsLeftOut, t("exchange.result.pinsLeftOut"), t("exchange.result.pinsLeftOutValue", { count: r.pinsLeftOut }));
  const left = r.collectionsLeft;
  add(left, t("exchange.result.collectionsLeft"), t("exchange.result.collectionsLeftValue", { count: left }));
  const unmade = r.sequencesLeft;
  add(unmade, t("exchange.result.sequencesLeft"), t("exchange.result.sequencesLeftValue", { count: unmade }));
  const skipped = r.aliasesSkipped;
  add(skipped, t("exchange.result.aliasesSkipped"), t("exchange.result.aliasesSkippedValue", { count: skipped }));
  return items;
}

/** The pins added, and how many of them cannot be reached here now. */
function pinsText(r: Result): string {
  const added = t("exchange.result.pinsValue", { count: r.pinsAdded });
  return r.pinsAway > 0 ? `${added} ${t("exchange.result.pinsAway", { count: r.pinsAway })}` : added;
}

export interface ImportResultProps {
  result: Result;
}

/** The import's result: what matched and what did not; the files not found can be listed. */
export function ImportResult({ result }: ImportResultProps): JSX.Element {
  const missed = result.notFound + result.changed + result.several;
  return (
    <Dialog
      title={t("exchange.result.title", { count: result.matched })}
      confirm={t("exchange.result.done")}
      {...(missed > 0 ? { cancel: t("exchange.result.showNotFound") } : {})}
      onConfirm={ex.hide}
      onCancel={() => void ex.showNotFound()}
      onClose={ex.hide}
    >
      <PropertyList items={resultItems(result)} />
      {(result.skippedAliases ?? []).length > 0 ? <SkippedAliases list={result.skippedAliases ?? []} /> : null}
    </Dialog>
  );
}

/** The other name, its tag here with its kind, why it was skipped; nothing sorts. */
const skippedColumns = (): TableColumn<"name" | "tag" | "why">[] => [
  { key: "name", label: t("exchange.skipped.head.name"), width: "minmax(0, 1fr)" },
  { key: "tag", label: t("exchange.skipped.head.tag"), width: "minmax(0, 1fr)" },
  { key: "why", label: t("exchange.skipped.head.why"), width: "minmax(0, 1.4fr)" },
];

export interface SkippedAliasesProps {
  list: readonly SkippedAlias[];
}

/** "Other names skipped" (board 43, ADR 0049 §3): each would have named a tag of another kind. */
function SkippedAliases({ list }: SkippedAliasesProps): JSX.Element {
  return (
    <div class="exchange__skipped">
      <Heading title={t("exchange.skipped.title")} count={formatNumber(list.length)}>
        {t("exchange.skipped.text")}
      </Heading>
      <Table
        aria-label={t("exchange.skipped.title")}
        columns={skippedColumns()}
        rows={list}
        draw={(a) => ({ key: `${a.tag}:${a.text}`, cells: skippedCells(a) })}
      />
    </div>
  );
}

/** A skipped other name as a row. */
function skippedCells(a: SkippedAlias): string[] {
  const name = tagById(a.tag)?.name ?? "";
  const why = textFor(`tags.skipped.${a.reason}`) ?? a.reason;
  return [a.text, t("exchange.skipped.tag", { name, kind: kindName(a.kind) }), why];
}

/** What a file not found carried: its tags, a note, a description, its collections. */
export function carried(f: UnmatchedFile): string {
  const parts: string[] = [];
  if (f.tags > 0) parts.push(t("exchange.carried.tags", { count: f.tags }));
  if (f.note) parts.push(t("exchange.carried.note"));
  if (f.description) parts.push(t("exchange.carried.description"));
  const names = f.collections.map((c) => (c === "favourites" ? t("exchange.favourites") : c));
  if (names.length > 0) parts.push(t("exchange.carried.in", { names: formatList(names) }));
  return parts.length > 0 ? formatList(parts) : t("exchange.carried.nothing");
}

/** Why a file not found was not matched, when it is not simply missing. */
function why(f: UnmatchedFile): string {
  if (f.reason === "changed") return t("exchange.notFound.changed");
  if (f.reason === "several") return t("exchange.notFound.several");
  return carried(f);
}

export interface NotFoundDialogProps {
  d: ex.NotFoundDialog;
}

/** The files the last import did not match, with Look again and Save the list. */
function NotFoundDialog({ d }: NotFoundDialogProps): JSX.Element {
  const result = ex.now.value?.import;
  const count = result ? result.notFound + result.changed + result.several : d.files.length;
  return (
    <Dialog
      title={t("exchange.notFound.title")}
      confirm={t("exchange.notFound.close")}
      onConfirm={ex.close}
      onClose={ex.close}
    >
      <div class="exchange__form">
        <div class="exchange__head">
          <Heading title={t("exchange.notFound.title")} count={t("exchange.result.files", { count })}>
            {t("exchange.notFound.text")}
          </Heading>
          <Button size="sm" onClick={() => void ex.lookAgain()}>
            {t("exchange.notFound.lookAgain")}
          </Button>
          <Button
            size="sm"
            variant="plain"
            onClick={() => ex.saveList(t("exchange.notFound.saveTitle"), t("exchange.notFound.fileName"))}
          >
            {t("exchange.notFound.save")}
          </Button>
        </div>
        <div class="exchange__list--scroll">
          <Table
            aria-label={t("exchange.notFound.title")}
            columns={notFoundColumns()}
            rows={d.files}
            draw={(f) => ({ key: f.path, cells: [f.path, formatSize(f.size), why(f)] })}
            sticky
          />
        </div>
        {count > d.files.length ? (
          <span class="exchange__hint">{t("exchange.notFound.shown", { shown: formatNumber(d.files.length) })}</span>
        ) : null}
      </div>
    </Dialog>
  );
}

export interface RefusedDialogProps {
  d: ex.RefusedDialog;
}

/** An export of a newer version, or a file that is none: nothing was imported. */
function RefusedDialog({ d }: RefusedDialogProps): JSX.Element {
  const newer = d.reason === "newer";
  return (
    <Dialog
      title={t(newer ? "exchange.refused.newer.title" : "exchange.refused.notExport.title")}
      confirm={t("exchange.close")}
      onConfirm={ex.close}
      onClose={ex.close}
    >
      <div class="exchange__form">
        <span>
          {newer
            ? t("exchange.refused.newer.text", { version: d.version, supported: d.supported })
            : t("exchange.refused.notExport.text")}
        </span>
        <span class="exchange__path">{d.path}</span>
      </div>
    </Dialog>
  );
}
