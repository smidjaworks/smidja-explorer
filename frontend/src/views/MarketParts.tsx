// The parts the marketplace's screens share (boards 206, 207, 209, 210):
// the switch that lets the app reach the sources, one Banner per source
// whose last read failed, and a download's row with its bytes and Cancel,
// then paused where its source stopped answering, or failed with why.

import type { JSX } from "preact";
import type { MarketSource } from "../api";
import * as m from "../market";
import { failedOf, type FailedState } from "../marketstate";
import { formatSize, t } from "../i18n";
import * as set from "../settings";
import { cancelInstall, install, type DownloadFailed } from "../marketinstall";
import type { ApiError } from "../api";
import { Banner, DownloadRow, SettingRow, Switch } from "../ui";
import { addErrorText } from "./extensionText";
import { failureTitle } from "./marketText";

export interface ReachSwitchProps {
  on: boolean;
  /** Under the label in mute: what off means here. */
  hint?: string;
}

/** Reach the marketplace: the one switch for every source. */
export function ReachSwitch({ on, hint }: ReachSwitchProps): JSX.Element {
  return (
    <SettingRow
      title={t("market.reach")}
      {...(hint !== undefined ? { hint } : {})}
      controlId="market-reach"
      control={<Switch checked={on} onChange={(next) => void m.switchMarket(next)} />}
    />
  );
}

/** What a failing source's Banner offers: Sources for a list refused, Updates for a newer app, else Try again. */
function bannerAction(state: FailedState, id: string): { action: string; onAction: () => void } {
  if (state === "newerApp") return { action: t("market.openUpdates"), onAction: () => set.goTo("updates") };
  if (state === "unreachable" || state === "outOfDate")
    return { action: t("market.tryAgain"), onAction: () => void m.readSources(id) };
  return { action: t("market.openSources"), onAction: m.openSources };
}

export interface SourceBannersProps {
  sources: readonly MarketSource[];
}

/** One Banner per source whose last read failed, in the order of the sources. */
export function SourceBanners({ sources }: SourceBannersProps): JSX.Element {
  const failing = sources.flatMap((s) => {
    const state = failedOf(s);
    return state === null ? [] : [{ s, state }];
  });
  return (
    <>
      {failing.map(({ s, state }) => {
        return (
          <Banner
            key={s.id}
            tone={state === "notSigned" || state === "turnedBack" || state === "refused" ? "danger" : "warn"}
            title={failureTitle(state, s.name)}
            {...bannerAction(state, s.id)}
          >
            {t(`market.failure.${state}.body`)}
          </Banner>
        );
      })}
    </>
  );
}

export interface MarketDownloadProps {
  /** The item and its version. */
  name: string;
  size: number;
  got: number;
}

/** A package on its way (board 209): the bytes come of its size with Cancel, then Checking once all came. */
export function MarketDownload({ name, size, got }: MarketDownloadProps): JSX.Element {
  const checking = size > 0 && got >= size;
  return (
    <DownloadRow
      name={name}
      detail={formatSize(size)}
      state={checking ? "checking" : "downloading"}
      status={t(checking ? "market.install.checking" : "market.install.downloading")}
      {...(size > 0 ? { value: (100 * got) / size } : {})}
      progress={
        checking
          ? t("market.install.checking.detail")
          : t("market.install.progress", { got: formatSize(got), size: formatSize(size) })
      }
      {...(checking ? {} : { action: t("market.install.cancel"), onAction: () => void cancelInstall() })}
    />
  );
}

/** How a download's failure shows on its row: paused where its source stopped answering, a failed check to try again, or refused. */
type FailedLook = "paused" | "check" | "refused";

const codeOf = (e: ApiError): string => String(e.values?.["code"] ?? "");

function failedLook(e: ApiError): FailedLook {
  if (e.reason === "market_unreachable") return "paused";
  const code = codeOf(e);
  return e.reason === "market_package" && (code === "check_failed" || code === "too_large") ? "check" : "refused";
}

/** Why the package was not taken, in the row's line. */
function failedText(e: ApiError): string {
  if (e.reason === "extension_refused") return t("market.install.damaged", { why: addErrorText(e) });
  const code = codeOf(e);
  if (code === "check_failed") return t("market.install.failed.sha");
  if (code === "too_large") return t("market.install.failed.larger");
  if (code === "signer") return t("market.install.failed.signer");
  return t("market.install.failed.name");
}

export interface MarketDownloadFailedProps {
  /** The item and its version. */
  name: string;
  f: DownloadFailed;
}

/** A download that stopped short (board 209): paused with how far it came and Try again, which goes on from there; or failed, with why. */
export function MarketDownloadFailed({ name, f }: MarketDownloadFailedProps): JSX.Element {
  const look = failedLook(f.error);
  const again = (): void => void install(f.source, f.name, f.version);
  if (look === "paused") {
    return (
      <DownloadRow
        name={name}
        detail={formatSize(f.size)}
        state="paused"
        status={t("market.install.waiting")}
        {...(f.size > 0 ? { value: (100 * f.got) / f.size } : {})}
        progress={t("market.install.progress", { got: formatSize(f.got), size: formatSize(f.size) })}
        resumeLabel={t("market.tryAgain")}
        onResume={again}
      />
    );
  }
  return (
    <DownloadRow
      name={name}
      detail={formatSize(f.size)}
      state="failed"
      status={t(look === "check" ? "market.install.failedCheck" : "market.install.refused")}
      {...(look === "check" ? { action: t("market.tryAgain"), onAction: again } : {})}
    >
      {failedText(f.error)}
    </DownloadRow>
  );
}
