// The top of the Descriptions tab (board 239), one row: the heading, the
// one main search, Words or Meaning, the Filter menu, the order, and the
// view, Lines or Cards; under it the filters that are on and how many the
// list holds. Meaning is the search line's search by meaning, and a line
// under the search says so (board 135). And what the tab shows when nothing
// is listed.

import type { JSX } from "preact";
import * as api from "../api";
import { hintOf, titleWith } from "../commandtext";
import * as ask from "../describeask";
import { setView, view, views, type ListView } from "../descriptionslook";
import type { By } from "../descriptionsquery";
import * as dv from "../descriptionsview";
import { formatNumber, t } from "../i18n";
import * as s from "../state";
import { EmptyState, Field, Heading, MenuButton, SegmentedControl, type MenuEntry, type SegmentOption } from "../ui";
import { FilterChips, FilterMenu } from "./DescriptionsFilter";
import { useFocusOn } from "./focusOn";
import { NsfwHidden } from "./NsfwHidden";
import { TextModelHint } from "./TextModelHint";

/** The heading, the search, the choices and the view; under them the filters that are on and the count. */
export function DescriptionsTop(): JSX.Element {
  return (
    <section class="panel descriptions__top" aria-label={t("descriptions.title")}>
      <div class="descriptions__row">
        <Heading level={1} title={t("descriptions.title")} />
        <SearchField />
        <ByControl />
        <FilterMenu />
        <SortMenu />
        <ViewChoice />
      </div>
      <TextModelHint away />
      {dv.query.value.by === "meaning" ? <span class="hint">{t("descriptions.by.meaningHint")}</span> : null}
      <div class="descriptions__row">
        <FilterChips />
        <span class="descriptions__count">{countLine()}</span>
      </div>
    </section>
  );
}

/** How many the list holds: the descriptions found with a word, or the pictures without one; with nothing searched nor filtered, how many of the library's images are described. */
function countLine(): string {
  const total = dv.total.value;
  const { text, show } = dv.query.value;
  if (total === null) return "";
  if (show === "none" || show === "failed") return t("descriptions.countImages", { count: total });
  if (text.trim() !== "") return t("descriptions.countWith", { count: total, text: text.trim() });
  const c = dv.counts.value;
  if (c && total === c.described) return t("descriptions.lead", { described: formatNumber(total), count: c.images });
  return t("descriptions.count", { count: total });
}

/** The one main search: the descriptions' words, or a sentence. */
function SearchField(): JSX.Element {
  const box = useFocusOn(dv.findFocus.value);
  const meaning = dv.query.value.by === "meaning";
  return (
    <div class="descriptions__find" ref={box}>
      <Field
        search
        aria-label={t("descriptions.find")}
        placeholder={t(meaning ? "descriptions.find.meaning" : "descriptions.find.words")}
        keyHint={hintOf("descriptions", "find") ?? ""}
        value={dv.query.value.text}
        onChange={(text) => void dv.setText(text)}
      />
    </div>
  );
}

/** Words or Meaning; Meaning greyed without the text model, its tooltip saying so. */
function ByControl(): JSX.Element {
  const can = dv.counts.value?.meaning ?? false;
  const options: SegmentOption<By>[] = [
    { value: "words", label: t("descriptions.by.words") },
    {
      value: "meaning",
      label: t("descriptions.by.meaning"),
      ...(can ? {} : { disabled: true, title: t("descriptions.by.needsText") }),
    },
  ];
  return (
    <SegmentedControl
      aria-label={t("descriptions.by")}
      options={options}
      value={dv.query.value.by}
      onChange={(by) => void dv.setBy(by)}
    />
  );
}

/** The order: Best match, Newest, Name. */
function SortMenu(): JSX.Element {
  const now = dv.query.value.sort;
  const items = api.DESCRIPTION_SORTS.map((sort): MenuEntry<api.DescriptionSort> => ({
    value: sort,
    label: t(`descriptions.sort.${sort}`),
    checked: sort === now,
  }));
  return (
    <MenuButton
      label={t(`descriptions.sort.${now}`)}
      aria-label={t("descriptions.sort")}
      items={items}
      onSelect={(sort) => void dv.setSort(sort)}
    />
  );
}

/** Lines or Cards, at the end of the row, each with its key in its tooltip. */
function ViewChoice(): JSX.Element {
  const options = views.map((v): SegmentOption<ListView> => {
    const label = t(`descriptions.view.${v}`);
    return { value: v, label, title: titleWith(label, "descriptions", v) };
  });
  return (
    <div class="descriptions__views">
      <SegmentedControl aria-label={t("toolbar.view.label")} options={options} value={view.value} onChange={setView} />
    </div>
  );
}

export interface DescriptionsEmptyProps {
  /** Nothing in the library is described yet. */
  none: boolean;
}

/** Nothing described yet, with Describe a folder…; or a search that matched nothing, with Clear the search. */
export function DescriptionsEmpty({ none }: DescriptionsEmptyProps): JSX.Element {
  const here = s.location.value?.dir;
  if (none && dv.query.value.show === "described") {
    return (
      <EmptyState
        plain
        icon="sparkle"
        title={t("descriptions.empty.title")}
        {...(here?.library ? { action: t("descriptions.empty.folder"), onAction: () => ask.askFolder(here.id) } : {})}
      >
        <NsfwHidden />
        {t("descriptions.empty.body")}
      </EmptyState>
    );
  }
  const text = dv.query.value.text.trim();
  return (
    <EmptyState
      plain
      icon="search"
      title={text !== "" ? t("descriptions.nomatch.text", { text }) : t("descriptions.nomatch.filters")}
      action={t(text !== "" ? "descriptions.nomatch.clearText" : "descriptions.nomatch.clearFilters")}
      onAction={() => void (text !== "" ? dv.setText("") : dv.clearAll())}
    >
      <NsfwHidden />
      {t(dv.query.value.by === "meaning" ? "descriptions.nomatch.bodyMeaning" : "descriptions.nomatch.body")}
    </EmptyState>
  );
}
