// About's Updates part (board 120, 1, 3, 9 to 16): the version and the last
// result in words, Check for updates, Look for updates, and what a found,
// skipped, failed or ready update needs. Text from updates.ts; only layout
// here.

import type { JSX } from "preact";
import type { UpdateStatus } from "../api";
import { t } from "../i18n";
import { Banner, Button, Heading, InlineError, PropertyList, SegmentedControl, type PropertyItem } from "../ui";
import * as up from "../updates";
import * as about from "../about";
import { RefusedBanner } from "./RefusedBanner";

/** The part at the top of About and diagnostics. */
export function UpdatesPart(): JSX.Element | null {
  const st = up.status.value;
  if (!st) return <UnreadPart />;
  return (
    <div class="settings__part updates">
      <Heading level={2} title={t("updates.title")} />
      <RefusedBanner error={up.refused.value} onDismiss={up.dismiss} />
      <UpdateRow st={st} />
      <InlineError>{up.failedText(st)}</InlineError>
      <DownloadFailed st={st} />
      {st.on ? <EveryRow every={st.every === "day" ? "day" : "ask"} /> : null}
      {st.on ? <span class="hint">{t("updates.agree")}</span> : null}
      <OutcomeBanner st={st} />
    </div>
  );
}

/** The part while the status could not be read: why, so the part never goes missing without a word. */
function UnreadPart(): JSX.Element | null {
  const error = up.refused.value;
  if (!error) return null;
  return (
    <div class="settings__part updates">
      <Heading level={2} title={t("updates.title")} />
      <RefusedBanner error={error} onDismiss={up.dismiss} />
    </div>
  );
}

export interface UpdateRowProps {
  st: UpdateStatus;
}

/** The version, the last result, and the row's buttons. */
function UpdateRow({ st }: UpdateRowProps): JSX.Element {
  return (
    <div class="updates__row">
      <span class="updates__text">
        {t("updates.version", { version: st.version })} <span class="hint">{up.rowText(st)}</span>
      </span>
      <RowActions st={st} />
    </div>
  );
}

/** The row's buttons: Check for updates, and what a found version needs. */
function RowActions({ st }: UpdateRowProps): JSX.Element {
  const found = st.found;
  const skipped = !!found && found.version === st.skipped;
  return (
    <span class="updates__actions">
      {found && st.portable ? (
        <Button variant="quiet" size="sm" onClick={() => void up.openPage()}>
          {t("updates.openPage")}
        </Button>
      ) : null}
      {found && skipped ? (
        <Button variant="plain" size="sm" onClick={() => void up.unskip()}>
          {t("updates.unskip", { version: found.version })}
        </Button>
      ) : null}
      {found && !st.portable && !skipped && st.download.state === "" ? (
        <Button size="sm" onClick={() => up.open("found")}>
          {t("updates.show", { version: found.version })}
        </Button>
      ) : null}
      {st.download.state === "ready" ? (
        <Button size="sm" onClick={() => up.open("ready")}>
          {t("updates.restart")}
        </Button>
      ) : null}
      <Button
        variant="quiet"
        size="sm"
        disabled={!st.on || st.checking}
        {...(st.on ? {} : { title: t("updates.off.title") })}
        onClick={() => void up.check()}
      >
        {t("updates.check")}
      </Button>
    </span>
  );
}

export interface EveryRowProps {
  every: "ask" | "day";
}

/** Look for updates: When I ask or Once a day. */
function EveryRow({ every }: EveryRowProps): JSX.Element {
  return (
    <div class="updates__row">
      <span class="updates__text">
        {t("updates.every")} <span class="hint">{t("updates.every.hint")}</span>
      </span>
      <SegmentedControl
        aria-label={t("updates.every")}
        value={every}
        options={[
          { value: "ask", label: t("updates.every.ask") },
          { value: "day", label: t("updates.every.day") },
        ]}
        onChange={(v) => void up.setEvery(v)}
      />
    </div>
  );
}

/** The SHA-256s of a download that failed its check (board 120, 15). */
function checkItems(st: UpdateStatus): PropertyItem[] {
  const d = st.download;
  const expected = d.expected ? t("updates.check.signedSum", { sum: d.expected }) : t("updates.check.signed");
  const got = d.got === "not_signed" ? t("updates.check.notSigned") : t("updates.check.sum", { sum: d.got });
  return [
    { label: t("updates.check.file"), value: st.found?.file ?? "", mono: true },
    { label: t("updates.check.expected"), value: expected, mono: true },
    { label: t("updates.check.got"), value: got, mono: true },
  ];
}

/** Why the download failed, and Try again; the details of a failed check. */
function DownloadFailed({ st }: UpdateRowProps): JSX.Element | null {
  const text = up.downloadFailedText(st);
  if (text === "") return null;
  const check = st.download.failed === "check_failed";
  return (
    <>
      <InlineError action={check ? t("updates.tryAgain") : t("updates.resume")} onAction={() => void up.resume()}>
        {text}
      </InlineError>
      {check ? <PropertyList items={checkItems(st)} /> : null}
    </>
  );
}

/** The install that did not finish, until the owner reads it (board 120, 16). */
function OutcomeBanner({ st }: UpdateRowProps): JSX.Element | null {
  const failed = up.lastFailed.value;
  if (!failed || st.version !== failed.from) return null;
  return (
    <Banner
      tone="warn"
      title={t("updates.failedInstall.title", { version: failed.to })}
      action={t("action.openLogFolder")}
      onAction={() => void about.openLogFolder()}
    >
      {up.failedInstallText(failed)}
    </Banner>
  );
}
