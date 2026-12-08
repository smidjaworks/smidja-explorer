// The start-up window when the copy chosen for a restore failed its check
// (board 122, 7): the library was not changed; the owner opens it as it
// was, chooses another copy, or quits. The only markup written here is
// layout.

import type { JSX } from "preact";
import type { LibraryCheck, LibraryCopy, RestoreProblem } from "../api";
import { errorText, formatDateTime, t } from "../i18n";
import * as up from "../startup";
import { Button, Dialog, DIALOG_WIDE, InlineError, Table } from "../ui";
import { copyColumns, copyRow } from "./copyText";

export interface CopyFailedProps {
  check: LibraryCheck;
}

/** The copy failed its check: what was found, and the choices. */
export function CopyFailed({ check }: CopyFailedProps): JSX.Element {
  const offered = up.copiesOffered.value;
  return (
    <Dialog
      title={t("startup.restore.failed.title")}
      confirm={t("startup.restore.failed.keep")}
      cancel={t("startup.quit")}
      onConfirm={() => void up.keepLibrary()}
      onCancel={() => void up.quit()}
      onClose={() => undefined}
      width={DIALOG_WIDE}
    >
      <span class="startup__body">
        <span>{t(bodyKey(check), { date: formatDateTime(check.restoreMs) })}</span>
        <span class="startup__path">{check.problem}</span>
        {offered ? <OtherCopies copies={offered} /> : <ChooseAnother />}
        <InlineError>{up.failed.value ? errorText(up.failed.value) : null}</InlineError>
      </span>
    </Dialog>
  );
}

/** The sentence above the problem, by its code: the copy failed its check, or it was not put in place. */
function bodyKey(check: LibraryCheck): "startup.restore.failed.notPlaced" | "startup.restore.failed.body" {
  const notPlaced: RestoreProblem = "not_placed";
  return check.problemCode === notPlaced ? "startup.restore.failed.notPlaced" : "startup.restore.failed.body";
}

/** The button that lists the other copies. */
function ChooseAnother(): JSX.Element {
  return (
    <span class="startup__choices">
      <Button size="sm" variant="plain" onClick={() => void up.chooseAnother()}>
        {t("startup.restore.failed.another")}
      </Button>
    </span>
  );
}

export interface OtherCopiesProps {
  copies: readonly LibraryCopy[];
}

/** Every copy, newest first, one chosen, and the button that restores it. */
function OtherCopies({ copies }: OtherCopiesProps): JSX.Element {
  return (
    <>
      <Table
        aria-label={t("copies.dialog.list")}
        columns={copyColumns()}
        rows={copies}
        draw={copyRow}
        chosen={up.copyChosen.value}
        onChoose={(c) => (up.copyChosen.value = c.path)}
        empty={{ title: t("copies.dialog.none") }}
      />
      <span class="startup__choices">
        <Button size="sm" disabled={up.copyChosen.value === ""} onClick={() => void up.restoreFrom()}>
          {t("startup.restore.failed.use")}
        </Button>
      </span>
    </>
  );
}
