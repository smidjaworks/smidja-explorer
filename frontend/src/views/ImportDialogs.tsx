// The import on screen (design board 43, panels 5 to 9): where the folders
// of the export are now, its progress, its result, the files not found,
// and an export refused. The only markup written here is layout.

import type { JSX } from "preact";
import type { Exchange, ExportHeader, SkippedAlias, UnmatchedFile } from "../api";
import * as ex from "../exchange";
import { errorText, formatDateTime, formatList, formatNumber, formatSize, t, textFor } from "../i18n";
import { tagById } from "../tagging";
import {
  Button,
  Checkbox,
  Dialog,
  Heading,
  ListRow,
  Picker,
  Progress,
  PropertyList,
  type ListCell,
  type PropertyItem,
} from "../ui";
import { heldText } from "./Exchange";
import { kindName } from "./kindText";

const ROOT_COLUMNS = "minmax(0, 1fr) minmax(0, 1fr) 140px";
const NOT_FOUND_COLUMNS = "minmax(0, 1fr) 90px minmax(0, 1fr)";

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
      title={t("exchange.roots.title", { name: ex.baseName(d.header.path) })}
      confirm={t("exchange.roots.confirm")}
      cancel={t("exchange.roots.cancel")}
      onConfirm={() => void ex.confirmImport()}
      onCancel={ex.close}
    >
      <div class="exchange__form">
        <PropertyList items={headerItems(d.header)} />
        <div class="exchange__list">
          <ListRow
            header
            columns={ROOT_COLUMNS}
            cells={[t("exchange.roots.inExport"), t("exchange.roots.here"), t("exchange.roots.files")]}
          />
          {d.header.roots.map((r) => (
            <ListRow key={r.id} columns={ROOT_COLUMNS} cells={rootCells(r, d.choices)} />
          ))}
        </div>
        {open.map((r) => (
          <RootChooser key={r.id} path={r.path} choice={d.choices.find((c) => c.id === r.id)} />
        ))}
        <span class="exchange__hint">{t("exchange.roots.hint")}</span>
        {d.error ? <span class="exchange__error">{errorText(d.error)}</span> : null}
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
  return [{ text: r.path, mono: true }, here, { text: formatNumber(r.files), mono: true }];
}

export interface RootChooserProps {
  path: string;
  choice: ex.RootChoice | undefined;
}

/** The picker of a folder not found at its path, and Leave it out. */
function RootChooser({ path, choice }: RootChooserProps): JSX.Element | null {
  if (!choice) return null;
  const name = ex.baseName(path.replace(/[\\/]+$/, "")) || path;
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
    ? t("exchange.importing.held", { why: heldText(now.held), ...read })
    : t("exchange.importing.reading", read);
  const values = { done: formatNumber(now.done), total: formatNumber(now.total) };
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
  const skipped = r.aliasesSkipped;
  add(skipped, t("exchange.result.aliasesSkipped"), t("exchange.result.aliasesSkippedValue", { count: skipped }));
  return items;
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

/** The other name, its tag here with its kind, why it was skipped. */
const SKIPPED_COLUMNS = "minmax(0, 1fr) minmax(0, 1fr) minmax(0, 1.4fr)";

export interface SkippedAliasesProps {
  list: readonly SkippedAlias[];
}

/** "Other names skipped" (board 43, ADR 0049 §3): each would have named a tag of another kind. */
function SkippedAliases({ list }: SkippedAliasesProps): JSX.Element {
  const head = [t("exchange.skipped.head.name"), t("exchange.skipped.head.tag"), t("exchange.skipped.head.why")];
  return (
    <div class="exchange__skipped">
      <Heading title={t("exchange.skipped.title")} count={formatNumber(list.length)}>
        {t("exchange.skipped.text")}
      </Heading>
      <div role="table" aria-label={t("exchange.skipped.title")}>
        <ListRow header columns={SKIPPED_COLUMNS} cells={head} />
        {list.map((a) => (
          <ListRow key={`${a.tag}:${a.text}`} columns={SKIPPED_COLUMNS} cells={skippedCells(a)} />
        ))}
      </div>
    </div>
  );
}

/** A skipped other name as a row. */
function skippedCells(a: SkippedAlias): string[] {
  const name = tagById(a.tag)?.name ?? "";
  const why = textFor(`tags.skipped.${a.reason}`) ?? a.reason;
  return [a.text, t("exchange.skipped.tag", { name, kind: kindName(a.kind) }), why];
}

/** What a file not found carried: its tags, a note, its collections. */
export function carried(f: UnmatchedFile): string {
  const parts: string[] = [];
  if (f.tags > 0) parts.push(t("exchange.carried.tags", { count: f.tags }));
  if (f.note) parts.push(t("exchange.carried.note"));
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
        <div class="exchange__list exchange__list--scroll">
          <ListRow
            header
            columns={NOT_FOUND_COLUMNS}
            cells={[t("exchange.roots.inExport"), t("exchange.notFound.size"), t("exchange.notFound.carried")]}
          />
          {d.files.map((f) => (
            <ListRow
              key={f.path}
              columns={NOT_FOUND_COLUMNS}
              cells={[{ text: f.path, mono: true }, { text: formatSize(f.size), mono: true }, why(f)]}
            />
          ))}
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
