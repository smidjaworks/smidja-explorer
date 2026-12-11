// The parts the marketplace's screens share (boards 206, 207, 210): the
// switch that lets the app reach the sources, and one Banner per source
// whose last read failed.

import type { JSX } from "preact";
import type { MarketSource } from "../api";
import * as m from "../market";
import { failedOf, type FailedState } from "../marketstate";
import { t } from "../i18n";
import * as set from "../settings";
import { Banner, Switch } from "../ui";
import { failureTitle } from "./marketText";

export interface ReachSwitchProps {
  on: boolean;
  /** Under the label in mute: what off means here. */
  hint?: string;
}

/** Reach the marketplace: the one switch for every source. */
export function ReachSwitch({ on, hint }: ReachSwitchProps): JSX.Element {
  return (
    <div class="settings__row">
      <span class="settings__label">
        {t("market.reach")}
        {hint ? <span class="hint">{hint}</span> : null}
      </span>
      <Switch aria-label={t("market.reach")} checked={on} onChange={(next) => void m.switchMarket(next)} />
    </div>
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
