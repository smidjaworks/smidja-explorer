// The export on screen (design board 43, panels 2 to 4): its dialog, the
// progress dialog of the export or import that runs, which can be closed
// while the work goes on, the pill that then shows it, the toast at the end,
// and the dialog when a job failed. The import's own dialogs are in
// ImportDialogs.tsx. The only markup written here is layout.

import type { JSX } from "preact";
import type { Exchange } from "../api";
import * as ex from "../exchange";
import * as jobs from "../jobs";
import { errorText, formatNumber, formatPercent, formatSize, t } from "../i18n";
import {
  Dialog,
  Field,
  Picker,
  Progress,
  PropertyList,
  Status,
  Toast,
  type PropertyItem,
  type ToastAction,
} from "../ui";
import { ImportProgress, ImportResult } from "./ImportDialogs";

/** What the export's dialog lists: what is in it, how many files, what is not, and about how big. */
function exportItems(d: ex.ExportDialog): PropertyItem[] {
  const files = t("exchange.export.filesValue", {
    files: formatNumber(d.plan.files),
    all: formatNumber(d.plan.allFiles),
  });
  return [
    {
      label: t("exchange.export.in"),
      value: t(d.collection ? "exchange.export.inCollection" : "exchange.export.inValue"),
    },
    { label: t("exchange.export.files"), value: files },
    { label: t("exchange.export.notIn"), value: t("exchange.export.notInValue") },
    { label: t("exchange.export.size"), value: t("exchange.export.sizeValue", { size: formatSize(d.plan.bytes) }) },
  ];
}

/** The name of the collection exported alone, Favourites in the active language. */
export const collectionName = (name: string, builtin: string): string =>
  builtin === "favourites" ? t("exchange.favourites") : name;

export interface ExportFormProps {
  d: ex.ExportDialog;
}

/** The export's dialog: what goes in, the folder, the file name, and why a choice was refused. */
export function ExportForm({ d }: ExportFormProps): JSX.Element {
  const title = d.collection
    ? t("exchange.export.titleCollection", { name: collectionName(d.plan.collection, d.plan.builtin) })
    : t("exchange.export.title");
  return (
    <Dialog
      title={title}
      confirm={t("exchange.export.confirm")}
      cancel={t("exchange.export.cancel")}
      onConfirm={() => void ex.confirmExport()}
      onCancel={ex.close}
    >
      <div class="exchange__form">
        <PropertyList items={exportItems(d)} />
        <Picker
          label={t("exchange.export.saveIn")}
          value={d.folder}
          mono
          fill
          onClick={() => void ex.chooseFolder(t("exchange.export.pick"))}
        />
        <Field
          label={t("exchange.export.name")}
          value={d.name}
          spellcheck={false}
          {...(d.error ? { error: errorText(d.error) } : {})}
          onChange={ex.setName}
        />
      </div>
    </Dialog>
  );
}

/** Why a job waits, in words. */
export function heldText(reason: string): string {
  if (reason === "user_pause") return t("exchange.held.paused");
  if (reason === "game") return t("exchange.held.game");
  if (reason === "battery") return t("exchange.held.battery");
  return t("exchange.held.other");
}

export interface ExportProgressProps {
  now: Exchange;
}

/** The export's progress: the files written, or why it waits. */
function ExportProgress({ now }: ExportProgressProps): JSX.Element {
  const values = { done: formatNumber(now.done), total: formatNumber(now.total) };
  const label = now.held
    ? t("exchange.exporting.held", { why: heldText(now.held), ...values })
    : t("exchange.exporting.progress", values);
  return (
    <Dialog
      title={t("exchange.exporting.title")}
      confirm={t("exchange.hide")}
      cancel={t("exchange.stop")}
      onConfirm={ex.hide}
      onCancel={ex.stop}
      onClose={ex.hide}
    >
      <div class="exchange__form">
        <span>{t("exchange.exporting.body")}</span>
        <Progress value={now.done} max={Math.max(now.total, 1)} tone={now.held ? "warn" : "accent"} label={label} />
      </div>
    </Dialog>
  );
}

/** The dialog open of the export and the import, if one is. */
export function ExchangeDialogs(): JSX.Element | null {
  const d = ex.dialog.value;
  if (d?.kind === "export") return <ExportForm d={d} />;
  if (d?.kind === "failed") return <FailedDialog d={d} />;
  if (d) return null; // the import's, in ImportDialogs
  const now = ex.now.value;
  if (!now || !ex.shown.value) return null;
  if (ex.running(now)) return now.kind === "export" ? <ExportProgress now={now} /> : <ImportProgress now={now} />;
  return now.kind === "import" && now.import ? <ImportResult result={now.import} /> : null;
}

export interface FailedDialogProps {
  d: ex.FailedDialog;
}

/** A job that failed, and why. */
function FailedDialog({ d }: FailedDialogProps): JSX.Element {
  return (
    <Dialog
      title={t(d.job === "export" ? "exchange.failed.export" : "exchange.failed.import")}
      confirm={t("exchange.close")}
      onConfirm={ex.close}
      onClose={ex.close}
    >
      {errorText(d.error)}
    </Dialog>
  );
}

/** The pill of a job whose dialog is closed: how far it is; Pause or Resume the background work. */
export function ExchangePill(): JSX.Element | null {
  const now = ex.now.value;
  if (!ex.running(now) || !now || ex.shown.value) return null;
  const percent = formatPercent(ex.share(now));
  const paused = now.held === "user_pause";
  const text = t(now.kind === "export" ? "exchange.pill.export" : "exchange.pill.import", { percent });
  const action = now.held && !paused ? undefined : t(paused ? "exchange.pill.resume" : "exchange.pill.pause");
  return (
    <Status
      shape="pill"
      tone={now.held ? "warn" : "ok"}
      {...(action ? { action } : {})}
      onAction={() => void (paused ? jobs.resume() : jobs.pause())}
      onOpen={ex.show}
    >
      {text}
    </Status>
  );
}

/** The toast at the end of a job: the export with Show in Explorer, the import with Undo. It goes in the one ToastHost. */
export function ExchangeToast(): JSX.Element | null {
  const told = ex.told.value;
  if (!told) return null;
  return (
    <Toast
      key={ex.toastKey()}
      actions={actionsOf(told)}
      onClose={ex.dismissToast}
      onTimeout={ex.dismissToast}
      closeLabel={t("toast.close")}
    >
      {sentenceOf(told)}
    </Toast>
  );
}

/** What the toast at the end of a job says. */
function sentenceOf(told: ex.Told): string {
  if (told.kind === "exported") return t("exchange.exported", { count: told.files, name: told.name });
  if (told.kind === "imported") return t("exchange.imported", { count: told.files });
  return t("exchange.importUndone");
}

/** The toast's button: Show in Explorer after an export, Undo after an import. */
function actionsOf(told: ex.Told): ToastAction[] {
  if (told.kind === "exported") return [{ label: t("exchange.showInExplorer"), onClick: ex.reveal }];
  if (told.kind === "imported") return [{ label: t("exchange.undo"), onClick: () => void ex.undoImport(told.step) }];
  return [];
}
