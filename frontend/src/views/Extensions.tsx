// Settings › Extensions (board 227): only the switches over all of them,
// Extensions on, Reach the marketplace, the least level to install, the
// daily look for updates, and the sources; the heading says where the rest
// went, with Open Extensions. Finding, installing and managing them is the
// Extensions tab's (board 223). Go checks every rule; the only markup
// written here is layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import * as x from "../extensions";
import { t } from "../i18n";
import * as m from "../market";
import * as mu from "../marketupdates";
import { openExtensions } from "../tabs";
import { Button, Heading, SettingRow, Switch } from "../ui";
import { LeastLevel } from "./LeastLevel";
import { ReachSwitch } from "./MarketParts";
import { MarketSources } from "./MarketSources";
import { ExtensionRefusals } from "./ExtensionRefusals";
import { TabFailed } from "./ToolTab";
import { SectionGuide } from "./LearnMore";

/** The section: the heading with Open Extensions, the switches, the sources. */
export function ExtensionsSection(): JSX.Element {
  useEffect(() => void m.loadState(), []);
  const l = x.list.value;
  return (
    <section class="settings__section">
      <Heading
        level={1}
        title={t("settings.section.extensions")}
        end={
          <Button icon="arrow-right" onClick={() => openExtensions()}>
            {t("extab.open")}
          </Button>
        }
      >
        {t("ext.lead")}
      </Heading>
      <SectionGuide section="extensions" />
      <ExtensionRefusals />
      {m.stateFailed.value ? (
        <TabFailed title={t("market.failed")} error={m.stateFailed.value} onRetry={() => void m.loadState()} />
      ) : null}
      {l !== null ? <AllSwitch on={l.on} /> : null}
      <ReachSwitch on={m.state.value?.on === true} hint={t("market.reach.hint")} />
      {l !== null ? <LeastLevel least={l.minLevel} list={l.extensions} /> : null}
      <DailySwitch />
      <MarketSources />
    </section>
  );
}

export interface AllSwitchProps {
  on: boolean;
}

/** Extensions on: the one switch for all, with what off does under it. */
function AllSwitch({ on }: AllSwitchProps): JSX.Element {
  return (
    <SettingRow
      title={t("ext.all")}
      hint={t("ext.all.hint")}
      controlId="ext-all"
      control={<Switch checked={on} onChange={(next) => void x.switchAll(next)} />}
    />
  );
}

/** The daily look for updates (off by default): once a day while the app runs and the marketplace is on. */
function DailySwitch(): JSX.Element {
  return (
    <SettingRow
      title={t("market.daily")}
      hint={t("market.daily.hint")}
      controlId="market-daily"
      control={<Switch checked={m.state.value?.daily ?? false} onChange={(next) => void mu.setDaily(next)} />}
    />
  );
}
