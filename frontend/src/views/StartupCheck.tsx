// The check of library.db in the start-up window (design board 44): after
// an update of the app or an unclean end the file is checked before it
// opens; a damaged one is never updated, and the owner chooses the copy from
// before the last update, a new library, opening it anyway, or quitting.
// Nothing is deleted. The only markup written here is layout.

import type { JSX } from "preact";
import { useEffect, useRef } from "preact/hooks";
import type { LibraryCheck } from "../api";
import { errorText, formatDate, formatDateTime, formatSize, t } from "../i18n";
import * as up from "../startup";
import type { DamagedChoices } from "../startup";
import { Button, Dialog, InlineError, Progress, PropertyList } from "../ui";
import type { PropertyItem } from "../ui";
import { CopyFailed } from "./StartupRestore";
import { Updating } from "./StartupUpdate";
import { lastPart } from "../folderpath";
import { takeFocus } from "../ui/focus";

/** The check, then the update when one is due, or the choices for a damaged file. */
export function Checking(): JSX.Element {
  const round = up.round.value;
  useEffect(() => up.followCheck(), [round]);
  const now = up.checking.value;
  if (now?.state === "updating") return <Updating />;
  if (now?.state === "damaged") return <Damaged check={now} />;
  if (now?.state === "copy_failed") return <CopyFailed check={now} />;
  const restoring = now?.reason === "restore";
  return (
    <Dialog title={t(restoring ? "startup.restore.title" : "startup.check.title")} onClose={() => undefined}>
      <span class="startup__body">
        <span>{now ? reasonText(now) : ""}</span>
        <Progress value={up.checkPercent(now)} label={now ? progressLabel(now) : ""} />
      </span>
    </Dialog>
  );
}

/** Why the file is checked first. */
function reasonText(check: LibraryCheck): string {
  if (check.reason === "restore") return t("startup.restore.body", { date: formatDateTime(check.restoreMs) });
  if (check.reason === "unclean") return t("startup.check.unclean");
  if (check.reason === "damaged") return t("startup.check.damaged");
  return t("startup.check.updated", { version: check.version });
}

/** The file and how much of it is read; its size alone when the system cannot say. */
function progressLabel(check: LibraryCheck): string {
  const file = lastPart(check.reason === "restore" ? check.restorePath : check.path);
  if (check.done <= 0) return t("startup.check.size", { file, total: formatSize(check.total) });
  return t("startup.check.bytes", { file, done: formatSize(check.done), total: formatSize(check.total) });
}

export interface DamagedProps {
  check: LibraryCheck;
}

/** The file failed its check: what was found, and the choices in the board's order. The primary choice has the focus, never "Open it anyway". */
function Damaged({ check }: DamagedProps): JSX.Element {
  const choices = up.choicesFor(check);
  const copy = choices.first === "copy";
  const body = useRef<HTMLSpanElement>(null);
  useEffect(() => focusPrimary(body.current), []);
  return (
    <Dialog
      title={t("startup.damaged.title")}
      confirm={copy ? t("startup.damaged.useCopy", { date: formatDate(check.copyMs) }) : freshLabel(choices, true)}
      confirmBusy={up.choosing.value}
      cancel={t("startup.quit")}
      onConfirm={() => void (copy ? up.useCopy() : up.startFresh())}
      onCancel={() => void up.quit()}
      onClose={() => undefined}
    >
      <span class="startup__body" ref={body}>
        <Found check={check} />
        {copy ? (
          <PropertyList items={choiceRows(check, choices)} />
        ) : (
          <NoCopy check={check} fromExport={choices.fromExport} />
        )}
        {check.canOpen ? null : <span>{t("startup.damaged.noOpen")}</span>}
        <InlineError>{up.failed.value ? errorText(up.failed.value) : null}</InlineError>
        <OtherChoices choices={choices} />
      </span>
    </Dialog>
  );
}

/** Moves the focus from the first button of the dialog, where the browser puts it, to its primary one, the last. */
function focusPrimary(inside: HTMLElement | null): void {
  const buttons = inside?.closest("dialog")?.querySelectorAll<HTMLButtonElement>(".ap-dialog__actions button");
  takeFocus(buttons?.item(buttons.length - 1));
}

/** The button that starts a new library: filled from the export when there is one. */
function freshLabel(choices: DamagedChoices, short: boolean): string {
  if (!choices.fromExport) return t("startup.damaged.fresh");
  return short ? t("startup.damaged.freshImportShort") : t("startup.damaged.freshImport");
}

/** The file, and the first problem the check found. */
function Found({ check }: DamagedProps): JSX.Element {
  return (
    <>
      <span>{t("startup.damaged.body", { file: lastPart(check.path) })}</span>
      <span class="startup__path">{check.path}</span>
      <span>{t("startup.damaged.first")}</span>
      <span class="startup__path">{check.problem}</span>
    </>
  );
}

/** What each choice keeps and loses, when a copy is the first. */
function choiceRows(check: LibraryCheck, choices: DamagedChoices): PropertyItem[] {
  const rows: PropertyItem[] = [
    {
      label: t("startup.damaged.choice.copy"),
      value: t("startup.damaged.choice.copyText", { date: formatDateTime(check.copyMs) }),
    },
    choices.fromExport
      ? {
          label: t("startup.damaged.choice.import"),
          value: t("startup.damaged.choice.importText", { date: formatDate(check.exportMs) }),
        }
      : { label: t("startup.damaged.choice.fresh"), value: t("startup.damaged.choice.freshText") },
  ];
  if (choices.canOpen) {
    rows.push({ label: t("startup.damaged.choice.open"), value: t("startup.damaged.choice.openText") });
  }
  return rows;
}

export interface NoCopyProps {
  check: LibraryCheck;
  fromExport: boolean;
}

/** There is no copy: the export can fill a new library, or it starts empty. */
function NoCopy({ check, fromExport }: NoCopyProps): JSX.Element {
  if (!fromExport) return <span>{t("startup.damaged.noCopyNoExport")}</span>;
  return (
    <>
      <span>{t("startup.damaged.noCopy")}</span>
      <span class="startup__path">
        {t("startup.damaged.lastExport", { date: formatDate(check.exportMs), path: check.exportPath })}
      </span>
    </>
  );
}

export interface OtherChoicesProps {
  choices: DamagedChoices;
}

/** The choices that are not the primary one: a new library, open it anyway, both greyed while a choice is carried out; the log. */
function OtherChoices({ choices }: OtherChoicesProps): JSX.Element {
  const disabled = up.choosing.value;
  return (
    <span class="startup__choices">
      {choices.first === "copy" ? (
        <Button size="sm" disabled={disabled} onClick={() => void up.startFresh()}>
          {freshLabel(choices, false)}
        </Button>
      ) : null}
      {choices.canOpen ? (
        <Button size="sm" variant="plain" disabled={disabled} onClick={() => void up.openAnyway()}>
          {t("startup.damaged.openAnyway")}
        </Button>
      ) : null}
      <Button size="sm" variant="plain" onClick={() => void up.showLog()}>
        {t("startup.damaged.showLog")}
      </Button>
    </span>
  );
}
