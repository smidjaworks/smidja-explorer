// "Copies of the library" in Settings › Data and thumbnails, after Clean
// up thumbnails (board 122): how often and how many, the folder they
// go to, the last copy, Make a
// copy now and Restore a copy…, the restore dialog, and the banner of a
// restore that waits for the next start. The only markup written here is
// layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import * as copies from "../copies";
import { formatDateTime, formatShortDateTime, formatSize, t, textFor } from "../i18n";
import {
  Banner,
  Button,
  Dialog,
  DIALOG_WIDE,
  Heading,
  InlineError,
  MenuButton,
  SegmentedControl,
  SettingRow,
  Status,
  Table,
} from "../ui";
import { copyColumns, copyRow } from "./copyText";
import { RefusedBanner } from "./RefusedBanner";
import { segments } from "./segments";

/** The part of the section: its heading, the settings, the last copy and its buttons. */
export function LibraryCopies(): JSX.Element {
  useEffect(() => copies.watch(), []);
  const c = copies.copies.value;
  const fail = copies.failure(c);
  const busy = c?.running ?? false;
  return (
    <>
      <Heading level={2} title={t("copies.title")} />
      <p class="hint">{t("copies.intro")}</p>
      <WaitingRestore />
      <SettingRow
        title={t("copies.every")}
        hint={t("copies.everyHint")}
        control={
          <SegmentedControl<copies.Interval>
            aria-label={t("copies.every")}
            options={segments(copies.intervals, "copies.every")}
            value={copies.interval(c)}
            onChange={(next) => void copies.setCopies(next, copies.keep(c))}
          />
        }
      />
      <SettingRow
        title={t("copies.keep")}
        hint={t("copies.keepHint")}
        control={
          <MenuButton<number>
            label={t("copies.keep")}
            value={String(copies.keep(c))}
            items={copies.keeps.map((n) => ({ value: n, label: String(n), checked: n === copies.keep(c) }))}
            onSelect={(n) => void copies.setCopies(copies.interval(c), n)}
          />
        }
      />
      <CopiesFolder />
      <div class="settings__row settings__row--plain">
        <span class="settings__line hint">{lineText(copies.line(c))}</span>
        <Button variant="quiet" size="sm" disabled={busy} onClick={() => void copies.copyNow()}>
          {t("copies.now")}
        </Button>
        <Button variant="quiet" size="sm" onClick={() => void copies.openRestore()}>
          {t("copies.restore")}
        </Button>
      </div>
      <InlineError>{fail ? failText(fail, c?.failedMs ?? 0) : null}</InlineError>
      <p class="hint">{t("copies.hint")}</p>
      <RestoreDialog />
    </>
  );
}

/** Where the copies go: beside the library, or a folder the owner chose, with the way back. */
function CopiesFolder(): JSX.Element {
  const c = copies.copies.value;
  const folder = c?.folder ?? "";
  // A copy that was due says the folder is away in its own line.
  const away = c?.away === true && copies.failure(c) !== "folder_away";
  return (
    <>
      <RefusedBanner error={copies.folderRefused.value} onDismiss={copies.dismissFolder} />
      <SettingRow
        title={t("copies.folder")}
        hint={t("copies.folderHint")}
        control={
          <Button size="sm" onClick={() => void copies.chooseFolder(t("copies.folder.pick"))}>
            {t("copies.folder.choose")}
          </Button>
        }
      >
        <span class="settings__path">{folder || (c?.beside ?? "")}</span>
        {away ? <Status tone="warn">{t("copies.folder.away")}</Status> : null}
        {c && c.elsewhere > 0 ? (
          <span class="settings__count">{t("copies.folder.elsewhere", { count: c.elsewhere })}</span>
        ) : null}
        {folder ? (
          <Button size="sm" variant="plain" onClick={() => void copies.folderBeside()}>
            {t("copies.folder.beside")}
          </Button>
        ) : null}
      </SettingRow>
    </>
  );
}

/** The sentence of the row beside the buttons. */
function lineText(line: copies.CopyLine): string {
  switch (line.kind) {
    case "copying":
      return line.total > 0
        ? t("copies.line.copyingOf", { done: formatSize(line.done), total: formatSize(line.total) })
        : t("copies.line.copying");
    case "paused":
      return t("copies.line.paused");
    case "off":
      return t("copies.line.off");
    case "never":
      return t("copies.line.never");
    default:
      return t(line.chosen ? "copies.line.lastThere" : "copies.line.last", {
        date: formatShortDateTime(line.at),
        size: formatSize(line.bytes),
        count: line.count,
        total: formatSize(line.total),
      });
  }
}

/** Why the last copy was not made. */
function failText(fail: string, at: number): string {
  return textFor(`copies.failed.${fail}`, { date: formatShortDateTime(at) }) ?? fail;
}

/** A restore that waits for the next start (D10): the banner with Restart now, and Cancel the restore. */
export function WaitingRestore(): JSX.Element | null {
  const waiting = copies.pending();
  if (!waiting) return null;
  return (
    <Banner
      title={t("copies.waiting.title", { date: formatDateTime(waiting.madeMs) })}
      action={t("copies.waiting.restart")}
      onAction={() => void copies.restartNow()}
    >
      {t("copies.waiting.body")}{" "}
      <Button variant="plain" size="sm" onClick={() => void copies.cancelRestore()}>
        {t("copies.waiting.cancel")}
      </Button>
    </Banner>
  );
}

/** Restore a copy… (D6 to D9): every copy, newest first, one chosen; Restart and restore, or at the next start. */
function RestoreDialog(): JSX.Element | null {
  const all = copies.choosing.value;
  if (!all) return null;
  const chosen = copies.chosenCopy();
  return (
    <Dialog
      title={t("copies.dialog.title")}
      confirm={t("copies.dialog.restart")}
      confirmDisabled={!chosen}
      cancel={t("copies.dialog.cancel")}
      onConfirm={() => void copies.restore(true)}
      onCancel={copies.closeRestore}
      width={DIALOG_WIDE}
    >
      <span class="copies__dialog">
        <span>{t("copies.dialog.body")}</span>
        <Table
          aria-label={t("copies.dialog.list")}
          columns={copyColumns()}
          rows={all}
          draw={copyRow}
          chosen={copies.chosen.value}
          onChoose={(c) => (copies.chosen.value = c.path)}
          empty={{ title: t("copies.dialog.none") }}
        />
        {chosen ? (
          <Banner tone="warn" title={t("copies.dialog.lost", { date: formatDateTime(chosen.madeMs) })}>
            {t("copies.dialog.lostBody")}
          </Banner>
        ) : null}
        <span class="hint">{t("copies.dialog.kept")}</span>
        <span>
          <Button size="sm" variant="plain" disabled={!chosen} onClick={() => void copies.restore(false)}>
            {t("copies.dialog.later")}
          </Button>
        </span>
      </span>
    </Dialog>
  );
}
