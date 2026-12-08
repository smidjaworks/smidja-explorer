// The tag manager (design boards 32 and 38): a tab of its own, like the
// settings. The kinds and what needs attention at the left, the table of
// tags (or the pairs, or the ignored names) in the middle, the chosen tag
// (or the pair, or what the line is) at the right; Back and Escape close it.
// Files dragged in from Explorer onto a tag's row get the tag (board 104).
// The only markup written here is layout.

import type { JSX, RefObject } from "preact";
import { useEffect, useRef } from "preact/hooks";
import type { Tag } from "../api";
import { handle, run } from "../commands";
import { formatList, formatNumber, t } from "../i18n";
import { wantFind } from "../listfind";
import { commandFor } from "../keymap";
import * as review from "../review";
import { closeTags, reviewSiteNames, reviewTag, tagsShown } from "../tabs";
import * as ignoring from "../tagignored";
import * as tm from "../tagmanager";
import * as pairing from "../tagpairs";
import * as picks from "../tagpicks";
import * as scoring from "../tagscoring";
import * as tagdrop from "../tagdrop";
import { shownTagName } from "../shipped";
import * as pf from "../personfaces";
import { PersonName } from "./PersonFace";
import * as tagging from "../tagging";
import { useKeepChosen } from "../listview";
import {
  Button,
  EmptyState,
  Heading,
  SidebarRow,
  Table,
  type ListCell,
  type TableColumn,
  type TableEmpty,
  type TableRow,
} from "../ui";
import { ListFind, type FilterOption, type FindFilter } from "./ListFind";
import { Problem } from "./Problem";
import { ToolFailed, ToolTab } from "./ToolTab";
import { kindName } from "./kindText";
import { IgnoredAbout, IgnoredList } from "./TagManagerIgnored";
import { CheckAbout, CheckList } from "./TagManagerChecks";
import { SplitDialog } from "./TagManagerIdentity";
import { NewTagDialog } from "./TagManagerNew";
import { PairList, PairPanel } from "./TagManagerPairs";
import { RailSection } from "./TagManagerRail";
import { scoredText, TagPanel } from "./TagManagerPanel";
import { openPickedMenu, PickedMenu, PickedPanel, showsPicked } from "./TagManagerPicked";
import { TagManagerTaggers } from "./TagManagerTaggers";
import { toolKeys } from "./takesKeys";
import { takeFocus } from "../ui/focus";

/** Ctrl+N: "New tag" (board 49, Q1); Ctrl+K: the find. */
handle("tagManager", { newTag: tm.askNew, find: wantFind });

/** Escape clears the tags picked, else goes back. */
const keys = toolKeys({ close: () => (picks.picked.value.size > 0 ? picks.clear() : closeTags()) });

/** Escape clears the tags picked, else goes back, and Ctrl+N opens "New tag"; while a dialog of the manager is open, the keys are its own. */
function onKey(event: KeyboardEvent): void {
  if (tm.creating.value || tm.splitting.value !== null) return;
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
      <LoadFailed />
      <div class="tool__body">
        <Kinds />
        <Middle />
        <Chosen />
      </div>
      <SplitDialog />
      <NewTagDialog />
      <PickedMenu />
    </ToolTab>
  );
}

