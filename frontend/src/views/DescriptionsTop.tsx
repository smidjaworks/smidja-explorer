// The top of the Descriptions tab (board 96): the heading with how many
// images are described, the one main search, Words or Meaning, the order,
// and the four filters as menus with their values: Model, Described,
// Folder, Show; then how many the list holds. Meaning is the search line's
// search by meaning, and a line under the search says so (board 135). And
// what the tab shows when nothing is listed.

import type { JSX, RefObject } from "preact";
import { useEffect, useRef } from "preact/hooks";
import * as api from "../api";
import * as dv from "../descriptionsview";
import * as ask from "../describeask";
import { formatNumber, t } from "../i18n";
import { hintOf } from "../commandtext";
import { nameOf } from "../modelnames";
import * as s from "../state";
import { EmptyState, Field, Heading, MenuButton, SegmentedControl, type MenuEntry, type SegmentOption } from "../ui";
import { TextModelHint } from "./TextModelHint";

/** Focuses the input inside the element the ref is on whenever `focus` goes up. */
function useFocusOn(focus: number): RefObject<HTMLDivElement | null> {
  const box = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (focus > 0) box.current?.querySelector("input")?.focus();
  }, [focus]);
  return box;
}

/** The line under the heading: how many of the library's images are described. */
function lead(c: api.DescriptionCounts | null): string {
  if (!c) return "";
  return t("descriptions.lead", { described: formatNumber(c.described), count: c.images });
}

/** The heading, the search, the choices and the filters. */
export function DescriptionsTop(): JSX.Element {
  const c = dv.counts.value;
  return (
    <section class="panel descriptions__top" aria-label={t("descriptions.title")}>
      <Heading level={1} title={t("descriptions.title")} {...(c ? { count: formatNumber(c.described) } : {})} />
      <span class="descriptions__lead">{lead(c)}</span>
      <div class="descriptions__row">
        <SearchField />
        <ByControl />
        <SortControl />
      </div>
      <TextModelHint away />
      {dv.query.value.by === "meaning" ? <span class="hint">{t("descriptions.by.meaningHint")}</span> : null}
      <div class="descriptions__row">
        <ModelPicker />
        <WhenPicker />
        <FolderPicker />
        <ShowPicker />
        <span class="descriptions__count">{countLine()}</span>
      </div>
    </section>
  );
}

/** "214 descriptions with "torn banner"", or how many are listed. */
function countLine(): string {
  const total = dv.total.value;
  if (total === null) return "";
  const text = dv.query.value.text.trim();
  return text === "" ? t("descriptions.count", { count: total }) : t("descriptions.countWith", { count: total, text });
}

/** The one main search: the descriptions' words, or a sentence. */
function SearchField(): JSX.Element {
  const box = useFocusOn(dv.findFocus.value);
  const meaning = dv.query.value.by === "meaning";
  return (
    <div class="descriptions__find" ref={box}>
      <Field
        search
        size="lg"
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
  const options: SegmentOption<dv.By>[] = [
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

/** Best match, Newest, Name. */
function SortControl(): JSX.Element {
  const options = api.DESCRIPTION_SORTS.map((sort): SegmentOption<api.DescriptionSort> => ({
    value: sort,
    label: t(`descriptions.sort.${sort}`),
  }));
  return (
    <SegmentedControl
      aria-label={t("descriptions.sort")}
      options={options}
      value={dv.query.value.sort}
      onChange={(sort) => void dv.setSort(sort)}
    />
  );
}

/** A model's name in the Model menu: the one in use, "Earlier: …", or yours. */
function modelName(model: string, c: api.DescriptionCounts | null): string {
  if (model === "") return t("descriptions.model.all");
  if (model === api.MODEL_BY_YOU) return t("descriptions.byYou");
  const current = c?.models.find((m) => m.model === model)?.current ?? model === c?.model;
  return current ? nameOf(model) : t("descriptions.earlierModel", { name: nameOf(model) });
}

/** Model: all, each model that described pictures with its count, and yours. */
function ModelPicker(): JSX.Element {
  const c = dv.counts.value;
  const now = dv.query.value.model;
  const item = (model: string, count: number): MenuEntry<string> => ({
    value: model,
    label: modelName(model, c),
    hint: formatNumber(count),
    checked: model === now,
  });
  const items: MenuEntry<string>[] = [
    { value: "", label: modelName("", c), checked: now === "" },
    ...(c?.models ?? []).map((m) => item(m.model, m.count)),
    ...((c?.edited ?? 0) > 0 ? [item(api.MODEL_BY_YOU, c?.edited ?? 0)] : []),
  ];
  return (
    <MenuButton
      label={t("descriptions.model")}
      value={modelName(now, c)}
      items={items}
      onSelect={(v) => void dv.setModel(v)}
    />
  );
}

/** Described: any time, today, the last 7 or 30 days. */
function WhenPicker(): JSX.Element {
  const now = dv.query.value.when;
  const items = dv.WHENS.map((w): MenuEntry<dv.When> => ({
    value: w,
    label: t(`descriptions.when.${w}`),
    checked: w === now,
  }));
  return (
    <MenuButton
      label={t("descriptions.when")}
      value={t(`descriptions.when.${now}`)}
      items={items}
      onSelect={(v) => void dv.setWhen(v)}
    />
  );
}

type FolderChoice = "all" | "here" | "pick";

/** Folder: every library folder, the open folder and below, or one chosen. */
function FolderPicker(): JSX.Element {
  const q = dv.query.value;
  const here = s.location.value?.dir;
  const value = q.dir === 0 ? t("descriptions.folder.all") : t("descriptions.folder.below", { path: q.dirPath });
  const items: MenuEntry<FolderChoice>[] = [
    { value: "all", label: t("descriptions.folder.all"), checked: q.dir === 0 },
    ...(here && here.id !== q.dir && here.library
      ? [{ value: "here" as const, label: t("descriptions.folder.below", { path: here.path }) }]
      : []),
    ...(q.dir !== 0 ? [{ value: "pick" as const, label: value, checked: true }] : []),
  ];
  const onSelect = (c: FolderChoice): void => {
    if (c === "all") void dv.setFolder(0, "");
    else if (c === "here" && here) void dv.setFolder(here.id, here.path);
  };
  return <MenuButton label={t("descriptions.folder")} value={value} items={items} onSelect={onSelect} />;
}

/** Show: described, by an earlier model, could not be described, not described yet, each with its count. */
function ShowPicker(): JSX.Element {
  const c = dv.counts.value;
  const now = dv.query.value.show;
  const counts: Record<api.Show, number> = {
    described: c?.described ?? 0,
    earlier: c?.earlier ?? 0,
    failed: c?.failed ?? 0,
    none: c?.none ?? 0,
  };
  const items = api.SHOWS.map((show): MenuEntry<api.Show> => ({
    value: show,
    label: t(`descriptions.show.${show}`),
    hint: formatNumber(counts[show]),
    checked: show === now,
  }));
  return (
    <MenuButton
      label={t("descriptions.show")}
      value={t(`descriptions.show.${now}`)}
      items={items}
      onSelect={(v) => void dv.setShow(v)}
    />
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
      {t(dv.query.value.by === "meaning" ? "descriptions.nomatch.bodyMeaning" : "descriptions.nomatch.body")}
    </EmptyState>
  );
}
