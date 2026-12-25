// The tag manager (design boards 32, 38, 243 and 248): a tab of its own, like the
// settings. The kinds and what needs attention at the left, the list of
// tags (or the pairs, or the ignored names) beside them, the chosen tag
// (or the pair, or what the line is) at the right; Back and Escape close it.
// The chosen tag is one column at most the measure and the list takes the
// rest, gaining columns by its own width (TagManagerColumns.tsx); from the
// broad breakpoint of the window the list is a compact column and the
// chosen tag's files take what is left (TagManagerFiles.tsx, board 248).
// Files dragged in from Explorer onto a tag's row get the tag (board 104).
// The only markup written here is layout.

import type { JSX, RefObject } from "preact";
import { useEffect } from "preact/hooks";
import type { Tag } from "../api";
import { handle, run } from "../commands";
import { formatList, formatNumber, t } from "../i18n";
import { wantFind } from "../listfind";
import { commandFor } from "../keymap";
import * as review from "../review";
import { closeTags, reviewSiteNames, tagsShown } from "../tabs";
import * as ignoring from "../tagignored";
import * as tm from "../tagmanager";
import * as pairing from "../tagpairs";
import * as picks from "../tagpicks";
import * as tr from "../tagrules";
import * as scoring from "../tagscoring";
import { shownTagName } from "../shipped";
import { useKeepChosen } from "../listview";
import {
  BREAK_BROAD,
  Button,
  EmptyState,
  Heading,
  SidebarRow,
  Table,
  type SortDir,
  type TableEmpty,
  useWidth,
  useWindowFrom,
} from "../ui";
import { ListFind, type FilterOption, type FindFilter } from "./ListFind";
import { Problem } from "./Problem";
import { ListFailed, ToolTab } from "./ToolTab";
import { kindName } from "./kindText";
import { IgnoredAbout, IgnoredList } from "./TagManagerIgnored";
import { CheckAbout, CheckList } from "./TagManagerChecks";
import { SplitDialog } from "./TagManagerIdentity";
import { NewTagDialog } from "./TagManagerNew";
import { PairList, PairPanel } from "./TagManagerPairs";
import { RailSection } from "./TagManagerRail";
import { TagPanel } from "./TagManagerPanel";
import { openPickedMenu, PickedMenu, PickedPanel, showsPicked } from "./TagManagerPicked";
import { TagRuleDialog } from "./TagManagerRules";
import { TagManagerTaggers } from "./TagManagerTaggers";
import { columnSet, tagColumns, tagRow, type TagColumn } from "./TagManagerColumns";
import { TagFiles } from "./TagManagerFiles";
import { toolKeys } from "./takesKeys";
import { takeFocus } from "../ui/focus";

/** Ctrl+N: "New tag" (board 49, Q1); Ctrl+K: the find. */
handle("tagManager", { newTag: tm.askNew, find: wantFind });

/** Escape clears the tags picked, else goes back. */
const keys = toolKeys({ close: () => (picks.picked.value.size > 0 ? picks.clear() : closeTags()) });

/** Escape clears the tags picked, else goes back, and Ctrl+N opens "New tag"; while a dialog of the manager is open, the keys are its own. */
function onKey(event: KeyboardEvent): void {
  if (tm.creating.value || tm.splitting.value !== null || tr.asking.value !== null) return;
  const command = commandFor("tagManager", event);
  if (command === undefined) return keys(event);
  event.preventDefault();
  run("tagManager", command);
}

/** The tag manager over the browser while its tab is shown, or nothing. */
export function TagManager(): JSX.Element | null {
  return tagsShown() ? <OpenManager /> : null;
}

/** The open screen. It takes the keyboard while it is open and gives it back after. */
function OpenManager(): JSX.Element {
  useEffect(() => void scoring.load(), [tm.tags.value]); // the rules are fitted again after answers
  useEffect(() => picks.clear, []); // the picks go with the screen
  return (
    <ToolTab onKey={onKey}>
      <Bar />
      <Problem />
      <ListFailed title={t("tagman.failed")} failed={tm.loadFailed.error} onRetry={() => void tm.load()} />
      <Body />
      <SplitDialog />
      <NewTagDialog />
      <TagRuleDialog />
      <PickedMenu />
    </ToolTab>
  );
}

