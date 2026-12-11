// Settings › Extensions › Browse (boards 206, 207): before the switch is
// on, what reaching the marketplace means; then the extensions every
// source on lists, one ExtensionCard each, searched, sorted and filtered
// on this computer. Its pages, Sources and an extension's, open in its
// place. The only markup written here is layout.

import type { JSX } from "preact";
import type { MarketState } from "../api";
import { openPrivacy } from "../assistants";
import { compareText, formatTime, t } from "../i18n";
import * as m from "../market";
import { lastRead, listingsOf, readable, shownListings, type Listing } from "../marketstate";
import { Button, EmptyState, Heading, LoadFailed, PropertyList, TabState, useNarrow } from "../ui";
import { BrowseBar } from "./MarketBar";
import { ListingCard } from "./MarketCard";
import { MarketItemPage } from "./MarketItem";
import { ReachSwitch, SourceBanners } from "./MarketParts";
import { MarketSources } from "./MarketSources";
import { aboutOf, titleOf } from "./marketText";
import { RefusedBanner } from "./RefusedBanner";

/** Browse, or one of its pages in its place. */
export function MarketBrowse(): JSX.Element | null {
  const p = m.page.value;
  const s = m.state.value;
  if (p.kind === "sources") return <MarketSources />;
  if (p.kind === "item") return <MarketItemPage source={p.source} name={p.name} />;
  return (
    <>
      <RefusedBanner title={t("market.refused")} error={m.refused.value} onDismiss={m.dismiss} />
      {s === null ? null : s.on ? <BrowseList state={s} /> : <ReachIntro />}
    </>
  );
}

/** Board 206, 1: what reaching the marketplace means, the switch, Sources and Privacy › Sent. */
function ReachIntro(): JSX.Element {
  const facts = (["when", "what", "never", "where"] as const).map((k) => ({
    label: t(`market.intro.${k}`),
    value: t(`market.intro.${k}.value`),
  }));
  return (
    <div class="settings__part market__intro">
      <Heading level={2} title={t("market.intro.title")}>
        {t("market.intro.lead")}
      </Heading>
      <ReachSwitch on={false} />
      <PropertyList items={facts} />
      <div class="extensions__bar">
        <Button variant="plain" size="sm" icon="arrow-right" onClick={m.openSources}>
          {t("market.sources")}
        </Button>
        <Button variant="plain" size="sm" onClick={openPrivacy}>
          {t("market.openSent")}
        </Button>
      </div>
      <p class="hint">{t("market.intro.fromFile")}</p>
    </div>
  );
}

const words = (l: Listing): { title: string; about: string } => ({ title: titleOf(l.item), about: aboutOf(l.item) });

export interface BrowseListProps {
  state: MarketState;
}

/** Board 207: the banners of failing sources, the bar, and the cards or the state in their place. */
function BrowseList({ state }: BrowseListProps): JSX.Element {
  const all = listingsOf(m.items.value ?? []);
  const shown = shownListings(all, m.query.value, words, compareText);
  const ready = state.sources.filter(readable);
  return (
    <div class="settings__part">
      <SourceBanners sources={state.sources} />
      <BrowseBar state={state} count={shown.length} />
      <BrowseBody state={state} all={all} shown={shown} named={ready.length > 1} />
    </div>
  );
}

export interface BrowseBodyProps {
  state: MarketState;
  all: readonly Listing[];
  shown: readonly Listing[];
  /** More than one source is read: a card names its source. */
  named: boolean;
}

/** The cards, or why there are none: every source off, none open, the first read, none reached, nothing matches. */
function BrowseBody({ state, all, shown, named }: BrowseBodyProps): JSX.Element {
  if (shown.length === 0) return <BrowseNone state={state} all={all} />;
  return <BrowseCards shown={shown} named={named} />;
}

export interface BrowseCardsProps {
  shown: readonly Listing[];
  named: boolean;
}

/** Below this width Browse lists rows, not a grid of cards (board 207, 2). */
const NARROW_PX = 720;

/** The cards in a grid, or one row each while the page is narrow. */
function BrowseCards({ shown, named }: BrowseCardsProps): JSX.Element {
  const [ref, narrow] = useNarrow<HTMLDivElement>(NARROW_PX);
  return (
    <div ref={ref} class={narrow ? "market__rows" : "market__grid"}>
      {shown.map((l) => (
        <ListingCard key={`${l.item.source}/${l.item.name}`} l={l} named={named} layout={narrow ? "row" : "card"} />
      ))}
    </div>
  );
}

export interface BrowseNoneProps {
  state: MarketState;
  all: readonly Listing[];
}

/** No card to show, and why. */
function BrowseNone({ state, all }: BrowseNoneProps): JSX.Element {
  const ready = state.sources.filter(readable);
  if (!state.sources.some((s) => s.on)) {
    return (
      <TabState
        state="empty"
        icon="extension"
        title={t("market.none.off")}
        action={t("market.openSources")}
        onAction={m.openSources}
      >
        {t("market.none.off.body")}
      </TabState>
    );
  }
  if (ready.length === 0) {
    return (
      <TabState
        state="empty"
        icon="extension"
        title={t("market.none.closed")}
        action={t("market.openSources")}
        onAction={m.openSources}
      >
        {t("market.none.closed.body")}
      </TabState>
    );
  }
  if (m.items.value === null || (m.reading.value && all.length === 0)) {
    return <TabState state="loading" title={t("market.reading", { count: ready.length })} />;
  }
  if (all.length === 0) return <NoneRead />;
  const q = m.query.value.text;
  return (
    <EmptyState
      plain
      icon="search"
      title={t("market.none.match", { text: q })}
      action={t("market.none.clear")}
      onAction={clearSearch}
    >
      {searchedText(lastRead(state.sources))}
    </EmptyState>
  );
}

/** Where the search looked, with when the lists were read; no time before any was. */
const searchedText = (readMs: number): string =>
  readMs > 0 ? t("market.none.match.body", { time: formatTime(readMs) }) : t("market.none.match.bodyUnread");

const clearSearch = (): void => {
  m.query.value = { ...m.query.value, text: "", installable: false, from: "" };
};

/** Nothing listed after a read: no source answered, or they list nothing. */
function NoneRead(): JSX.Element {
  const answered = (m.state.value?.sources ?? []).some((s) => s.checkedMs > 0 && s.failed === "");
  if (answered) return <EmptyState plain icon="extension" title={t("market.none.listed")} />;
  return (
    <LoadFailed title={t("market.none.reached")} action={t("market.tryAgain")} onAction={() => void m.readSources()}>
      {t("market.none.reached.body")}
    </LoadFailed>
  );
}
