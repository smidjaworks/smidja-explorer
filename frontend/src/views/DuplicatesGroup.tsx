// The group chosen on the duplicates screen (design board 12): a card per
// copy with the mark of the one kept and why, what the kept copy gets from
// the others, Keep all and the move to the recycle bin, asked first. While
// deleting is off a banner says so and opens the settings at Files. After a
// move that was not all well, the result of each copy.

import type { JSX } from "preact";
import type { DuplicateCopy, DuplicateGroup } from "../api";
import * as dupes from "../duplicates";
import { formatDate, formatList, formatNumber, formatSize, t, textFor } from "../i18n";
import { pictureUrl } from "../picture";
import { allowDelete, section } from "../settings";
import { openSettings } from "../tabs";
import { tagById } from "../tagging";
import { Banner, Button, Dialog, GridTile, GroupHeader, ListRow, PropertyList, Status, type PropertyItem } from "../ui";

/** Copy, result. The header and every row share them. */
const RESULT_COLUMNS = "minmax(0, 1.2fr) minmax(0, 2fr)";
/** How many names the question shows before it counts the rest. */
const NAMES_SHOWN = 3;

export interface GroupPanelProps {
  group: DuplicateGroup;
}

/** The group chosen: what it is, its copies, what the kept one gets, and what to do. */
export function GroupPanel({ group }: GroupPanelProps): JSX.Element {
  const kept = dupes.keptOf(group);
  return (
    <section class="panel dupes__group" aria-label={heading(group)}>
      <div class="dupes__head">
        <span class="dupes__title">{heading(group)}</span>
        <span class="hint">{t(group.exact ? "dupes.group.exactBody" : "dupes.group.nearBody")}</span>
      </div>
      {allowDelete() ? null : <DeletingOff exact={group.exact} />}
      <Results />
      <div class="dupes__cards" aria-label={t("dupes.copies")}>
        {group.copies.map((c) => (
          <CopyCard key={c.id} group={group} copy={c} kept={kept} />
        ))}
      </div>
      <Gets group={group} />
      <Actions group={group} />
    </section>
  );
}

/** "3 copies of the same picture". */
const heading = (g: DuplicateGroup): string =>
  t(g.exact ? "dupes.group.exact" : "dupes.group.near", { count: g.copies.length });

export interface DeletingOffProps {
  exact: boolean;
}

/** Moving is switched off: the banner, and the way to the switch in Settings › Files. */
function DeletingOff({ exact }: DeletingOffProps): JSX.Element {
  const open = (): void => {
    section.value = "files";
    openSettings();
  };
  return (
    <Banner action={t("dupes.openSettings")} onAction={open}>
      {t(exact ? "dupes.off.exact" : "dupes.off")}
    </Banner>
  );
}

export interface CopyCardProps {
  group: DuplicateGroup;
  copy: DuplicateCopy;
  /** The copy kept. */
  kept: number;
}

/** One copy: its picture and name, whether it is kept and why, its facts, and what can be done with it. */
function CopyCard({ group, copy, kept }: CopyCardProps): JSX.Element {
  const isKept = copy.id === kept;
  const src = pictureUrl(copy.row);
  return (
    <div class="dupes__card">
      <GridTile
        ratio="4 / 3"
        {...(src === undefined ? {} : { src })}
        state={isKept ? "selected" : "default"}
        name={copy.row.name}
        title={copy.row.name}
      />
      <CopyStatus group={group} copy={copy} kept={kept} />
      <PropertyList items={facts(copy)} />
      {isKept ? null : (
        <div class="dupes__card-actions">
          <Button size="sm" variant="quiet" onClick={() => dupes.keepInstead(copy.id)}>
            {t("dupes.keepInstead")}
          </Button>
          {!group.exact && dupes.isPaired(copy, kept) ? (
            <Button size="sm" variant="plain" onClick={() => void dupes.notSame(copy.id)}>
              {t("dupes.notSame")}
            </Button>
          ) : null}
        </div>
      )}
    </div>
  );
}

/** Kept and why; goes to the recycle bin; or stays, being no pair of the one kept. */
function CopyStatus({ group, copy, kept }: CopyCardProps): JSX.Element {
  if (copy.id === kept) {
    const why = dupes.yourChoice(group) ? t("dupes.keep.yours") : keepReason(group);
    return <Status tone="ok">{why}</Status>;
  }
  if (!dupes.isPaired(copy, kept)) return <Status>{t("dupes.stays")}</Status>;
  if (!allowDelete()) return <Status>{t("dupes.another")}</Status>;
  return <Status tone="danger">{t("dupes.goes")}</Status>;
}

/** Why the copy suggested was chosen. */
function keepReason(g: DuplicateGroup): string {
  if (g.keepReason === "largest") return t("dupes.keep.largest");
  if (g.keepReason === "tags_or_note") return t("dupes.keep.tags_or_note");
  return t("dupes.keep.oldest");
}

