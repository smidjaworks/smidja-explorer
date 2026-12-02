// Settings › Files: the file log (design boards 7 and 56, ADR 0050 §4, §5):
// how much of the reading of files it writes down, where it is and how
// large, the way to its tab (board 62) and to it in Explorer. The only markup written here is
// layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import type { FileLogInfo, FileLogLevel } from "../api";
import { FILE_LOG_LEVELS } from "../api";
import * as fl from "../filelog";
import { formatSize, t } from "../i18n";
import { Banner, Button, PropertyList, SegmentedControl, Heading } from "../ui";
import { openFileLog } from "../tabs";

/** The row of the file log: the reads, what each level writes, the warning while every read is on, and where the log is. */
export function FileLogSettings(): JSX.Element {
  useEffect(() => void fl.load(), []);
  const level = fl.level();
  return (
    <>
      <Heading level={3} flush title={t("settings.fileLog")} />
      <p class="hint">{t("settings.fileLog.text")}</p>
      <div class="settings__row settings__row--plain">
        <span class="settings__label">
          {t("settings.fileLog.reads")} <span class="hint">{t("settings.fileLog.readsHint")}</span>
        </span>
        <SegmentedControl<FileLogLevel>
          aria-label={t("settings.fileLog.readsLabel")}
          options={FILE_LOG_LEVELS.map((value) => ({ value, label: t(`settings.fileLog.level.${value}`) }))}
          value={level}
          onChange={(next) => void fl.setLevel(next)}
        />
      </div>
      <PropertyList
        items={FILE_LOG_LEVELS.map((value) => ({
          label: t(`settings.fileLog.level.${value}`),
          value: t(`settings.fileLog.means.${value}`),
        }))}
      />
      {level === "every" ? (
        <Banner tone="warn" action={t("settings.fileLog.turnOff")} onAction={() => void fl.setLevel("off")}>
          {t("settings.fileLog.everyWarning")}
        </Banner>
      ) : null}
      <FileLogWhere info={fl.info.value} />
      <p class="hint">{t("settings.fileLog.privacy")}</p>
    </>
  );
}

export interface FileLogWhereProps {
  info: FileLogInfo | null;
}

/** Where the newest log file is, its size and the older files, Open the file log (board 62) and Show in Explorer. */
function FileLogWhere({ info }: FileLogWhereProps): JSX.Element {
  return (
    <div class="settings__row">
      <span class="settings__where">
        <span class="settings__path">{info?.path ?? ""}</span>
        {info ? <span class="settings__count">{sizeLine(info)}</span> : null}
      </span>
      <Button variant="primary" size="sm" onClick={() => openFileLog()}>
        {t("settings.fileLog.open")}
      </Button>
      <Button variant="plain" size="sm" onClick={fl.reveal}>
        {t("settings.fileLog.show")}
      </Button>
    </div>
  );
}

/** The newest file's size, the older files, and the most the log holds. */
function sizeLine(info: FileLogInfo): string {
  const most = formatSize(info.maxBytes);
  if (!info.exists) return t("settings.fileLog.none", { most });
  return t("settings.fileLog.size", { size: formatSize(info.size), count: info.older, most });
}

/** The file log cannot be written (board 56): a banner across the app until a line is written again. */
export function FileLogBanner(): JSX.Element | null {
  if (fl.writable.value) return null;
  return (
    <div class="damaged-banner">
      <Banner
        tone="danger"
        title={t("fileLog.unwritten.title")}
        action={t("fileLog.unwritten.show")}
        onAction={fl.openDataFolder}
      >
        {t("fileLog.unwritten.text")}
      </Banner>
    </div>
  );
}
