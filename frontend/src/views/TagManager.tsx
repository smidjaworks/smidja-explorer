// The tag manager (design boards 32 and 38): a tab of its own, like the
// settings. The kinds and what needs attention at the left, the table of
// tags (or the pairs, or the ignored names) in the middle, the chosen tag
// (or the pair, or what the line is) at the right; Back and Escape close it.
// The only markup written here is layout.

import type { JSX, RefObject } from "preact";
import { useEffect, useRef } from "preact/hooks";
import type { Tag } from "../api";
import { formatList, formatNumber, t } from "../i18n";
import * as review from "../review";
import { closeTags, reviewSiteNames, reviewTag, tagsShown } from "../tabs";
import * as ignoring from "../tagignored";
import * as tm from "../tagmanager";
import * as pairing from "../tagpairs";
import * as scoring from "../tagscoring";
import * as tagging from "../tagging";
import { focusChosen, headCells, onListKey, useKeepChosen, type Heading as Column } from "../listview";
import { Button, EmptyState, ListRow, SidebarRow, type ListCell, Heading } from "../ui";
import { ListFind, NoMatch, type FilterOption, type FindFilter } from "./ListFind";
import { Problem } from "./Problem";
import { kindName } from "./kindText";
import { IgnoredAbout, IgnoredList } from "./TagManagerIgnored";
import { CheckAbout, CheckList } from "./TagManagerChecks";
import { SplitDialog } from "./TagManagerIdentity";
import { NewTagDialog } from "./TagManagerNew";
import { PairList, PairPanel } from "./TagManagerPairs";
import { scoredText, TagPanel } from "./TagManagerPanel";
import { escapeCloses, useTakesKeys } from "./takesKeys";

/** Tag, kind, applies to, other names, files, suggested, and how it is scored while an image similarity model is in use. The header and every row share them. */
const columns = (scored: boolean): string =>
  scored
    ? "minmax(0, 1fr) 90px 80px minmax(0, 1fr) 64px 76px 160px"
    : "minmax(0, 1fr) 90px 80px minmax(0, 1fr) 64px 76px";

const escapes = escapeCloses(closeTags);

/** Ctrl+N alone: "New tag" (board 49, Q1). */
const isNewKey = (event: KeyboardEvent): boolean =>
  event.ctrlKey && !event.shiftKey && !event.altKey && !event.metaKey && event.key.toLowerCase() === "n";

/** Escape goes back and Ctrl+N opens "New tag"; while a dialog of the manager is open, the keys are its own. */
function onKey(event: KeyboardEvent): void {
  if (tm.creating.value || tm.splitting.value !== null) return;
  if (isNewKey(event)) {
    event.preventDefault();
    tm.askNew();
  } else escapes(event);
}

/** The tag manager over the browser while its tab is shown, or nothing. */
export function TagManager(): JSX.Element | null {
  return tagsShown() ? <OpenManager /> : null;
}

/** The open screen. It takes the keyboard while it is open and gives it back after. */
function OpenManager(): JSX.Element {
  const root = useTakesKeys(onKey);
  useEffect(() => void scoring.load(), [tm.tags.value]); // the rules are fitted again after answers
  return (
    <div class="tagman" ref={root} tabIndex={-1}>
      <Bar />
      <Problem />
      <div class="tagman__body">
        <Kinds />
        <Middle />
        <Chosen />
      </div>
      <SplitDialog />
      <NewTagDialog />
    </div>
  );
}

/** Back, the title, and the find with the Kind and Files filters. */
function Bar(): JSX.Element {
  return (
    <div class="panel tagman__bar">
      <Button icon="chevron-left" onClick={closeTags}>
        {t("tagman.back")}
      </Button>
      <span class="tagman__title">{t("tagman.title")}</span>
      <div class="tagman__search">
        <ListFind
          label={t("tagman.search")}
          text={tm.query.value}
          onText={(text) => (tm.query.value = text)}
          filters={tagFilters()}
        />
      </div>
      <Button variant="plain" icon="plus" onClick={tm.askNew}>
        {t("tagman.new")}
      </Button>
    </div>
  );
}

