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
import { Button, EmptyState, Field, ListRow, SidebarRow, type ListCell } from "../ui";
import { Problem } from "./Problem";
import { kindName } from "./kindText";
import { IgnoredAbout, IgnoredList } from "./TagManagerIgnored";
import { CheckAbout, CheckList } from "./TagManagerChecks";
import { SplitDialog } from "./TagManagerIdentity";
import { NewTagDialog } from "./TagManagerNew";
import { PairList, PairPanel } from "./TagManagerPairs";
import { scoredText, TagPanel } from "./TagManagerPanel";
import { escapeCloses, useTakesKeys } from "./takesKeys";

/** Tag, kind, other names, files, suggested, and how it is scored while an image similarity model is in use. The header and every row share them. */
const columns = (scored: boolean): string =>
  scored ? "minmax(0, 1fr) 90px minmax(0, 1fr) 64px 76px 160px" : "minmax(0, 1fr) 90px minmax(0, 1fr) 64px 76px";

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

/** Back, the title and the search field. */
function Bar(): JSX.Element {
  return (
    <div class="panel tagman__bar">
      <Button icon="chevron-left" onClick={closeTags}>
        {t("tagman.back")}
      </Button>
      <span class="tagman__title">{t("tagman.title")}</span>
      <div class="tagman__search">
        <Field
          search
          aria-label={t("tagman.search")}
          placeholder={t("tagman.search")}
          spellcheck={false}
          value={tm.query.value}
          onChange={(text) => (tm.query.value = text)}
        />
      </div>
      <Button icon="plus" onClick={tm.askNew}>
        {t("tagman.new")}
      </Button>
    </div>
  );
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
      <h2 class="section-label">{t("tagman.kinds")}</h2>
      <KindRow which="all" label={t("tagman.all")} count={counts.all} />
      {tm.KINDS.map((kind) => (
        <KindRow key={kind} which={kind} label={kindName(kind)} count={counts[kind]} />
      ))}
      <h2 class="section-label">{t("tagman.attention")}</h2>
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

/** A tag as a row of the table. */
const cells = (tag: Tag, scored: boolean): ListCell[] => [
  { text: tag.name },
  { text: kindName(tag.type) },
  { text: formatList((tag.otherNames ?? []).map((a) => a.text)) },
  { text: formatNumber(tag.count), mono: true },
  suggestedCell(tag),
  ...(scored ? [{ text: scoredText(scoring.scoredOf(tag)) }] : []),
];

/** Up and Down choose the tag above or below. */
function onTableKey(event: KeyboardEvent, list: readonly Tag[]): void {
  const by = event.key === "ArrowDown" ? 1 : event.key === "ArrowUp" ? -1 : 0;
  if (by === 0 || list.length === 0) return;
  event.preventDefault();
  const at = list.findIndex((x) => x.id === tm.chosen.value);
  const next = list[Math.max(0, Math.min(list.length - 1, at < 0 ? 0 : at + by))];
  if (next) tm.choose(next.id);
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

/** The tags of the line chosen at the left that the search finds; a click chooses one. */
function Table(): JSX.Element {
  const list = tm.listed(tm.tags.value, tm.shown.value, tm.query.value);
  const scored = scoring.shown();
  const cols = columns(scored);
  const head = [
    t("tagman.head.tag"),
    t("tagman.head.kind"),
    t("tagman.head.aliases"),
    t("tagman.head.files"),
    t("tagman.head.suggested"),
    ...(scored ? [t("tagman.head.scored")] : []),
  ];
  const table = useChosenInView();
  return (
    <section class="panel tagman__list" aria-label={t("tagman.table")}>
      {tm.shown.value === "empty" ? <EmptyActions count={list.length} /> : null}
      <div class="tagman__table" role="table" tabIndex={0} ref={table} onKeyDown={(e) => onTableKey(e, list)}>
        <ListRow header columns={cols} cells={head} />
        {list.map((tag) => (
          <div key={tag.id} role="none" class="tagman__row" onClick={() => tm.choose(tag.id)}>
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

/** The table finds nothing: no tag at all yet, none matches, or none in the line. */
function NoTags(): JSX.Element {
  if (tm.tags.value.length === 0) {
    return (
      <EmptyState plain icon="tag" title={t("tagman.noTagsYet")}>
        {t("tagman.noTagsYetBody")}
      </EmptyState>
    );
  }
  return <EmptyState plain title={t(tm.query.value.trim() ? "tagman.noMatch" : "tagman.noTags")} />;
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
    <section class="panel tagman__panel" aria-label={tag?.name ?? t("tagman.choose")}>
      {tag ? <TagPanel key={tag.id} tag={tag} /> : <EmptyState plain title={t("tagman.choose")} />}
    </section>
  );
}
