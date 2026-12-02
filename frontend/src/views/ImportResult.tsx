// The end of an import from a folder (design board 54, panels 9, 11 and
// 12), and its result read again from History, its toast or the pill
// (board 63): what it did, with the first pictures of the folder it made as
// it is now; the list of the files skipped as already there with "Add the
// tags to these too"; and the question before the import is undone. A
// double-click on a picture opens the look-only viewer over the folder's
// files (board 57). The only markup written here is layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import { showFileInFolder } from "../actions";
import type { FileRow, FolderImport, FolderImportResult, SimilarFolder, Step } from "../api";
import { findSimilarOf, isFindKey } from "../findsimilar";
import * as fi from "../folderimport";
import { formatDayMonth, formatNumber, formatTime, t } from "../i18n";
import { lookInImport } from "../looks";
import { failedPictures, pictureFailed, pictureUrl } from "../picture";
import { pointOf, showMenu } from "../picturemenu";
import * as s from "../state";
import * as tiles from "../tilesize";
import { Button, Dialog, GridTile, Heading, PropertyList, Status } from "../ui";
import * as undo from "../undo";
import { SameRows } from "./FolderImport";
import { PictureMenu } from "./PictureMenu";
import { tileAction } from "./TileFind";
import { dayOf } from "./stepText";

export interface ImportResultProps {
  now: FolderImport;
  result: FolderImportResult;
}

/** What the import that ran last did, with the way to the folder it made; nothing copied says so. */
export function ImportResult({ now, result }: ImportResultProps): JSX.Element {
  const close = (): void => void (fi.resultOpen.value = false);
  if (result.copied === 0) {
    return (
      <Dialog
        title={t("folderImport.nothing.title")}
        confirm={t("folderImport.close")}
        onConfirm={close}
        onClose={close}
      >
        {t("folderImport.nothing.text", { name: now.fromName, path: now.library })}
      </Dialog>
    );
  }
  return <DoneResult view={fi.lastView(now, result)} onClose={close} />;
}

/** The result kept with a step of History, read again (board 63), or nothing. */
export function KeptResult(): JSX.Element | null {
  const k = fi.kept.value;
  if (!k) return null;
  const step = undo.history.value?.steps.find((st) => st.id === k.step) ?? null;
  const view = fi.keptView(k, step, fi.now.value);
  if (step?.state === "undone") return <UndoneResult view={view} step={step} onClose={fi.closeKept} />;
  return <DoneResult view={view} onClose={fi.closeKept} />;
}

export interface DoneResultProps {
  view: fi.ResultView;
  onClose: () => void;
}

/** The result of an import that is done: the counts, the folder's pictures, and the way to it. */
function DoneResult({ view, onClose }: DoneResultProps): JSX.Element {
  const { result, step } = view;
  const open = (): void => {
    onClose();
    if (result.dest !== 0) void s.openDir(result.dest);
  };
  return (
    <Dialog
      title={t("folderImport.result.title", { count: result.copied, into: view.intoName })}
      confirm={t("folderImport.result.open", { path: view.place })}
      cancel={t("folderImport.result.done")}
      onConfirm={open}
      onCancel={onClose}
    >
      {step ? <MadeLine step={step} from={view.from} /> : null}
      <PropertyList items={resultItems(view, onClose)} />
      <ResultPictures
        dest={result.dest}
        place={view.place}
        fresh={step ? `${step.id}/${step.state}` : "last"}
        onLeave={onClose}
      />
      <PictureMenu inDialog />
    </Dialog>
  );
}

export interface UndoneResultProps {
  view: fi.ResultView;
  step: Step;
  onClose: () => void;
}

/** The result of an import undone since: what it did, no pictures, and Redo the import while Ctrl+Y would do it (Q4). */
function UndoneResult({ view, step, onClose }: UndoneResultProps): JSX.Element {
  const redo = fi.redoable(undo.history.value, step.id);
  const again = (): void => void undo.redo();
  return (
    <Dialog
      title={t("folderImport.result.title", { count: view.result.copied, into: view.intoName })}
      confirm={t(redo ? "folderImport.result.redo" : "folderImport.result.done")}
      {...(redo ? { cancel: t("folderImport.result.done"), onCancel: onClose } : {})}
      onConfirm={redo ? again : onClose}
      onClose={onClose}
    >
      <MadeLine step={step} from={view.from} />
      <Status tone="warn" icon="rotate-left" detail={undoneAt(step.undoneMs)}>
        {t("folderImport.result.undone")}
      </Status>
      <p class="hint folder-import__text">{t("folderImport.result.undoneText")}</p>
      <PropertyList items={resultItems(view, onClose)} />
    </Dialog>
  );
}