/** The words of a Files filter: in the picker and in its chip. */
function filesText(f: tm.FilesFilter): FilterOption {
  if (f === "none") return { value: f, label: t("tagman.files.none"), chip: t("tagman.files.none") };
  if (f === "few") return { value: f, label: t("tagman.files.few"), chip: t("tagman.files.few.chip") };
  if (f === "some") return { value: f, label: t("tagman.files.some"), chip: t("tagman.files.some.chip") };
  if (f === "many") return { value: f, label: t("tagman.files.many"), chip: t("tagman.files.many.chip") };
  return { value: f, label: t("tagman.files.any") };
}

/** The kind of the line shown, "" for every tag. */
const kindShown = (): string => (tm.isKind(tm.shown.value) ? tm.shown.value : "");

/** The Kind and Files filters of the tag list: a kind here and the kind at the left are one filter, "On no file" and its line too. */
function tagFilters(): FindFilter[] {
  const kinds = [{ value: "", label: t("tagman.all") }, ...tm.KINDS.map((k) => ({ value: k, label: kindName(k) }))];
  const files = tm.FILES_FILTERS.map(filesText);
  return [
    {
      label: t("tagman.filter.kind"),
      value: kindShown(),
      options: kinds,
      onChange: (v) => tm.show(tm.isKind(v) ? v : "all"),
    },
    {
      label: t("tagman.filter.files"),
      value: tm.filesFilter(),
      options: files,
      onChange: (v) => tm.setFiles(tm.FILES_FILTERS.find((f) => f === v) ?? ""),
    },
  ];
}

export interface KindRowProps {
  which: tm.Shown;
  label: string;
  count: number;
  /** A line under "Needs attention": muted at 0, so the list does not jump. */
  attention?: boolean;
  note?: string;
  /** What a click does instead of listing the line. */
  onOpen?: () => void;
}

/** One line of the list at the left. */
function KindRow({ which, label, count, attention = false, note, onOpen }: KindRowProps): JSX.Element {
  return (
    <SidebarRow
      label={label}
      count={formatNumber(count)}
      current={tm.shown.value === which}
      muted={attention && count === 0}
      {...(note ? { note } : {})}
      onClick={onOpen ?? (() => tm.show(which))}
    />
  );
}

/** "Names from sites" opens the review tab while any wait; with none, it says so here. */
function openSites(): void {
  if (review.counts.value.newNamesFromSites > 0) reviewSiteNames();
  else tm.show("sites");
}

/** Every tag, each kind, and what needs attention, with how many each has. */
function Kinds(): JSX.Element {
  const counts = tm.counts(tm.tags.value);
  const sites = review.counts.value.newNamesFromSites;
  return (
    <nav class="panel tagman__kinds" aria-label={t("tagman.kinds")}>
      <Heading level={3} title={t("tagman.kinds")} />
      <KindRow which="all" label={t("tagman.all")} count={counts.all} />
      {tm.KINDS.map((kind) => (
        <KindRow key={kind} which={kind} label={kindName(kind)} count={counts[kind]} />
      ))}
      <Heading level={3} title={t("tagman.attention")} />
      <KindRow attention which="dupes" label={t("tagman.dupes")} count={pairing.pairs.value.length} />
      <KindRow attention which="checks" label={t("tagman.checks")} count={tm.checks.value.length} />
      <KindRow
        attention
        which="sites"
        label={t("tagman.sites")}
        count={sites}
        note={t("tagman.sites.note")}
        onOpen={openSites}
      />
      <KindRow attention which="ignored" label={t("tagman.ignored")} count={ignoring.names.value.length} />
      <KindRow attention which="empty" label={t("tagman.empty")} count={counts.empty} />
    </nav>
  );
}