/** A read of the tags that failed, with Try again (board 75). */
function LoadFailed(): JSX.Element | null {
  const failed = tm.loadFailed.error.value;
  if (!failed) return null;
  return <ToolFailed title={t("tagman.failed")} error={failed} onRetry={() => void tm.load()} />;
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

/** The middle: the pairs, the names from sites, the ignored names, or a table of tags. */
function Middle(): JSX.Element {
  const which = tm.shown.value;
  if (which === "dupes") return <PairList />;
  if (which === "checks") return <CheckList />;
  if (which === "ignored") return <IgnoredList />;
  if (which === "sites") return <SitesNone />;
  return <TagTable />;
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

/** A suggested count: a press of the cell that opens the review tab on the tag's group (board 101), or 0. */
function suggestedCell(tag: Tag): ListCell {
  if (tag.suggested === 0) return { text: formatNumber(0), mono: true };
  return {
    text: formatNumber(tag.suggested),
    mono: true,
    onClick: () => reviewTag(tag.id),
    pressLabel: t("tagman.reviewTag", { count: tag.suggested, name: shownTagName(tag) }),
  };
}

/** Which files the tag is for, blank for any (board 59). */
const mediaText = (tag: Tag): string => {
  const media = tagging.mediaOf(tag);
  return media === "any" ? "" : t(`tags.media.${media}`);
};

/** A column of the tag table: one it sorts by, the other names, or how a tag is scored. */
type TagColumn = tm.TagSort | "aliases" | "scored";

/** Whether a column sorts the tags. */
const sorts = (key: TagColumn): key is tm.TagSort => key !== "aliases" && key !== "scored";

/** A tag's name; a person recognised by face has one of its faces before it (board 146, section 6). */
function nameCell(tag: Tag): string | ListCell {
  const face = tag.byFace ? pf.faceOf.value.get(tag.id) : undefined;
  return face ? { text: <PersonName name={shownTagName(tag)} face={face} /> } : shownTagName(tag);
}

/** A tag as a row of the table: picked with others, drawn so; on no file, muted. */
const tagRow = (tag: Tag, scored: boolean): TableRow => ({
  ...(picks.picked.value.has(tag.id) ? { selected: true } : {}),
  key: tag.id,
  cells: [
    nameCell(tag),
    kindName(tag.type),
    mediaText(tag),
    formatList((tag.otherNames ?? []).map((a) => a.text)),
    formatNumber(tag.count),
    suggestedCell(tag),
    ...(scored ? [scoredText(scoring.scoredOf(tag))] : []),
  ],
  ...(tag.count === 0 ? { muted: true } : {}),
  drop: tagdrop.tagDrop({ key: `manager:${tag.id}`, tag: tag.id, name: tag.name, medium: tag.type === "medium" }),
});

/**
 * The table's columns (board 68): tag, kind, applies to, other names (no sort),
 * files and suggested at the right, and how it is scored. Suggested is sized in
 * the type's units, so its header and its sort arrow fit. The tag's name takes
 * twice the room of the other names and never less than a short name, so the
 * other columns do not cut it short in a narrow list.
 */
function tagColumns(scored: boolean): TableColumn<TagColumn>[] {
  const count = { align: "end", mono: true, sortable: true, first: "descending" } as const;
  return [
    { key: "name", label: t("tagman.head.tag"), width: "minmax(16ch, 2fr)", sortable: true },
    { key: "kind", label: t("tagman.head.kind"), width: "var(--column-short)", sortable: true },
    { key: "media", label: t("tags.media.label"), width: "var(--column-short)", sortable: true },
    { key: "aliases", label: t("tagman.head.aliases"), width: "minmax(0, 1fr)" },
    { key: "files", label: t("tagman.head.files"), width: "10ch", ...count },
    { key: "suggested", label: t("tagman.head.suggested"), width: "12ch", ...count },
    ...(scored ? [{ key: "scored" as const, label: t("tagman.head.scored"), width: "var(--column-xs)" }] : []),
  ];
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
function useChosenInView(): RefObject<HTMLElement | null> {
  const box = useRef<HTMLElement>(null);
  const chosen = tm.chosen.value;
  useEffect(() => {
    box.current?.querySelector(".ap-lrow.is-selected")?.scrollIntoView({ block: "nearest" });
  }, [chosen]);
  return box;
}

/** The tags of the line chosen at the left that the find and the filters keep, in the sort's order; a click or the arrow keys choose one, Enter goes to its panel. */
function TagTable(): JSX.Element {
  const box = useChosenInView();
  const list = tm.listed(tm.tags.value, tm.shown.value, tm.query.value, tm.filesFilter(), tm.list.sort.value);
  const scored = scoring.shown();
  useKeepChosen(
    list,
    (x) => x.id === tm.chosen.value,
    (x) => tm.choose(x.id),
    [tm.query.value, tm.filesFilter(), tm.shown.value, tm.list.sort.value],
  );
  return (
    <section class="panel tagman__list" aria-label={t("tagman.table")} ref={box}>
      {tm.shown.value === "empty" ? <EmptyActions count={list.length} /> : null}
      <Table
        aria-label={t("tagman.table")}
        columns={tagColumns(scored)}
        rows={list}
        draw={(tag) => tagRow(tag, scored)}
        sort={tm.list.sort.value}
        onSort={(key, dir) => {
          if (sorts(key)) tm.list.press(key, dir);
        }}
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
  count: number;
}

/** Over the tags on no file: "Delete them all", not asked first: its toast has Undo (ADR 0046 §9). */
function EmptyActions({ count }: EmptyActionsProps): JSX.Element {
  return (
    <div class="tagman__actions">
      <Button size="sm" variant="danger" icon="trash" disabled={count === 0} onClick={() => void tm.remove("empty")}>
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
