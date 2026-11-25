// The tag manager, first version (design board 32): a tab of its own, like
// the settings. The kinds and the tags on no file at the left, the table of
// tags in the middle, the chosen tag at the right; Back and Escape close it.
// The only markup written here is layout.

import type { JSX } from "preact";
import type { Tag } from "../api";
import { formatList, formatNumber, t } from "../i18n";
import { closeTags, tagsShown } from "../tabs";
import * as tm from "../tagmanager";
import { Button, EmptyState, Field, ListRow, SidebarRow } from "../ui";
import { Problem } from "./Problem";
import { kindName } from "./TagField";
import { TagManagerDialogs } from "./TagManagerDialogs";
import { TagPanel } from "./TagManagerPanel";
import { questionOpen, useTakesKeys } from "./takesKeys";

/** Tag, kind, other names, files. The header and every row share them. */
const COLUMNS = "minmax(0, 1fr) 90px minmax(0, 1fr) 70px";

/** A field with text in it: Escape there is the field's, not the screen's. */
const holdsText = (target: EventTarget | null): boolean =>
  (target instanceof HTMLInputElement || target instanceof HTMLTextAreaElement) && target.value !== "";

/** Escape goes back, unless it was pressed in a field with text in it or a question is open. */
function onKey(event: KeyboardEvent): void {
  if (event.defaultPrevented || event.key !== "Escape" || questionOpen() || holdsText(event.target)) return;
  event.preventDefault();
  closeTags();
}

/** The tag manager over the browser while its tab is shown, or nothing. */
export function TagManager(): JSX.Element | null {
  return tagsShown() ? <OpenManager /> : null;
}

/** The open screen. It takes the keyboard while it is open and gives it back after. */
function OpenManager(): JSX.Element {
  const root = useTakesKeys(onKey);
  return (
    <div class="tagman" ref={root} tabIndex={-1}>
      <Bar />
      <Problem />
      <div class="tagman__body">
        <Kinds />
        <Table />
        <Chosen />
      </div>
      <TagManagerDialogs />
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
    </div>
  );
}

export interface KindRowProps {
  which: tm.Shown;
  label: string;
  count: number;
}

/** One line of the list at the left. */
function KindRow({ which, label, count }: KindRowProps): JSX.Element {
  return (
    <SidebarRow
      label={label}
      count={formatNumber(count)}
      current={tm.shown.value === which}
      onClick={() => tm.show(which)}
    />
  );
}

/** Every tag, each kind, and the tags on no file, with how many each has. */
function Kinds(): JSX.Element {
  const counts = tm.counts(tm.tags.value);
  return (
    <nav class="panel tagman__kinds" aria-label={t("tagman.kinds")}>
      <h2 class="section-label">{t("tagman.kinds")}</h2>
      <KindRow which="all" label={t("tagman.all")} count={counts.all} />
      {tm.KINDS.map((kind) => (
        <KindRow key={kind} which={kind} label={kindName(kind)} count={counts[kind]} />
      ))}
      <h2 class="section-label">{t("tagman.attention")}</h2>
      <KindRow which="empty" label={t("tagman.empty")} count={counts.empty} />
    </nav>
  );
}

/** A tag as a row of the table. */
const cells = (tag: Tag): (string | { text: string; mono: boolean })[] => [
  tag.name,
  kindName(tag.type),
  formatList(tag.aliases ?? []),
  { text: formatNumber(tag.count), mono: true },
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

/** The tags of the line chosen at the left that the search finds; a click chooses one. */
function Table(): JSX.Element {
  const list = tm.listed(tm.tags.value, tm.shown.value, tm.query.value);
  const head = [t("tagman.head.tag"), t("tagman.head.kind"), t("tagman.head.aliases"), t("tagman.head.files")];
  return (
    <section class="panel tagman__list" aria-label={t("tagman.table")}>
      {tm.shown.value === "empty" ? <EmptyActions count={list.length} /> : null}
      <div class="tagman__table" role="table" tabIndex={0} onKeyDown={(e) => onTableKey(e, list)}>
        <ListRow header columns={COLUMNS} cells={head} />
        {list.map((tag) => (
          <div key={tag.id} role="none" class="tagman__row" onClick={() => tm.choose(tag.id)}>
            <ListRow
              columns={COLUMNS}
              cells={cells(tag)}
              selected={tag.id === tm.chosen.value}
              muted={tag.count === 0}
            />
          </div>
        ))}
      </div>
      {list.length === 0 ? (
        <EmptyState plain title={t(tm.query.value.trim() ? "tagman.noMatch" : "tagman.noTags")} />
      ) : null}
    </section>
  );
}

export interface EmptyActionsProps {
  count: number;
}

/** Over the tags on no file: "Delete them all", asked first. */
function EmptyActions({ count }: EmptyActionsProps): JSX.Element {
  return (
    <div class="tagman__actions">
      <Button size="sm" disabled={count === 0} onClick={() => tm.askDelete("empty")}>
        {t("tagman.deleteEmpty")}
      </Button>
    </div>
  );
}

/** The chosen tag, or a line that says to choose one. */
function Chosen(): JSX.Element {
  const tag = tm.current();
  return (
    <section class="panel tagman__panel" aria-label={tag?.name ?? t("tagman.choose")}>
      {tag ? <TagPanel key={tag.id} tag={tag} /> : <EmptyState plain title={t("tagman.choose")} />}
    </section>
  );
}
