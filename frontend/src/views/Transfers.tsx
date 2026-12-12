// Copies and moves on screen (design board 23): the progress dialog, which
// can be closed while the work goes on; the pill that then shows it; the
// question when a name is taken; and the banner when files failed.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import type { Transfer } from "../api";
import * as fi from "../folderimport";
import { heldFor } from "../holds";
import { formatDate, formatPercent, formatSize, t } from "../i18n";
import * as tr from "../transfers";
import { Banner, Button, Checkbox, Dialog, ListRow, Progress, Status } from "../ui";
import { ImportDonePill } from "./ImportResult";

/** The progress line: what is done of what, and the time left when it can be told. */
function bytesLine(now: Transfer): string {
  const done = formatSize(now.bytesDone);
  const total = formatSize(now.bytes);
  const left = tr.secondsLeft(now, Date.now());
  if (left === undefined) return t("transfer.bytes", { done, total });
  const time =
    left < 90
      ? t("transfer.leftSeconds", { count: left })
      : t("transfer.leftMinutes", { count: Math.round(left / 60) });
  return t("transfer.bytesLeft", { done, total, left: time });
}

/** The dialog's title: counting, then how many of how many files; an import names where from and where to. */
function progressTitle(now: Transfer): string {
  if (now.kind === "import")
    return t("folderImport.importing", { from: now.destName, into: fi.now.value?.intoName ?? "" });
  const move = now.op === "move";
  if (now.files === 0) return t(move ? "transfer.counting.move" : "transfer.counting.copy", { dest: now.destName });
  const values = { done: now.filesDone, count: now.files, dest: now.destName };
  return t(move ? "transfer.progress.move" : "transfer.progress.copy", values);
}

/** The progress of the transfer that runs, while its dialog is open and no question is asked. */
export function TransferDialog(): JSX.Element | null {
  const now = tr.current.value;
  if (!now || tr.shown.value !== now.id || now.phase === "asking") return null;
  const title = progressTitle(now);
  const importing = now.kind === "import";
  return (
    <Dialog
      title={title}
      cancel={t(importing ? "folderImport.stop" : "transfer.cancel")}
      confirm={t("transfer.hide")}
      onCancel={tr.cancel}
      onConfirm={tr.hide}
      onClose={tr.hide}
    >
      <Progress
        value={now.filesDone}
        max={Math.max(now.files, 1)}
        tone={now.held ? "warn" : "accent"}
        {...labelOf(now)}
        aria-label={title}
      />
      <p class="transfer-bytes">{bytesLine(now)}</p>
      {importing ? <p class="hint">{t("folderImport.importing.text")}</p> : null}
    </Dialog>
  );
}

/** Under the bar of an import, or of a transfer held: how many of how many, and why it waits. */
function labelOf(now: Transfer): { label?: string } {
  const values = { done: now.filesDone, count: now.files };
  if (now.held) return { label: t("transfer.held", { why: heldFor(now.held), ...values }) };
  return now.kind === "import" ? { label: t("folderImport.copying", values) } : {};
}

/** The pill of a transfer whose dialog is closed: how far it is, and Show; with none, an import done whose result was not shown. */
export function TransferPill(): JSX.Element | null {
  const now = tr.current.value;
  if (!now) return <ImportDonePill />;
  if (tr.shown.value === now.id) return null;
  const text =
    now.kind === "import"
      ? t("folderImport.pill", { percent: formatPercent(now.files > 0 ? now.filesDone / now.files : 0) })
      : t(now.op === "move" ? "transfer.pill.move" : "transfer.pill.copy", { done: now.filesDone, count: now.files });
  return (
    <Status shape="pill" tone="ok" action={t("transfer.show")} onAction={tr.show} onOpen={tr.show}>
      {text}
    </Status>
  );
}

/** The sizes and dates of the two files, and the name Keep both gives. */
function clashBody(now: Transfer): string {
  const clash = now.clash;
  if (!clash) return "";
  if (clash.hidden) return t("transfer.clash.hidden", { keepName: clash.keepName });
  return t("transfer.clash.body", {
    hereSize: formatSize(clash.hereSize),
    hereDate: formatDate(clash.hereMs),
    arrivingSize: formatSize(clash.arrivingSize),
    arrivingDate: formatDate(clash.arrivingMs),
    keepName: clash.keepName,
  });
}

