// The end of an import from a folder (design board 54, panels 9, 11 and
// 12): the result with the first pictures of the folder it made, the list
// of the files skipped as already there with "Add the tags to these too",
// and the question before the import is undone. A double-click on a
// picture opens the look-only viewer over the folder's files (board 57).
// The only markup written here is layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import { showFileInFolder } from "../actions";
import type { FolderImport, FolderImportResult } from "../api";
import * as fi from "../folderimport";
import { t } from "../i18n";
import { lookInImport } from "../looks";
import { failedPictures, pictureFailed, pictureUrl } from "../picture";
import * as s from "../state";
import { Button, Dialog, GridTile, PropertyList } from "../ui";
import * as undo from "../undo";
import { SameRows } from "./FolderImport";

export interface ImportResultProps {
  now: FolderImport;
  result: FolderImportResult;
}

/** What the import did, with the way to the folder it made; nothing copied says so. */
export function ImportResult({ now, result }: ImportResultProps): JSX.Element {
  const close = (): void => void (fi.resultOpen.value = false);
  const place = `${now.intoName}\\${now.fromName}`;
  useEffect(() => void fi.readResultPictures(result.dest), [result.dest]);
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
  const open = (): void => {
    close();
    if (result.dest !== 0) void s.openDir(result.dest);
  };
  return (
    <Dialog
      title={t("folderImport.result.title", { count: result.copied, into: now.intoName })}
      confirm={t("folderImport.result.open", { path: place })}
      cancel={t("folderImport.result.done")}
      onConfirm={open}
      onCancel={close}
    >
      <PropertyList items={resultItems(now, result, place)} />
      <ResultPictures dest={result.dest} place={place} />
    </Dialog>
  );
}

export interface ResultPicturesProps {
  /** The folder the import made. */
  dest: number;
  /** Its place, for the viewer's counter. */
  place: string;
}

/** The first pictures of the folder the import made; a double-click opens one over all of them. Nothing until read. */
function ResultPictures({ dest, place }: ResultPicturesProps): JSX.Element | null {
  const got = fi.resultPictures.value;
  if (!got || got.dest !== dest || got.rows.length === 0) return null;
  const open = (id: number): void => lookInImport(got.ids, id, place, (file) => (fi.resultChosen.value = file));
  return (
    <div class="folder-import__pictures" role="group" aria-label={t("folderImport.result.pictures")}>
      {got.rows.map((r) => {
        const url = pictureUrl(r, failedPictures.value);
        return (
          <GridTile
            key={r.id}
            ratio="3 / 4"
            state={r.id === fi.resultChosen.value ? "selected" : "default"}
            title={r.name}
            alt={r.name}
            onDblClick={() => open(r.id)}
            {...(url === undefined ? {} : { src: url, onPictureError: () => pictureFailed(url) })}
          />
        );
      })}
    </div>
  );
}

/** The result line by line. */
function resultItems(
  now: FolderImport,
  r: FolderImportResult,
  place: string,
): { label: string; value: JSX.Element | string }[] {
  const items: { label: string; value: JSX.Element | string }[] = [
    {
      label: t("folderImport.plan.copiedLabel"),
      value: t("folderImport.result.copied", { count: r.copied, path: place }),
    },
  ];
  const same = now.plan?.same.length ?? 0;
  if (r.skipped > 0)
    items.push({
      label: t("folderImport.plan.skipped"),
      value: <Skipped count={r.skipped} same={same} path={now.library} />,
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
}

/** How many were skipped, and the way to the list of those already there. */
function Skipped({ count, same, path }: SkippedProps): JSX.Element {
  return (
    <span>
      {t("folderImport.result.skipped", { count, path })}{" "}
      {same > 0 ? (
        <Button size="sm" variant="plain" onClick={openSkipped}>
          {t("folderImport.result.showSkipped")}
        </Button>
      ) : null}
    </span>
  );
}

function openSkipped(): void {
  fi.resultOpen.value = false;
  fi.skippedOpen.value = true;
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