/** The middle: the pairs, the names from sites, the ignored names, or a table of tags. */
function Middle(): JSX.Element {
  const which = tm.shown.value;
  if (which === "dupes") return <PairList />;
  if (which === "checks") return <CheckList />;
  if (which === "ignored") return <IgnoredList />;
  if (which === "sites") return <SitesNone />;
  return <Table />;
}

/** "Names from sites" with none waiting. */
function SitesNone(): JSX.Element {
  return (
    <section class="panel tagman__list" aria-label={t("tagman.sites")}>
      <EmptyState
        plain
        icon="tag"
        title={t("tagman.sites.none")}
        action={t("tagman.sites.open")}
        onAction={reviewSiteNames}
      >
        {t("tagman.sites.noneBody")}
      </EmptyState>
    </section>
  );
}

/** A suggested count: a button that opens the review tab on the tag's group, or 0. */
function suggestedCell(tag: Tag): ListCell {
  if (tag.suggested === 0) return { text: formatNumber(0), mono: true };
  const open = (): void => reviewTag(tag.id);
  const label = t("tagman.reviewTag", { count: tag.suggested, name: tag.name });
  return {
    text: (
      <Button size="xs" variant="plain" aria-label={label} title={label} onClick={open}>
        {formatNumber(tag.suggested)}
      </Button>
    ),
    mono: true,
  };
}

/** Which files the tag is for, blank for any (board 59). */
const mediaText = (tag: Tag): string => {
  const media = tagging.mediaOf(tag);
  return media === "any" ? "" : t(`tags.media.${media}`);
};

/** A tag as a row of the table. */
const cells = (tag: Tag, scored: boolean): ListCell[] => [
  { text: tag.name },
  { text: kindName(tag.type) },
  { text: mediaText(tag) },
  { text: formatList((tag.otherNames ?? []).map((a) => a.text)) },
  { text: formatNumber(tag.count), mono: true },
  suggestedCell(tag),
  ...(scored ? [{ text: scoredText(scoring.scoredOf(tag)) }] : []),
];

/** The table's headings: tag, kind, applies to, other names (no key), files, suggested, and how it is scored. */
function headings(scored: boolean): Column<tm.TagSort>[] {
  return [
    { label: t("tagman.head.tag"), key: "name" },
    { label: t("tagman.head.kind"), key: "kind" },
    { label: t("tags.media.label"), key: "media" },
    { label: t("tagman.head.aliases") },
    { label: t("tagman.head.files"), key: "files", first: "descending" },
    { label: t("tagman.head.suggested"), key: "suggested", first: "descending" },
    ...(scored ? [{ label: t("tagman.head.scored") }] : []),
  ];
}

/** Puts the focus in the panel's first field: Enter on a row, as board 50 says. */
function focusPanel(): void {
  queueMicrotask(() => document.querySelector<HTMLInputElement>(".tagman__panel input")?.focus());
}

/** Keeps the chosen tag's row in sight: a tag just made, or one chosen with the arrows. */
function useChosenInView(): RefObject<HTMLDivElement | null> {
  const table = useRef<HTMLDivElement>(null);
  const chosen = tm.chosen.value;
  useEffect(() => {
    table.current?.querySelector(".ap-lrow.is-selected")?.scrollIntoView({ block: "nearest" });
  }, [chosen]);
  return table;
}