/** The facts of a copy: folder, size, since when, tags, note, source. */
function facts(copy: DuplicateCopy): PropertyItem[] {
  const r = copy.row;
  const none = t("dupes.none.value");
  const tags = r.tags?.length ?? 0;
  return [
    { label: t("dupes.fact.folder"), value: copy.place, mono: true },
    {
      label: t("dupes.fact.size"),
      value:
        r.width > 0
          ? t("dupes.size", { size: formatSize(r.size), width: r.width, height: r.height })
          : formatSize(r.size),
    },
    { label: t("dupes.fact.since"), value: r.createdMs > 0 ? formatDate(r.createdMs) : none },
    { label: t("dupes.fact.tags"), value: tags > 0 ? formatNumber(tags) : none },
    { label: t("dupes.fact.note"), value: copy.note ? t("dupes.note", { note: copy.note }) : none, clamp: 2 },
    { label: t("dupes.fact.source"), value: copy.siteName || t("dupes.site.unknown") },
  ];
}

export interface GetsProps {
  group: DuplicateGroup;
}

/** What the copy kept gets from those that go: tags, notes, sources. Nothing while none goes or deleting is off. */
function Gets({ group }: GetsProps): JSX.Element | null {
  const kept = dupes.keptCopy(group);
  const going = dupes.goes(group);
  if (!kept || going.length === 0 || !allowDelete()) return null;
  const g = dupes.gains(group);
  const tagNames = g.tags.map((id) => tagById(id)?.name ?? "").filter((n) => n !== "");
  const notes = formatList(g.notes.map((note) => t("dupes.note", { note })));
  const items: PropertyItem[] = [
    {
      label: t("dupes.fact.tags"),
      value:
        tagNames.length > 0
          ? t("dupes.gets.tags", { tags: formatList(tagNames), count: tagNames.length })
          : t("dupes.gets.noTags"),
    },
    {
      label: t("dupes.fact.note"),
      value:
        g.notes.length === 0
          ? t("dupes.none.value")
          : t(g.ownNote ? "dupes.gets.notes" : "dupes.gets.notesOnly", { notes }),
      clamp: 3,
    },
    {
      label: t("dupes.gets.sourcesLabel"),
      value: g.sites.length > 0 ? t("dupes.gets.sites", { sites: formatList(g.sites) }) : t("dupes.gets.sources"),
    },
  ];
  return (
    <div class="dupes__gets">
      <GroupHeader name={t("dupes.gets", { name: kept.row.name, count: going.length })} />
      <PropertyList items={items} />
    </div>
  );
}

export interface ActionsProps {
  group: DuplicateGroup;
}

/** What happens to the others, Keep all, and the move, which only shows while deleting is on and a copy can go. */
function Actions({ group }: ActionsProps): JSX.Element {
  const count = dupes.goes(group).length;
  const moving = allowDelete() && count > 0;
  return (
    <div class="dupes__actions">
      {moving ? <span class="hint dupes__footer">{t("dupes.footer", { count })}</span> : null}
      <Button onClick={() => void dupes.keepAll()}>{t("dupes.keepAll")}</Button>
      {moving ? (
        <Button variant="primary" icon="trash" onClick={dupes.ask}>
          {t("dupes.move", { count })}
        </Button>
      ) : null}
    </div>
  );
}

/** The result of each copy of the last move, while one was not moved or kept its tags; nothing otherwise. */
function Results(): JSX.Element | null {
  const list = dupes.results.value;
  if (!list) return null;
  const notMoved = list.filter((r) => !r.recycled).length;
  const head = [t("dupes.result.copy"), t("dupes.result.result")];
  return (
    <div class="dupes__results">
      {notMoved > 0 ? (
        <Banner tone="warn" title={t("dupes.result.notMoved", { count: notMoved, total: list.length })}>
          {t("dupes.result.notMovedBody", { count: notMoved })}
        </Banner>
      ) : (
        <Banner tone="warn">
          {t("dupes.result.notFolded", { count: list.filter((r) => r.reason !== "").length })}
        </Banner>
      )}
      <div role="table" aria-label={t("dupes.result.table")}>
        <ListRow header columns={RESULT_COLUMNS} cells={head} />
        {list.map((r) => (
          <ListRow key={r.id} columns={RESULT_COLUMNS} cells={[r.name, resultText(r)]} />
        ))}
      </div>
    </div>
  );
}

/** What became of a copy, from its reason code. */
function resultText(r: dupes.Result): string {
  if (r.reason === "") return t("dupes.result.moved");
  return textFor(`dupes.result.${r.reason}`) ?? t("dupes.result.other");
}

/** The names of the first copies, and how many more there are. */
function named(copies: readonly DuplicateCopy[]): string {
  const names = copies.slice(0, NAMES_SHOWN).map((c) => c.row.name);
  const more = copies.length - names.length;
  return more > 0 ? t("dupes.ask.more", { names: formatList(names), count: more }) : formatList(names);
}

/** The question before the others go to the recycle bin; Cancel comes first. Nothing while it is not asked. */
export function RemoveDialog(): JSX.Element | null {
  const group = dupes.current();
  if (!dupes.asking.value || !group) return null;
  const going = dupes.goes(group);
  const count = going.length;
  return (
    <Dialog
      title={t("dupes.ask.title", { count })}
      cancel={t("dupes.ask.cancel")}
      confirm={t("dupes.ask.confirm", { count })}
      onCancel={dupes.cancel}
      onConfirm={() => void dupes.confirm()}
    >
      <p class="delete__names">{named(going)}</p>
      <p>{t("dupes.ask.body", { count, name: dupes.keptCopy(group)?.row.name ?? "" })}</p>
    </Dialog>
  );
}
