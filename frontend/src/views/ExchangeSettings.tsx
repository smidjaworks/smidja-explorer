// Settings › Backup and transfer: the export and the import (design board 43, panel 1).
// The only markup written here is layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import type { LastExport } from "../api";
import * as copies from "../copies";
import * as ex from "../exchange";
import * as fi from "../folderimport";
import { formatDate, t } from "../i18n";
import { openHistory } from "../tabs";
import { Banner, Button } from "../ui";

const DAY_MS = 24 * 60 * 60 * 1000;

/** The cards to export the library and to import an export, and how old the last export is. */
export function ExchangeCards(): JSX.Element {
  useEffect(() => void Promise.all([ex.loadLast(), ex.loadNotFound()]), []);
  const last = ex.last.value;
  const busy = ex.running(ex.now.value);
  return (
    <>
      <div class="settings__row">
        <span class="settings__data">
          <span>{t("exchange.settings.export.title")}</span>
          <span class="settings__hint">{t("exchange.settings.export.text")}</span>
          {last?.path ? (
            <span class="settings__count">
              {t("exchange.settings.last", { date: formatDate(last.atMs), path: last.path })}
            </span>
          ) : null}
        </span>
        <Button size="sm" variant="primary" disabled={busy} onClick={() => void ex.beginExport()}>
          {t("exchange.settings.export")}
        </Button>
      </div>
      <div class="settings__row">
        <span class="settings__data">
          <span>{t("exchange.settings.import.title")}</span>
          <span class="settings__hint">{t("exchange.settings.import.text")}</span>
        </span>
        {ex.notFoundKept.value ? (
          <Button size="sm" variant="plain" onClick={() => void ex.showNotFound()}>
            {t("exchange.result.showNotFound")}
          </Button>
        ) : null}
        <Button
          size="sm"
          disabled={busy}
          onClick={() => void ex.beginImport(t("exchange.pickExport"), t("exchange.filter"))}
        >
          {t("exchange.settings.import")}
        </Button>
      </div>
      <div class="settings__row">
        <span class="settings__data">
          <span>{t("folderImport.settings.title")}</span>
          <span class="settings__hint">{t("folderImport.settings.text")}</span>
        </span>
        <Button size="sm" onClick={() => void fi.begin("", t("folderImport.pickFrom"))}>
          {t("folderImport.settings.button")}
        </Button>
      </div>
      {last && !copiesAway() ? (
        <Banner tone="info" title={t("exchange.settings.banner.title")}>
          {ageText(last, Date.now())}
        </Banner>
      ) : null}
      <div>
        <Button size="sm" variant="plain" onClick={openHistory}>
          {t("undo.menu.history")}
        </Button>
      </div>
    </>
  );
}

/** With a folder chosen for the library's copies, the export is no longer the only one outside the data folder. */
const copiesAway = (): boolean => (copies.copies.value?.folder ?? "") !== "";

/** How old the last export is, in whole days. */
export function ageText(last: LastExport, nowMs: number): string {
  if (!last.path) return t("exchange.settings.banner.none");
  const days = Math.floor((nowMs - last.atMs) / DAY_MS);
  if (days < 1) return t("exchange.settings.banner.today");
  return t("exchange.settings.banner.age", { count: days });
}
