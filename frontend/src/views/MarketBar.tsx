// Discover's header (board 225): the heading, the search and one Filter
// menu (the sort, the source, Only ones I can install, each ticked when
// set), a chip for each filter set under it, and the trust line with how
// many are listed, from how many sources and when, and Read again.

import type { JSX } from "preact";
import { useEffect, useRef } from "preact/hooks";
import type { MarketState } from "../api";
import { findWanted } from "../listfind";
import { takeFocus } from "../ui/focus";
import { formatTime, t } from "../i18n";
import * as m from "../market";
import { BROWSE_SORTS, lastRead, readable, type BrowseQuery, type BrowseSort } from "../marketstate";
import { Button, Chip, Field, Heading, MenuButton, type MenuEntry } from "../ui";
import { TrustLine } from "./ExtensionsTrust";

/** Changes the bar's query. */
const ask = (over: Partial<BrowseQuery>): void => {
  m.query.value = { ...m.query.value, ...over };
};

export interface BrowseBarProps {
  state: MarketState;
  /** How many cards show. */
  count: number;
  /** Under 960 px: the search on a line of its own. */
  narrow?: boolean;
}

/** What the Filter menu chooses: a sort, a source ("from:" and its id, "from:" for every one), or the checkbox. */
type FilterChoice = `sort:${BrowseSort}` | `from:${string}` | "installable";

/** The Filter menu's items: the sorts, the sources read, Only ones I can install; each ticked when set. */
function filterItems(state: MarketState): MenuEntry<FilterChoice>[] {
  const q = m.query.value;
  const sorts = BROWSE_SORTS.map((s): MenuEntry<FilterChoice> => ({
    value: `sort:${s}`,
    label: t(`market.sort.${s}`),
    checked: q.sort === s,
  }));
  const sources = state.sources.filter(readable).map((s): MenuEntry<FilterChoice> => ({
    value: `from:${s.id}`,
    label: s.name,
    checked: q.from === s.id,
  }));
  return [
    ...sorts,
    "-",
    { value: "from:", label: t("market.from.all"), checked: q.from === "" },
    ...sources,
    "-",
    { value: "installable", label: t("market.installable"), checked: q.installable },
  ];
}

/** Sets what the Filter menu chose. */
function choose(c: FilterChoice): void {
  if (c === "installable") ask({ installable: !m.query.value.installable });
  else if (c.startsWith("sort:")) {
    const sort = BROWSE_SORTS.find((s) => `sort:${s}` === c);
    if (sort) ask({ sort });
  } else ask({ from: c.slice("from:".length) });
}

/** The heading, the search and Filter, the chips of what is set, and the trust line with the count. */
export function BrowseBar({ state, count, narrow = false }: BrowseBarProps): JSX.Element {
  const search = <DiscoverSearch />;
  const filter = (
    <MenuButton
      label={t("extab.filter")}
      icon="menu"
      items={filterItems(state)}
      onSelect={choose}
      align="end"
      menuLabel={t("extab.filter")}
    />
  );
  return (
    <>
      <Heading
        level={1}
        title={t("extab.view.discover")}
        end={
          narrow ? (
            filter
          ) : (
            <>
              {search}
              {filter}
            </>
          )
        }
      />
      {narrow ? search : null}
      <FilterChips state={state} />
      <TrustLine end={<CountEnd state={state} count={count} />} />
    </>
  );
}

/** The search; Ctrl+F puts the cursor in it (the tab's find). */
function DiscoverSearch(): JSX.Element {
  const box = useRef<HTMLSpanElement>(null);
  const wanted = findWanted.value;
  const atMount = useRef(wanted); // asked before it was drawn: not for it
  useEffect(() => {
    if (wanted !== atMount.current) takeFocus(box.current?.querySelector<HTMLInputElement>("input"));
  }, [wanted]);
  return (
    <span class="extab__search" ref={box}>
      <Field
        search
        aria-label={t("market.search")}
        placeholder={t("market.search")}
        keyHint={t("market.search.keys")}
        value={m.query.value.text}
        onChange={(text) => ask({ text })}
      />
    </span>
  );
}

export interface FilterChipsProps {
  state: MarketState;
}

/** A chip for the source chosen and for Only ones I can install, each with its cross; nothing when neither is set. */
function FilterChips({ state }: FilterChipsProps): JSX.Element | null {
  const q = m.query.value;
  const from = state.sources.find((s) => s.id === q.from);
  if (!from && !q.installable) return null;
  return (
    <div class="extensions__bar">
      {from ? (
        <Chip
          variant="filter"
          onRemove={() => ask({ from: "" })}
          removeLabel={t("extab.filter.clear", { name: from.name })}
        >
          {from.name}
        </Chip>
      ) : null}
      {q.installable ? (
        <Chip
          variant="filter"
          onRemove={() => ask({ installable: false })}
          removeLabel={t("extab.filter.clear", { name: t("market.installable") })}
        >
          {t("market.installable")}
        </Chip>
      ) : null}
    </div>
  );
}

export interface CountEndProps {
  state: MarketState;
  count: number;
}

/** How many are listed from how many sources and when, and Read again. */
function CountEnd({ state, count }: CountEndProps): JSX.Element {
  const ready = state.sources.filter(readable).length;
  return (
    <>
      <span>{countText(count, ready, lastRead(state.sources))}</span>
      <Button
        variant="plain"
        size="xs"
        icon="refresh"
        iconOnly
        aria-label={t("market.readAgain")}
        title={t("market.readAgain")}
        busy={m.reading.value}
        onClick={() => void m.readSources()}
      />
    </>
  );
}

/** How many are listed, from how many sources, and when they were read: two counts, each in its own plural; no time before any was read. */
export function countText(count: number, sources: number, readMs: number): string {
  const extensions = t("market.count.extensions", { count });
  const from = t("market.count.sources", { count: sources });
  if (readMs <= 0) return t("market.count.unread", { extensions, sources: from });
  return t("market.count", { extensions, sources: from, time: formatTime(readMs) });
}
