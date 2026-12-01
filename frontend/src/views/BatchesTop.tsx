// The top of the Batches tab (board 52): its title and count, the find
// with the filters on as chips in it, and Site and When as pickers. And
// what the tab shows when nothing is listed.

import type { JSX, RefObject } from "preact";
import { useEffect, useRef, useState } from "preact/hooks";
import type { BatchSiteCount, BatchSummary, BatchWhen } from "../api";
import * as bl from "../batchlist";
import { formatList, formatNumber, t } from "../i18n";
import type { Point } from "../popup";
import * as src from "../sources";
import { Chip, EmptyState, Field, Menu, Picker, type MenuEntry } from "../ui";
import { under } from "./CollectionPicker";
import { Popover } from "./Popover";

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
      <span class="batches__title">{t("batches.title")}</span>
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
        keyHint={t("key.filter")}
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
  const [at, setAt] = useState<Point | null>(null);
  const close = (): void => setAt(null);
  return (
    <>
      <span class="picker-anchor" onClick={(e) => setAt(at ? null : under(e))}>
        <Picker label={label} value={value} expanded={at !== null} />
      </span>
      {at ? (
        <Popover at={at} onClose={close}>
          <Menu
            autoFocus
            aria-label={label}
            items={items}
            onSelect={(v) => {
              close();
              onSelect(v);
            }}
            onClose={close}
          />
        </Popover>
      ) : null}
    </>
  );
}

/** A site in the Site menu, with its batch count. */
const siteItem = (s: BatchSiteCount, current: string): MenuEntry<string> => ({
  value: s.site,
  label: src.siteName(s),
  hint: formatNumber(s.batches),
  active: s.site === current,
});

/** Site: every site of the batches with its count, "Not known" last. */
function SitePicker(): JSX.Element {
  const sum = bl.summary.value;
  const current = bl.query.value.site;
  const items: MenuEntry<string>[] = [
    { value: "", label: t("batches.site.all"), hint: formatNumber(sum?.all ?? 0), active: current === "" },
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
  const items = bl.WHENS.map((w): MenuEntry<BatchWhen> => ({ value: w, label: whenName(w), active: w === current }));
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
