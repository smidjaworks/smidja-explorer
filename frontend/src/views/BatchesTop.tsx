// The top of the Batches tab (board 52): its title and count, the find
// with the filters on as chips in it, and Site and When as pickers. And
// what the tab shows when nothing is listed.

import type { JSX, RefObject } from "preact";
import { useEffect, useRef } from "preact/hooks";
import type { BatchSiteCount, BatchSummary, BatchWhen } from "../api";
import * as bl from "../batchlist";
import { formatList, formatNumber, t } from "../i18n";
import { hintOf } from "../commandtext";
import * as src from "../sources";
import { Chip, EmptyState, Field, Heading, type MenuEntry, MenuButton } from "../ui";

/** The name of a When choice. */
const whenName = (when: BatchWhen): string => t(`batches.when.${when}`);

/** The name of the site filtered by: "All sites", "Not known", or the site's own. */
function siteFilterName(site: string): string {
  if (site === "") return t("batches.site.all");
  const known = bl.summary.value?.sites.find((s) => s.site === site);
  return src.siteName({ site, name: known?.name ?? site });
}

/** The line under the title: how many batches are listed, of how many. */
function lead(sum: BatchSummary | null): string {
  if (!sum) return "";
  if (sum.total === sum.all) return t("batches.lead.all", { count: sum.all });
  return t("batches.lead.some", { shown: sum.total, count: sum.all });
}

/** Focuses the input inside the element the ref is on whenever `focus` goes up. */
function useFocusOn(focus: number): RefObject<HTMLDivElement | null> {
  const box = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (focus > 0) box.current?.querySelector("input")?.focus();
  }, [focus]);
  return box;
}

/** The title, the find and the filters. */
export function BatchesTop(): JSX.Element {
  return (
    <section class="panel batches__top" aria-label={t("batches.title")}>
      <Heading title={t("batches.title")} />
      <span class="batches__lead">{lead(bl.summary.value)}</span>
      <FindField />
      <SitePicker />
      <WhenPicker />
    </section>
  );
}

/** The find, with a chip for each filter on; a chip's cross takes its filter off. */
function FindField(): JSX.Element {
  const box = useFocusOn(bl.findFocus.value);
  const q = bl.query.value;
  return (
    <div class="batches__find" ref={box}>
      <Field
        search
        aria-label={t("batches.find")}
        placeholder={t("batches.find")}
        keyHint={hintOf("batches", "find") ?? ""}
        value={q.find}
        onChange={(text) => void bl.setFind(text)}
      >
        {q.site !== "" ? (
          <Chip
            variant="filter"
            onRemove={() => void bl.setSite("")}
            removeLabel={t("sources.filter.removeSite", { name: siteFilterName(q.site) })}
          >
            {siteFilterName(q.site)}
          </Chip>
        ) : null}
        {q.when !== "all" ? (
          <Chip variant="filter" onRemove={() => void bl.setWhen("all")} removeLabel={t("batches.chip.removeWhen")}>
            {whenName(q.when)}
          </Chip>
        ) : null}
      </Field>
    </div>
  );
}

export interface FilterPickerProps<V extends string> {
  label: string;
  value: string;
  items: readonly MenuEntry<V>[];
  onSelect: (value: V) => void;
}

/** A picker whose choices open in a menu under it. */
function FilterPicker<V extends string>({ label, value, items, onSelect }: FilterPickerProps<V>): JSX.Element {
  return <MenuButton label={label} value={value} items={items} onSelect={onSelect} />;
}

/** A site in the Site menu, with its batch count. */
const siteItem = (s: BatchSiteCount, current: string): MenuEntry<string> => ({
  value: s.site,
  label: src.siteName(s),
  hint: formatNumber(s.batches),
  checked: s.site === current,
});

/** Site: every site of the batches with its count, "Not known" last. */
function SitePicker(): JSX.Element {
  const sum = bl.summary.value;
  const current = bl.query.value.site;
  const items: MenuEntry<string>[] = [
    { value: "", label: t("batches.site.all"), hint: formatNumber(sum?.all ?? 0), checked: current === "" },
    ...(sum?.sites ?? []).map((s) => siteItem(s, current)),
  ];
  return (
    <FilterPicker
      label={t("batches.site")}
      value={siteFilterName(current)}
      items={items}
      onSelect={(v) => void bl.setSite(v)}
    />
  );
}

/** When: today, this week, this month, this year, all. */
function WhenPicker(): JSX.Element {
  const current = bl.query.value.when;
  const items = bl.WHENS.map((w): MenuEntry<BatchWhen> => ({ value: w, label: whenName(w), checked: w === current }));
  return (
    <FilterPicker
      label={t("batches.when")}
      value={whenName(current)}
      items={items}
      onSelect={(v) => void bl.setWhen(v)}
    />
  );
}

/** The filters still on, by name; empty when none is. */
function filtersOn(): string[] {
  const q = bl.query.value;
  const on: string[] = [];
  if (q.site !== "") on.push(siteFilterName(q.site));
  if (q.when !== "all") on.push(whenName(q.when));
  return on;
}

export interface BatchesEmptyProps {
  /** The library has no batch at all. */
  none: boolean;
}

/** No batch yet, or none matching: what the find looks at, the filters still on, and the button that clears them. */
export function BatchesEmpty({ none }: BatchesEmptyProps): JSX.Element {
  if (none) {
    return (
      <EmptyState plain icon="download" title={t("batches.none.title")}>
        {t("batches.none.body")}
      </EmptyState>
    );
  }
  const find = bl.query.value.find.trim();
  const on = filtersOn();
  const clear = (): void => void (find !== "" ? bl.setFind("") : bl.clearFilters());
  return (
    <EmptyState
      plain
      icon="download"
      title={find !== "" ? t("batches.nomatch.find", { find }) : t("batches.nomatch.filters")}
      action={find !== "" ? t("batches.nomatch.clearFind") : t("batches.nomatch.clearFilters")}
      onAction={clear}
    >
      <span class="batches__line">{t("batches.nomatch.body")}</span>
      {on.length > 0 ? <span class="batches__line">{t("batches.nomatch.on", { filters: formatList(on) })}</span> : null}
    </EmptyState>
  );
}
