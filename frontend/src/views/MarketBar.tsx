// Browse's bar (board 207): the search, Sort, From, Only ones I can
// install, how many from how many sources and when, Read again and Sources.

import type { JSX } from "preact";
import type { MarketState } from "../api";
import { formatTime, t } from "../i18n";
import * as m from "../market";
import { BROWSE_SORTS, lastRead, readable, type BrowseQuery, type BrowseSort } from "../marketstate";
import { Button, Checkbox, Field, MenuButton, type MenuEntry } from "../ui";

/** Changes the bar's query. */
const ask = (over: Partial<BrowseQuery>): void => {
  m.query.value = { ...m.query.value, ...over };
};

export interface BrowseBarProps {
  state: MarketState;
  /** How many cards show. */
  count: number;
}

/** The search over the bar's row. */
export function BrowseBar({ state, count }: BrowseBarProps): JSX.Element {
  const q = m.query.value;
  return (
    <>
      <Field
        search
        size="lg"
        aria-label={t("market.search")}
        placeholder={t("market.search")}
        keyHint={t("market.search.keys")}
        value={q.text}
        onChange={(text) => ask({ text })}
      />
      <BarRow state={state} count={count} />
    </>
  );
}

/** Sort, From, the checkbox, the count, Read again and Sources. */
function BarRow({ state, count }: BrowseBarProps): JSX.Element {
  const q = m.query.value;
  const ready = state.sources.filter(readable);
  const sorts: MenuEntry<BrowseSort>[] = BROWSE_SORTS.map((value) => ({
    value,
    label: t(`market.sort.${value}`),
    checked: q.sort === value,
  }));
  const from: MenuEntry<string>[] = [
    { value: "", label: t("market.from.all"), checked: q.from === "" },
    "-",
    ...ready.map((s) => ({ value: s.id, label: s.name, checked: q.from === s.id })),
  ];
  const fromName = ready.find((s) => s.id === q.from)?.name ?? t("market.from.all");
  return (
    <div class="extensions__bar">
      <MenuButton
        size="sm"
        label={t("market.sort")}
        value={t(`market.sort.${q.sort}`)}
        items={sorts}
        onSelect={(sort) => ask({ sort })}
      />
      <MenuButton
        size="sm"
        label={t("market.from")}
        value={fromName}
        items={from}
        onSelect={(id) => ask({ from: id })}
      />
      <Checkbox
        label={t("market.installable")}
        checked={q.installable}
        onChange={(installable) => ask({ installable })}
      />
      <span class="market__count">
        {t("market.count", { count, sources: ready.length, time: formatTime(lastRead(state.sources)) })}
      </span>
      <Button variant="plain" size="sm" icon="refresh" busy={m.reading.value} onClick={() => void m.readSources()}>
        {t("market.readAgain")}
      </Button>
      <Button variant="plain" size="sm" onClick={m.openSources}>
        {t("market.sources")}
      </Button>
    </div>
  );
}
