// The questions of the tag manager (design board 32): merging one tag into
// another, deleting a tag, and deleting every tag on no file. Cancel comes
// first, so it is where the keyboard lands: there is no undo before phase 3.

import type { JSX } from "preact";
import type { Tag } from "../api";
import { t } from "../i18n";
import * as tm from "../tagmanager";
import { Dialog } from "../ui";

/** The question on screen, or nothing. */
export function TagManagerDialogs(): JSX.Element | null {
  const into = tm.mergeInto.value;
  const from = tm.current();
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

/** Merge the chosen tag into another? */
function MergeDialog({ from, into }: MergeDialogProps): JSX.Element {
  return (
    <Dialog
      title={t("tagman.merge.title", { from: from.name, into: into.name })}
      cancel={t("tagman.cancel")}
      confirm={t("tagman.merge.confirm")}
      onCancel={tm.cancel}
      onConfirm={() => void tm.confirmMerge()}
    >
      {t("tagman.merge.body", { count: from.count, from: from.name, into: into.name })}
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
