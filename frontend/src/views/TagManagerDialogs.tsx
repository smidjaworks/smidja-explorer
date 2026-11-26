// The questions of the tag manager (design boards 32 and 38): merging one
// tag into another, of the same kind or another, deleting a tag, and deleting every tag on no file. Cancel comes
// first, so it is where the keyboard lands: there is no undo before phase 3.

import type { JSX } from "preact";
import type { Tag } from "../api";
import { t } from "../i18n";
import * as tm from "../tagmanager";
import { Dialog } from "../ui";
import { kindName } from "./TagField";

/** The question on screen, or nothing. */
export function TagManagerDialogs(): JSX.Element | null {
  const into = tm.mergeInto.value;
  const from = tm.mergeSource();
  if (into && from) return <MergeDialog from={from} into={into} />;
  const what = tm.deleting.value;
  if (what === "empty") return <DeleteEmptyDialog />;
  if (what) return <DeleteDialog tag={what} />;
  return null;
}

export interface MergeDialogProps {
  from: Tag;
  into: Tag;
}

/** The words of the merge question: of one kind, or of two (board 38). */
function mergeWords(from: Tag, into: Tag): { title: string; body: string[] } {
  const kinds = from.type !== into.type;
  const title = kinds
    ? t("tagman.merge.titleKinds", {
        from: from.name,
        into: into.name,
        fromKind: kindName(from.type),
        intoKind: kindName(into.type),
      })
    : t("tagman.merge.title", { from: from.name, into: into.name });
  const files =
    from.count === 0
      ? t("tagman.merge.noFiles")
      : kinds
        ? t("tagman.merge.filesKind", { count: from.count, kind: kindName(into.type) })
        : t("tagman.merge.files", { count: from.count, into: into.name });
  const body = [files];
  if (from.suggested > 0) body.push(t("tagman.merge.suggestions", { count: from.suggested }));
  body.push(kinds ? t("tagman.merge.kinds") : t("tagman.merge.name", { from: from.name, into: into.name }));
  return { title, body };
}

/** Merge one tag into another? It says how many files and suggestions move. */
function MergeDialog({ from, into }: MergeDialogProps): JSX.Element {
  const words = mergeWords(from, into);
  return (
    <Dialog
      title={words.title}
      cancel={t("tagman.cancel")}
      confirm={t("tagman.merge.confirm")}
      onCancel={tm.cancel}
      onConfirm={() => void tm.confirmMerge()}
    >
      {words.body.join(" ")}
    </Dialog>
  );
}

export interface DeleteDialogProps {
  tag: Tag;
}

/** Delete one tag? */
function DeleteDialog({ tag }: DeleteDialogProps): JSX.Element {
  return (
    <Dialog
      title={t("tagman.delete.title", { name: tag.name })}
      cancel={t("tagman.cancel")}
      confirm={t("tagman.delete")}
      onCancel={tm.cancel}
      onConfirm={() => void tm.confirmDelete()}
    >
      {t("tagman.delete.body", { count: tag.count })}
    </Dialog>
  );
}

/** Delete every tag on no file? */
function DeleteEmptyDialog(): JSX.Element {
  const count = tm.counts(tm.tags.value).empty;
  return (
    <Dialog
      title={t("tagman.deleteEmpty.title", { count })}
      cancel={t("tagman.cancel")}
      confirm={t("tagman.deleteEmpty")}
      onCancel={tm.cancel}
      onConfirm={() => void tm.confirmDelete()}
    >
      {t("tagman.deleteEmpty.body")}
    </Dialog>
  );
}