export interface MadeLineProps {
  step: Step;
  from: string;
}

/** When the import was made, and where from: said when a result is read again. */
function MadeLine({ step, from }: MadeLineProps): JSX.Element {
  const at = step.createdMs;
  const values = { time: formatTime(at), from };
  const day = dayOf(at);
  let text = t("folderImport.result.madeEarlier", { ...values, day: formatDayMonth(at) });
  if (day === "today") text = t("folderImport.result.madeToday", values);
  if (day === "yesterday") text = t("folderImport.result.madeYesterday", values);
  return <p class="hint folder-import__text">{text}</p>;
}

/** When an import was undone, after "Undone". */
function undoneAt(ms: number): string {
  const time = formatTime(ms);
  const day = dayOf(ms);
  if (day === "today") return t("folderImport.result.undoneToday", { time });
  if (day === "yesterday") return t("folderImport.result.undoneYesterday", { time });
  return t("folderImport.result.undoneEarlier", { time, day: formatDayMonth(ms) });
}

export interface ResultPicturesProps {
  /** The folder the import made. */
  dest: number;
  /** Its place, for the viewer's counter. */
  place: string;
  /** What the pictures are read again for: another step, or its state since. */
  fresh: string;
  /** Closes the dialog before Find similar opens its tab (board 71). */
  onLeave: () => void;
}

/** Shift+S on a picture's Find similar (board 71): the file whose tile holds the focus. */
function findKey(e: KeyboardEvent, rows: readonly FileRow[], folder: SimilarFolder, leave: () => void): void {
  if (!isFindKey(e) || !(e.target instanceof Element)) return;
  const id = Number(e.target.closest("[data-file]")?.getAttribute("data-file"));
  const row = rows.find((r) => r.id === id);
  if (!row) return;
  e.preventDefault();
  leave();
  void findSimilarOf([row], folder);
}

/** The first pictures of the folder the import made as it is now, with how many it holds; a double-click opens one over all of them; each has Find similar on its tile and in its menu. Nothing until read. */
function ResultPictures({ dest, place, fresh, onLeave }: ResultPicturesProps): JSX.Element | null {
  const key = `${dest}/${fresh}`;
  useEffect(() => void fi.readResultPictures(dest, key), [dest, key]);
  const got = fi.resultPictures.value;
  if (!got || got.key !== key || got.rows.length === 0) return null;
  const open = (id: number): void => lookInImport(got.ids, id, place, (file) => (fi.resultChosen.value = file));
  const folder: SimilarFolder = { dir: dest, name: place.slice(place.lastIndexOf("\\") + 1) };
  const menu = (e: MouseEvent, r: FileRow): void => {
    e.preventDefault();
    showMenu({ at: pointOf(e), rows: [r], open: () => open(r.id), folder, leave: onLeave, inDialog: true });
  };
  const height = tiles.size.value;
  const large = tiles.wantsLargeAt(height);
  return (
    <div class="folder-import__result">
      <Heading level={4} title={t("folderImport.result.in", { path: place })} count={formatNumber(got.ids.length)} />
      <div
        class="folder-import__pictures"
        style={`--tile: ${height}px`}
        role="group"
        aria-label={t("folderImport.result.pictures")}
        onKeyDown={(e) => findKey(e, got.rows, folder, onLeave)}
      >
        {got.rows.map((r) => {
          const url = pictureUrl(r, failedPictures.value, large);
          return (
            <div key={r.id} data-file={r.id} onContextMenu={(e) => menu(e, r)}>
              <GridTile
                height={height}
                state={r.id === fi.resultChosen.value ? "selected" : "default"}
                title={r.name}
                alt={r.name}
                onDblClick={() => open(r.id)}
                {...tileAction(r, folder, onLeave)}
                {...(url === undefined ? {} : { src: url, onPictureError: () => pictureFailed(url) })}
              />
            </div>
          );
        })}
      </div>
      <p class="hint folder-import__text">{t("folderImport.result.asNow", { path: place })}</p>
    </div>
  );
}

type ResultItem = { label: string; value: JSX.Element | string };