/** Whether the line shown lists tags: the table, the chosen tag and, from broad, its files. */
const listsTags = (): boolean => tm.isTagLine(tm.shown.value);

/** The rail, the list and the chosen thing; from the broad breakpoint of the window, beside a line of tags, the chosen tag's files (board 248). */
function Body(): JSX.Element {
  const broad = useWindowFrom(BREAK_BROAD);
  const three = broad && listsTags();
  return (
    <div class={three ? "tool__body tagman__body--files" : "tool__body"}>
      <Kinds />
      <Middle compact={three} />
      <Chosen />
      {three ? <TagFiles tag={showsPicked() ? undefined : tm.current()} /> : null}
    </div>
  );
}

/** Back, the title, and the find with the Kind and Files filters. */
function Bar(): JSX.Element {
  return (
    <div class="panel tool__bar">
      <Button icon="chevron-left" onClick={closeTags}>
        {t("tagman.back")}
      </Button>
      <Heading title={t("tagman.title")} />
      <div class="tagman__search">
        <ListFind
          scope="tagManager"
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
  const kinds = [
    { value: "", label: t("tagman.all") },
    ...tm.kindOrder().map((k) => ({ value: k, label: kindName(k) })),
  ];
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
    {
      label: t("tagrule.title"),
      value: tm.list.filters.value.rule,
      options: [
        { value: "", label: t("tagrule.filter.any") },
        { value: "on", label: t("tagrule.filter.on"), chip: t("tagrule.filter.chip") },
      ],
      onChange: (v) => tm.list.filter("rule", v),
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
      <RailSection part="kinds">
        <KindRow which="all" label={t("tagman.all")} count={counts.all} />
        {tm.kindOrder().map((kind) => (
          <KindRow key={kind} which={kind} label={kindName(kind)} count={counts[kind]} />
        ))}
      </RailSection>
      <RailSection part="attention">
        <Attention sites={sites} counts={counts} />
      </RailSection>
      <TagManagerTaggers />
    </nav>
  );
}

export interface AttentionProps {
  sites: number;
  counts: ReturnType<typeof tm.counts>;
}

/** What needs attention, with how many each has. */
function Attention({ sites, counts }: AttentionProps): JSX.Element {
  return (
    <>
      <KindRow attention which="dupes" label={t("tagman.alike")} count={pairing.pairs.value.length} />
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
      <KindRow attention which="undescribed" label={t("tagman.undescribed")} count={counts.undescribed} />
    </>
  );
}

export interface MiddleProps {
  /** Beside the chosen tag's files: the list is a compact column (board 248). */
  compact: boolean;
}

/** The middle: the pairs, the names from sites, the ignored names, or a table of tags. */
function Middle({ compact }: MiddleProps): JSX.Element {
  const which = tm.shown.value;
  if (which === "dupes") return <PairList />;
  if (which === "checks") return <CheckList />;
  if (which === "ignored") return <IgnoredList />;
  if (which === "sites") return <SitesNone />;
  return <TagTable compact={compact} />;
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

/** A click, Space or the arrows choose a tag; Ctrl and a click or Ctrl+Space picks it beside the others (board 74). */
function chooseTag(tag: Tag, extend: boolean): void {
  if (extend) return picks.pick(tag.id);
  picks.clear();
  tm.choose(tag.id);
}

/** Puts the focus in the panel's first field: Enter on a row, as board 50 says. */
function focusPanel(): void {
  queueMicrotask(() => takeFocus(document.querySelector<HTMLInputElement>(".tagman__panel input")));
}

/** Keeps the chosen tag's row in sight: a tag just made, or one chosen with the arrows. */
function useChosenInView(box: RefObject<HTMLElement | null>): void {
  const chosen = tm.chosen.value;
  useEffect(() => {
    box.current?.querySelector(".ap-lrow.is-selected")?.scrollIntoView({ block: "nearest" });
  }, [chosen]);
}

/**
 * The list comes back from a line that lists no tags (the pairs, the ignored names): the chosen tag stays
 * while this line lists it, else the line's first tag is chosen, so the panel never shows a tag the list
 * beside it does not have. With no tag chosen none is, and nothing changes before the tags are read.
 */
function useChosenListed(list: readonly Tag[]): void {
  useEffect(() => {
    const first = list[0];
    if (tm.chosen.value !== 0 && first && !list.some((x) => x.id === tm.chosen.value)) tm.choose(first.id);
  }, []);
}

/** What the rule filter keeps: every tag, or those whose rule is on. */
function passesRule(): (tag: Tag) => boolean {
  if (tm.list.filters.value.rule !== "on") return () => true;
  const on = tr.tagsOn();
  return (tag) => on.has(tag.id);
}

/** The tags of the line chosen at the left that the find and the filters keep, in the sort's order; a click or the arrow keys choose one, Enter goes to its panel. */
function TagTable({ compact }: MiddleProps): JSX.Element {
  const [box, width] = useWidth<HTMLElement>();
  useChosenInView(box);
  const set = columnSet(width, compact);
  const list = tm
    .listed(tm.tags.value, tm.shown.value, tm.query.value, tm.filesFilter(), tm.list.sort.value)
    .filter(passesRule());
  useChosenListed(list);
  useKeepChosen(
    list,
    (x) => x.id === tm.chosen.value,
    (x) => tm.choose(x.id),
    [tm.query.value, tm.filesFilter(), tm.list.filters.value.rule, tm.shown.value, tm.list.sort.value],
  );
  return (
    <section class="panel tagman__list tagman__list--tags" aria-label={t("tagman.table")} ref={box}>
      {tm.shown.value === "empty" ? <EmptyActions tags={list} /> : null}
      <Table
        aria-label={t("tagman.table")}
        columns={tagColumns(set)}
        rows={list}
        draw={tagRow(set)}
        sort={tm.list.sort.value}
        onSort={sortBy}
        chosen={tm.chosen.value}
        onChoose={chooseTag}
        onPick={(tags) => picks.pickRun(tags.map((tag) => tag.id))}
        onOpen={focusPanel}
        onContextMenu={openPickedMenu}
        empty={noTags()}
        onEmptyAction={() => (tm.query.value = "")}
        sticky
      />
    </section>
  );
}

/** A press of a column's header sorts by it; the words of a tag (its other names, its description) do not sort. */
function sortBy(key: TagColumn, dir: SortDir): void {
  if (key !== "aliases" && key !== "description") tm.list.press(key, dir);
}

/** What the table says with no row: no tag at all yet, none the find matches (and the filters on), or none in the line. */
function noTags(): TableEmpty {
  if (tm.tags.value.length === 0) return { title: t("tagman.noTagsYet"), body: t("tagman.noTagsYetBody") };
  const text = tm.query.value.trim();
  if (text === "") return { title: t("tagman.noTags") };
  const on = tagFilters()
    .map((f) => f.options.find((o) => o.value !== "" && o.value === f.value))
    .filter((o) => o !== undefined)
    .map((o) => o.chip ?? o.label);
  return {
    title: t("tagman.noMatch.title", { text }),
    body: on.length > 0 ? t("tagman.noMatch.filters", { filters: formatList(on) }) : t("tagman.noMatch.body"),
    action: t("list.clearFind"),
  };
}

export interface EmptyActionsProps {
  /** The tags the table lists. */
  tags: readonly Tag[];
}

/** Over the tags on no file: "Delete them all", those listed alone, not asked first: its toast has Undo (ADR 0046 §9). */
function EmptyActions({ tags }: EmptyActionsProps): JSX.Element {
  return (
    <div class="tagman__actions">
      <Button
        size="sm"
        variant="danger"
        icon="trash"
        disabled={tags.length === 0}
        onClick={() => void tm.removeEmpty(tags)}
      >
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
  if (showsPicked()) return <PickedPanel />;
  const tag = tm.current();
  return (
    <section
      class="panel tagman__panel"
      aria-label={tag ? shownTagName(tag) : t("tagman.choose")}
      onKeyDown={backToList}
    >
      {tag ? <TagPanel key={tag.id} tag={tag} /> : <EmptyState plain title={t("tagman.choose")} />}
    </section>
  );
}

/** Escape in a field of the panel gives the focus back to the list, on the same row, and does not close the manager; a menu or a question uses it first. */
function backToList(e: KeyboardEvent): void {
  const field = e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement;
  if (e.key !== "Escape" || e.defaultPrevented || !field) return;
  e.preventDefault();
  takeFocus(document.querySelector<HTMLElement>(".tagman__list .ap-table__body [tabindex='0']"));
}
