// The parts the marketplace's screens share (boards 206, 207, 209, 210):
// the switch that lets the app reach the sources, one Banner per source
// whose last read failed, and a download's row with its bytes and Cancel.

import type { JSX } from "preact";
import type { MarketSource } from "../api";
import * as m from "../market";
import { failedOf, type FailedState } from "../marketstate";
import { formatSize, t } from "../i18n";
import * as set from "../settings";
import { cancelInstall } from "../marketinstall";
import { Banner, DownloadRow, SettingRow, Switch } from "../ui";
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
