// The group chosen on the duplicates screen (design board 12): a card per
// copy with the mark of the one kept and why, what the kept copy gets from
// the others, Keep all and the move to the recycle bin, asked first. While
// deleting is off a banner says so and opens the settings at Files. After a
// move that was not all well, the result of each copy.

import type { JSX } from "preact";
import type { DuplicateCopy, DuplicateGroup } from "../api";
import * as dupes from "../duplicates";
import { lookInDuplicates } from "../looks";
import { showMenu } from "../picturemenu";
import { pointOf } from "../ui";
import { tileAction } from "./TileFind";
import { formatDate, formatList, formatNumber, formatSize, t, textFor } from "../i18n";
import { pictureProps } from "../picture";
import { allowDelete, section } from "../settings";
import { openSettings } from "../tabs";
import { tagById } from "../tagging";
import * as tiles from "../tilesize";
import {
  Banner,
  Button,
  Dialog,
  GridTile,
  Heading,
  PropertyList,
  Status,
  Table,
  type PropertyItem,
  type TableColumn,
} from "../ui";

/** Copy, result. The header and every row share them. */
/** The copy and what became of it; nothing sorts, the group's order. */
const resultColumns = (): TableColumn<"copy" | "result">[] => [
  { key: "copy", label: t("dupes.result.copy"), width: "minmax(0, 1.2fr)" },
  { key: "result", label: t("dupes.result.result"), width: "minmax(0, 2fr)" },
];
/** How many names the question shows before it counts the rest. */
const NAMES_SHOWN = 3;

export interface GroupPanelProps {
  group: DuplicateGroup;
}

/** The group chosen: what it is, its copies, what the kept one gets, and what to do. */
export function GroupPanel({ group }: GroupPanelProps): JSX.Element {
  const kept = dupes.keptOf(group);
  return (
    <section class="panel tool__main dupes__group" aria-label={heading(group)}>
      <Heading title={heading(group)}>{t(group.exact ? "dupes.group.exactBody" : "dupes.group.nearBody")}</Heading>
      <span class="hint">{t("dupes.copy.about")}</span>
      {allowDelete() ? null : <DeletingOff exact={group.exact} />}
      <Results />
      <div class="dupes__cards" style={`--tile: ${tiles.size.value}px`} aria-label={t("dupes.copies")}>
        {dupes.cards(group).map((c) => (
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

/** One copy: its picture and name, its state, its facts, and what can be done with it alone; a copy binned stays a gone tile until the group is left (board 51), the card itself not dimmed. */
function CopyCard({ group, copy, kept }: CopyCardProps): JSX.Element {
  const gone = dupes.isBinned(copy.id);
  const under = !gone && copy.id === dupes.cursorCopy(group);
  const cls = `dupes__card ap-ring-inset${under ? " is-focus" : ""}`;
  const height = tiles.size.value;
  const picture = pictureProps(copy.row, tiles.wantsLargeAt(height));
  const tile = gone ? "gone" : copy.id === kept ? "selected" : "default";
  const onMenu = (e: MouseEvent): void => {
    e.preventDefault();
    if (gone) return;
    dupes.cursor.value = copy.id;
    showMenu({ at: pointOf(e), rows: [copy.row], open: () => lookInDuplicates(copy.id) });
  };
  return (
    <div
      class={cls}
      tabIndex={under ? 0 : -1}
      aria-label={copy.row.name}
      onFocus={() => (gone ? undefined : (dupes.cursor.value = copy.id))}
      onContextMenu={onMenu}
    >
      <GridTile
        height={height}
        {...picture}
        state={tile}
        {...(gone ? { reason: t("dupes.copy.binned") } : {})}
        name={copy.row.name}
        title={copy.row.name}
        {...(gone ? {} : { onDblClick: () => lookInDuplicates(copy.id), ...tileAction(copy.row) })}
      />
      <CopyStatus group={group} copy={copy} kept={kept} />
      <PropertyList items={facts(copy)} />
      {gone ? null : <CopyActions group={group} copy={copy} kept={kept} />}
    </div>
  );
}

/** A copy's own buttons: Keep (pressed while kept), To the bin, Not a duplicate (not for the same file), and Keep this one instead; on the copy marked to keep, To the bin and Not a duplicate are greyed. */
function CopyActions({ group, copy, kept }: CopyCardProps): JSX.Element {
  const marked = copy.id === kept;
  const binWhy = marked ? t("dupes.copy.markOther") : allowDelete() ? "" : t("dupes.copy.binOff");
  return (
    <div class="dupes__card-actions">
      <Button
        size="sm"
        variant="quiet"
        pressed={marked || copy.kept}
        disabled={marked}
        onClick={() => void dupes.keep(copy.id)}
      >
        {t("dupes.copy.keep")}
      </Button>
      <Button
        size="sm"
        variant="quiet"
        disabled={binWhy !== ""}
        {...(binWhy ? { title: binWhy } : {})}
        onClick={() => dupes.askBin(copy.id)}
      >
        {t("dupes.copy.bin")}
      </Button>
      {group.exact ? null : (
        <Button
          size="sm"
          variant="plain"
          disabled={marked}
          {...(marked ? { title: t("dupes.copy.markOther") } : {})}
          onClick={() => void dupes.notDuplicate(copy.id)}
        >
          {t("dupes.notDuplicate")}
        </Button>
      )}
      {marked ? null : (
        <Button size="sm" variant="plain" onClick={() => dupes.keepInstead(copy.id)}>
          {t("dupes.keepInstead")}
        </Button>
      )}
      {binWhy ? <span class="hint dupes__card-why">{binWhy}</span> : null}
    </div>
  );
}

/** Marked to keep and why; in the recycle bin; kept by your answer; goes with the others; or stays, being no pair of the one kept. */
function CopyStatus({ group, copy, kept }: CopyCardProps): JSX.Element {
  if (dupes.isBinned(copy.id)) return <Status tone="danger">{t("dupes.copy.binned")}</Status>;
  if (copy.id === kept) {
    const why = dupes.yourChoice(group) ? t("dupes.keep.yours") : keepReason(group);
    return <Status tone="ok">{why}</Status>;
  }
  if (copy.kept) return <Status tone="ok">{t("dupes.copy.kept")}</Status>;
  if (!dupes.isPaired(copy, kept)) return <Status>{t("dupes.stays")}</Status>;
  if (!allowDelete()) return <Status>{t("dupes.copy.open")}</Status>;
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
      <Heading level={4} title={t("dupes.gets", { name: kept.row.name, count: going.length })} />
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
      <Table
        aria-label={t("dupes.result.table")}
        columns={resultColumns()}
        rows={list}
        draw={(r) => ({ key: r.id, cells: [r.name, resultText(r)] })}
      />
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

/** The question before one copy goes to the recycle bin; Cancel comes first. Nothing while it is not asked. */
export function BinDialog(): JSX.Element | null {
  const group = dupes.current();
  const copy = group?.copies.find((c) => c.id === dupes.binning.value);
  if (!group || !copy) return null;
  return (
    <Dialog
      title={t("dupes.bin.title", { name: copy.row.name })}
      cancel={t("dupes.ask.cancel")}
      confirm={t("dupes.bin.confirm")}
      onCancel={dupes.cancelBin}
      onConfirm={() => void dupes.confirmBin()}
    >
      <p>{t("dupes.bin.body", { name: dupes.keptCopy(group)?.row.name ?? "" })}</p>
    </Dialog>
  );
}