/** The tags of the line chosen at the left that the find and the filters keep, in the sort's order; a click or the arrow keys choose one. */
function Table(): JSX.Element {
  const box = useChosenInView();
  const list = tm.listed(tm.tags.value, tm.shown.value, tm.query.value, tm.filesFilter(), tm.list.sort.value);
  const scored = scoring.shown();
  const cols = columns(scored);
  useKeepChosen(
    list,
    (x) => x.id === tm.chosen.value,
    (x) => tm.choose(x.id),
    [tm.query.value, tm.filesFilter(), tm.shown.value, tm.list.sort.value],
  );
  const at = list.findIndex((x) => x.id === tm.chosen.value);
  const onKey = (e: KeyboardEvent): void => {
    if (onListKey(e, list, at, (tag) => tm.choose(tag.id), focusPanel)) focusChosen(box.current);
  };
  return (
    <section class="panel tagman__list" aria-label={t("tagman.table")}>
      {tm.shown.value === "empty" ? <EmptyActions count={list.length} /> : null}
      <div class="tagman__table" role="table" ref={box} onKeyDown={onKey}>
        <ListRow header columns={cols} cells={headCells(headings(scored), tm.list)} />
        {list.map((tag, i) => (
          <div
            key={tag.id}
            role="none"
            class="tagman__row"
            tabIndex={i === Math.max(at, 0) ? 0 : -1}
            data-chosen={tag.id === tm.chosen.value}
            onClick={() => tm.choose(tag.id)}
          >
            <ListRow
              columns={cols}
              cells={cells(tag, scored)}
              selected={tag.id === tm.chosen.value}
              muted={tag.count === 0}
            />
          </div>
        ))}
      </div>
      {list.length === 0 ? <NoTags /> : null}
    </section>
  );
}

/** The table finds nothing: no tag at all yet, none the find matches, or none in the line. */
function NoTags(): JSX.Element {
  if (tm.tags.value.length === 0) {
    return (
      <EmptyState plain icon="tag" title={t("tagman.noTagsYet")}>
        {t("tagman.noTagsYetBody")}
      </EmptyState>
    );
  }
  const text = tm.query.value.trim();
  if (text === "") return <EmptyState plain title={t("tagman.noTags")} />;
  const on = tagFilters()
    .map((f) => f.options.find((o) => o.value !== "" && o.value === f.value))
    .filter((o) => o !== undefined)
    .map((o) => o.chip ?? o.label);
  return (
    <NoMatch icon="tag" title={t("tagman.noMatch.title", { text })} onClear={() => (tm.query.value = "")}>
      {on.length > 0 ? t("tagman.noMatch.filters", { filters: formatList(on) }) : t("tagman.noMatch.body")}
    </NoMatch>
  );
}

export interface EmptyActionsProps {
  count: number;
}

/** Over the tags on no file: "Delete them all", asked first. */
function EmptyActions({ count }: EmptyActionsProps): JSX.Element {
  return (
    <div class="tagman__actions">
      <Button size="sm" disabled={count === 0} onClick={() => void tm.remove("empty")}>
        {t("tagman.deleteEmpty")}
      </Button>
    </div>
  );
}

/** The right: the pair chosen, what ignoring or names from sites are, or the chosen tag. */
function Chosen(): JSX.Element {
  const which = tm.shown.value;
  if (which === "dupes") return <PairPanel />;
  if (which === "checks") return <CheckAbout />;
  if (which === "ignored") return <IgnoredAbout />;
  if (which === "sites") {
    return (
      <section class="panel tagman__panel" aria-label={t("tagman.sites")}>
        <span class="tagman__note">{t("tagman.sites.about")}</span>
      </section>
    );
  }
  const tag = tm.current();
  return (
    <section class="panel tagman__panel" aria-label={tag?.name ?? t("tagman.choose")} onKeyDown={backToList}>
      {tag ? <TagPanel key={tag.id} tag={tag} /> : <EmptyState plain title={t("tagman.choose")} />}
    </section>
  );
}

/** Escape in a field of the panel gives the focus back to the list, on the same row, and does not close the manager; a menu or a question uses it first. */
function backToList(e: KeyboardEvent): void {
  const field = e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement;
  if (e.key !== "Escape" || e.defaultPrevented || !field) return;
  e.preventDefault();
  focusChosen(document.querySelector<HTMLElement>(".tagman__table"));
}