/** The result line by line. */
function resultItems(view: fi.ResultView, close: () => void): ResultItem[] {
  const r = view.result;
  const items: ResultItem[] = [
    {
      label: t("folderImport.plan.copiedLabel"),
      value: t("folderImport.result.copied", { count: r.copied, path: view.place }),
    },
  ];
  if (r.skipped > 0)
    items.push({
      label: t("folderImport.plan.skipped"),
      value: <Skipped count={r.skipped} same={view.same} path={view.library} onShow={close} />,
    });
  if (r.tags > 0) {
    items.push({
      label: t("folderImport.result.tags"),
      value: t("folderImport.result.tagsValue", { count: r.tags, forAll: r.forAll, fromNames: r.fromNames }),
    });
  }
  if (r.newTags.length > 0) items.push({ label: t("folderImport.result.newTags"), value: newTagsText(r.newTags) });
  return items;
}

const NEW_SHOWN = 1;

/** The tags the import made: the first and how many more. */
function newTagsText(names: readonly string[]): string {
  const first = names.slice(0, NEW_SHOWN).join(", ");
  const more = names.length - NEW_SHOWN;
  if (more <= 0) return t("folderImport.result.newTagsFew", { count: names.length, names: first });
  return t("folderImport.result.newTagsMore", { count: names.length, names: first, more });
}

export interface SkippedProps {
  count: number;
  same: number;
  path: string;
  /** Closes the result's dialog as the list opens. */
  onShow: () => void;
}

/** How many were skipped, and the way to the list of those already there. */
function Skipped({ count, same, path, onShow }: SkippedProps): JSX.Element {
  const show = (): void => {
    onShow();
    fi.skippedOpen.value = true;
  };
  return (
    <span>
      {path === ""
        ? t("folderImport.result.skippedThere", { count })
        : t("folderImport.result.skipped", { count, path })}{" "}
      {same > 0 ? (
        <Button size="sm" variant="plain" onClick={show}>
          {t("folderImport.result.showSkipped")}
        </Button>
      ) : null}
    </span>
  );
}

/** The import's pill once its toast has gone (board 54): Import done, with Show for its result; while no transfer shows its own. */
export function ImportDonePill(): JSX.Element | null {
  const result = fi.now.value?.result;
  if (!fi.donePill.value || !result || result.copied === 0) return null;
  return (
    <Status shape="pill" ground="raised" tone="ok" action={t("transfer.show")} onAction={fi.showLast}>
      {t("folderImport.done", { count: result.copied })}
    </Status>
  );
}

/** The files skipped as already in the library folder: their tags, the list as text, each opened in its folder. */
export function SkippedList(): JSX.Element | null {
  const now = fi.now.value;
  const plan = now?.plan;
  if (!now || !plan) return null;
  const close = (): void => void (fi.skippedOpen.value = false);
  const tagged = now.result?.taggedSkipped ?? false;
  const show = (id: number): void => {
    close();
    void showFileInFolder(id);
  };
  return (
    <Dialog
      title={t("folderImport.skipped.title", { count: plan.same.length })}
      confirm={t("folderImport.close")}
      onConfirm={close}
      onClose={close}
    >
      <p class="folder-import__text">{t("folderImport.skipped.text", { path: plan.library })}</p>
      <div class="folder-import__actions">
        <Button size="sm" disabled={tagged} onClick={() => void fi.tagSkipped()}>
          {t(tagged ? "folderImport.skipped.tagged" : "folderImport.skipped.tag")}
        </Button>
        <Button
          size="sm"
          variant="plain"
          onClick={() =>
            void fi.saveSkipped(
              t("folderImport.skipped.saveTitle"),
              t("folderImport.skipped.fileName", { name: plan.fromName }),
            )
          }
        >
          {t("folderImport.skipped.save")}
        </Button>
      </div>
      <SameRows now={now} onOpen={show} />
    </Dialog>
  );
}

/** Asked before an import is undone: the copies go to the recycle bin (ADR 0033). */
export function ImportUndoDialog(): JSX.Element | null {
  const step = undo.asking.value;
  if (!step) return null;
  return (
    <Dialog
      title={t("folderImport.undo.title", { count: step.files })}
      confirm={t("folderImport.undo.go")}
      cancel={t("folderImport.cancel")}
      onConfirm={() => void undo.confirmAsked()}
      onCancel={undo.dropAsked}
    >
      {t("folderImport.undo.text", { name: step.args["from"] ?? "" })}
    </Dialog>
  );
}