/** The clash question's way out: stops the whole copy, move or import. */
function stopLabel(now: Transfer): string {
  if (now.kind === "import") return t("folderImport.stop");
  return t(now.op === "move" ? "transfer.clash.stop.move" : "transfer.clash.stop.copy");
}

/** Asked when a file arrives where one of the same name is: skip, keep both, or replace when deleting is on. */
export function ClashDialog(): JSX.Element | null {
  const now = tr.asking.value;
  if (!now?.clash) return null;
  return <ClashQuestion key={`${now.id}/${now.clash.name}`} now={now} />;
}

export interface ClashQuestionProps {
  now: Transfer;
}

/** One question; "do the same" starts ticked for each. Esc skips this file only; the quiet button stops the rest. */
export function ClashQuestion({ now }: ClashQuestionProps): JSX.Element {
  const [same, setSame] = useState(true);
  const forAll = same && now.clashesLeft > 0;
  const mayReplace = now.mayReplace && now.clash?.hidden !== true; // what is hidden is not replaced unseen
  return (
    <Dialog
      title={t("transfer.clash.title", { name: now.clash?.name ?? "", dest: now.clash?.dirName || now.destName })}
      cancel={t("transfer.clash.skip")}
      confirm={t("transfer.clash.keepBoth")}
      onCancel={() => tr.answer("skip", forAll)}
      onConfirm={() => tr.answer("keep_both", forAll)}
      onClose={() => tr.answer("skip", false)}
    >
      <p>{clashBody(now)}</p>
      {mayReplace ? <p>{t("transfer.clash.replaceNote")}</p> : null}
      <div class="clash-more">
        {now.clashesLeft > 0 ? (
          <Checkbox checked={same} label={t("transfer.clash.all", { count: now.clashesLeft })} onChange={setSame} />
        ) : null}
        {mayReplace ? (
          <Button size="sm" variant="quiet" onClick={() => tr.answer("replace", forAll)}>
            {t("transfer.clash.replace")}
          </Button>
        ) : null}
        <Button size="sm" variant="quiet" onClick={tr.cancel}>
          {stopLabel(now)}
        </Button>
      </div>
    </Dialog>
  );
}

/** The banner's title and line: how many failed, and where the rest are. */
function failedText(now: Transfer): { title: string; rest: string } {
  const failed = (now.failed ?? []).length;
  const count = Math.max(now.files, failed);
  const key = now.op === "move" ? "transfer.failed.move" : "transfer.failed.copy";
  const restKey = now.kind === "import" ? "folderImport.failed.rest" : "transfer.failed.rest";
  const rest = now.done > 0 ? t(restKey, { count: now.done, dest: now.destName }) : "";
  return { title: t(key, { failed, count }), rest };
}

/** The files a transfer could not take, and why: Show them opens the list, with Try these again. */
export function TransferBanner(): JSX.Element | null {
  const now = tr.failed.value;
  if (!now) return null;
  const { title, rest } = failedText(now);
  return (
    <div class="transfer-banner">
      <Banner
        tone="danger"
        title={title}
        action={t("transfer.failed.show")}
        onAction={() => (tr.listOpen.value = !tr.listOpen.value)}
      >
        {rest}
      </Banner>
      {tr.listOpen.value ? <FailureList now={now} /> : null}
    </div>
  );
}

export interface FailureListProps {
  now: Transfer;
}

/** Each file that failed with its reason, and what can be done next. */
export function FailureList({ now }: FailureListProps): JSX.Element {
  return (
    <div class="transfer-failures">
      {(now.failed ?? []).map((f) => (
        <ListRow
          key={`${f.dirPath}/${f.name}`}
          columns="minmax(0, 1fr) minmax(0, 1fr)"
          cells={[f.name, t(`transfer.code.${tr.codeOf(f.code)}`)]}
        />
      ))}
      <div class="transfer-failures__actions">
        <Button size="sm" onClick={tr.tryAgain}>
          {t("transfer.failed.tryAgain")}
        </Button>
        <Button size="sm" variant="quiet" onClick={tr.copyList}>
          {t("transfer.failed.copyList")}
        </Button>
        <Button size="sm" variant="quiet" onClick={tr.closeBanner}>
          {t("transfer.failed.close")}
        </Button>
      </div>
    </div>
  );
}
