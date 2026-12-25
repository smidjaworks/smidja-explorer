// The group chosen on the duplicates screen (design boards 12, 51 and 107):
// a card per copy with the mark of the one kept and why, what the kept copy
// gets from the others, Keep all and the move to the recycle bin, asked
// first. Copies are picked as in the browse grid, the ring on a tile
// meaning picked; from two picked the SelectionBar answers them together.
// While deleting is off a banner says so and opens the settings at Files.
// After a move that was not all well, the result of each copy.

import type { JSX } from "preact";
import type { DuplicateCopy, DuplicateGroup } from "../api";
import { isCommand, run, type CommandId } from "../commands";
import { hintPartsOf } from "../commandtext";
import * as dupes from "../duplicates";
import { lookInDuplicates } from "../looks";
import { showMenu } from "../picturemenu";
import { pointOf } from "../ui";
import { commandItem } from "./commandLines";
import { tileAction } from "./TileFind";
import { formatDate, formatList, formatNumber, formatSize, namesAndMore, t, textFor } from "../i18n";
import { pictureProps } from "../picture";
import { allowDelete } from "../settings";
import { openSettingsAt } from "../tabs";
import { tagById } from "../tagging";
import * as tiles from "../tilesize";
import {
  Banner,
  Button,
  Card,
  Dialog,
  GridTile,
  Heading,
  KeyHints,
  PropertyList,
  SelectionBar,
  Status,
  Table,
  type MenuEntry,
  type PropertyItem,
  type TableColumn,
} from "../ui";
import { shownTagName } from "../shipped";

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

/** The group chosen: what it is, its copies and what the kept one gets, which alone scroll, and at the foot what to do and the keys. */
export function GroupPanel({ group }: GroupPanelProps): JSX.Element {
  const kept = dupes.keptOf(group);
  return (
    <section class="panel tool__main dupes__group" aria-label={heading(group)}>
      <Heading title={heading(group)}>{t(group.exact ? "dupes.group.exactBody" : "dupes.group.nearBody")}</Heading>
      <div class="dupes__scroll">
        <span class="hint">{t("dupes.copy.about")}</span>
        {allowDelete() ? null : <DeletingOff exact={group.exact} />}
        <Results />
        <div
          class="dupes__cards"
          style={`--tile: ${tiles.size.value}px`}
          role="listbox"
          aria-multiselectable
          aria-label={t("dupes.copies")}
        >
          {dupes.cards(group).map((c) => (
            <CopyCard key={c.id} group={group} copy={c} kept={kept} />
          ))}
        </div>
        <Gets group={group} />
      </div>
      <PickedBar group={group} />
      <Actions group={group} />
      <CopyKeys />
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
  const open = (): void => openSettingsAt("files");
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

/** One copy: its picture and name, its state, its facts, and what can be done with it alone; a click picks it (board 107), the ring on its tile meaning picked; a copy binned stays a gone tile until the group is left (board 51), the card itself not dimmed. */
function CopyCard({ group, copy, kept }: CopyCardProps): JSX.Element {
  const gone = dupes.isBinned(copy.id);
  const under = !gone && copy.id === dupes.cursorCopy(group);
  const cls = `dupes__copy ap-ring-inset${under ? " is-focus" : ""}`;
  const height = tiles.size.value;
  const picture = pictureProps(copy.row, tiles.wantsLargeAt(height));
  const tile = gone ? "gone" : dupes.isPicked(group, copy.id) ? "selected" : "default";
  return (
    <div
      class={cls}
      tabIndex={under ? 0 : -1}
      role="option"
      aria-label={copy.row.name}
      aria-selected={!gone && dupes.isPicked(group, copy.id)}
      aria-disabled={gone ? true : undefined}
      onFocus={() => (gone ? undefined : (dupes.cursor.value = copy.id))}
      onClick={(e) => (gone || onButton(e) ? undefined : dupes.clickCopy(copy.id, e))}
      onContextMenu={(e) => copyMenu(e, group, copy)}
    >
      <Card {...(gone ? {} : { actions: <CopyActions group={group} copy={copy} kept={kept} /> })}>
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
        <PropertyList items={facts(copy)} moreLabel={t("metadata.showAll")} />
      </Card>
    </div>
  );
}

/** Whether a click landed on a button of the card: the button acts, the pick stays. */
const onButton = (e: MouseEvent): boolean => e.target instanceof Element && e.target.closest("button") !== null;

/** A right click on a copy: on one not picked it picks that one alone first; the menu acts on every copy picked, with the answers after the picture's lines (board 107). */
function copyMenu(e: MouseEvent, group: DuplicateGroup, copy: DuplicateCopy): void {
  e.preventDefault();
  if (dupes.isBinned(copy.id)) return;
  if (!dupes.isPicked(group, copy.id)) dupes.clickCopy(copy.id, { ctrlKey: false, shiftKey: false });
  const picked = dupes.pickedCopies(group);
  showMenu({
    at: pointOf(e),
    screen: "dupes",
    rows: picked.map((c) => c.row),
    open: () => lookInDuplicates(copy.id),
    ...(picked.length > 1 ? { own: pickedMenu(group, picked.length), onOwn: runPicked } : {}),
  });
}

/** The answers in the menu of the copies picked, each greyed as the bar's: the duplicates' own commands (commands.ts), with the keys that answer the copies picked. */
function pickedMenu(group: DuplicateGroup, count: number): MenuEntry<string>[] {
  const why = dupes.pickedAnswers(group);
  const line = (id: CommandId<"dupes">, label: string, off: boolean): MenuEntry<string> =>
    commandItem("dupes", id, { label, disabled: off });
  const entries = [
    line("keep", t("dupes.pick.keep", { count }), why.keep !== ""),
    line("keepOnly", t("dupes.pick.only", { count }), why.only !== ""),
    line("bin", t("dupes.pick.bin", { count }), why.bin !== ""),
  ];
  if (why.notDuplicates !== null) {
    entries.push(line("notDuplicate", t("dupes.pick.notDuplicates"), why.notDuplicates !== ""));
  }
  return entries;
}

/** Runs a line of the menu of the copies picked. */
function runPicked(value: string): void {
  if (isCommand("dupes", value)) run("dupes", value);
}

/** Why a button of the bar is greyed, as its tooltip. */
function whyText(why: dupes.PickedWhy): string {
  switch (why) {
    case "kept":
      return t("dupes.pick.why.kept");
    case "off":
      return t("dupes.copy.binOff");
    case "marked":
      return t("dupes.copy.markOther");
    case "every":
      return t("dupes.pick.why.every");
    case "noneGo":
      return t("dupes.pick.why.noneGo");
    default:
      return "";
  }
}

/** The keys of the copies (board 107): move, pick, answer the picked, answer the group, step through the groups. */
function CopyKeys(): JSX.Element {
  const items = [
    { keys: [t("key.name.arrows")], text: t("dupes.keys.choose") },
    { keys: [t("key.name.shift"), t("key.name.arrows")], text: t("dupes.keys.run") },
    { keys: hintPartsOf("dupes", "pickAll"), text: t("dupes.keys.all") },
    { keys: [t("key.name.esc")], text: t("dupes.keys.none") },
    { keys: hintPartsOf("dupes", "keep"), text: t("dupes.keys.keep") },
    { keys: hintPartsOf("dupes", "bin"), text: t("dupes.keys.bin") },
    { keys: hintPartsOf("dupes", "notDuplicate"), text: t("dupes.keys.notDuplicates") },
    { keys: hintPartsOf("dupes", "moveOthers"), text: t("dupes.keys.moveOthers") },
    { keys: hintPartsOf("dupes", "keepAll"), text: t("dupes.keepAll") },
    {
      keys: [...hintPartsOf("dupes", "nextGroup"), ...hintPartsOf("dupes", "previousGroup")],
      text: t("review.keys.stepGroup"),
    },
    { keys: hintPartsOf("tabs", "edit.undo"), text: t("dupes.keys.undo") },
  ];
  return <KeyHints items={items} aria-label={t("dupes.keys.label")} />;
}

export interface PickedBarProps {
  group: DuplicateGroup;
}

/** From two copies picked: how many of the group and their size, and the answers on them; a button that cannot act stays, greyed, saying why (board 107). */
function PickedBar({ group }: PickedBarProps): JSX.Element | null {
  const picked = dupes.pickedCopies(group);
  const count = picked.length;
  if (count < 2) return null;
  const why = dupes.pickedAnswers(group, picked);
  const size = picked.reduce((sum, c) => sum + c.row.size, 0);
  return (
    <SelectionBar
      moreLabel={t("selection.more")}
      summary={t("dupes.pick.summary", { count, total: group.copies.length })}
      detail={formatSize(size)}
      aria-label={t("dupes.pick.label")}
    >
      <BarButton why={why.keep} onClick={() => void dupes.keepPicked()} label={t("dupes.pick.keep", { count })} />
      <BarButton why={why.only} onClick={dupes.keepOnlyPicked} label={t("dupes.pick.only", { count })} />
      <BarButton why={why.bin} icon="trash" onClick={dupes.binPicked} label={t("dupes.pick.bin", { count })} />
      {why.notDuplicates === null ? null : (
        <BarButton
          why={why.notDuplicates}
          onClick={() => void dupes.notDuplicatesPicked()}
          label={t("dupes.pick.notDuplicates")}
        />
      )}
      <Button size="sm" variant="primary" onClick={() => void dupes.clearPicks()}>
        {t("selection.clear")}
      </Button>
    </SelectionBar>
  );
}

export interface BarButtonProps {
  /** Why it cannot act; "" when it can. */
  why: dupes.PickedWhy;
  label: string;
  /** The bin's icon on the move. */
  icon?: "trash";
  onClick: () => void;
}

/** A button of the bar: greyed with its reason as its tooltip when it cannot act. */
function BarButton({ why, label, icon, onClick }: BarButtonProps): JSX.Element {
  return (
    <Button
      size="sm"
      {...(icon ? { icon } : {})}
      disabled={why !== ""}
      {...(why ? { reason: whyText(why) } : {})}
      onClick={onClick}
    >
      {label}
    </Button>
  );
}

/** A copy's own buttons: Keep (pressed while kept), To the bin, Not a duplicate (not for the same file), and Keep this one instead; on the copy marked to keep, To the bin and Not a duplicate are greyed. */
function CopyActions({ group, copy, kept }: CopyCardProps): JSX.Element {
  const marked = copy.id === kept;
  const binWhy = marked ? t("dupes.copy.markOther") : allowDelete() ? "" : t("dupes.copy.binOff");
  return (
    <>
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
        {...(binWhy ? { reason: binWhy } : {})}
        onClick={() => dupes.askBin(copy.id)}
      >
        {t("dupes.copy.bin")}
      </Button>
      {group.exact ? null : (
        <Button
          size="sm"
          variant="plain"
          disabled={marked}
          {...(marked ? { reason: t("dupes.copy.markOther") } : {})}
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
    </>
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
  const tagNames = g.tags.flatMap((id) => tagById(id) ?? []).map(shownTagName);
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
      <PropertyList items={items} moreLabel={t("metadata.showAll")} />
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
const named = (copies: readonly DuplicateCopy[]): string =>
  namesAndMore(
    copies.slice(0, NAMES_SHOWN).map((c) => c.row.name),
    copies.length,
  );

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

/** The question before the suggested copy is kept in every exact group shown (board 173): the totals, what stays, one undo. Nothing while it is not asked. */
export function BulkDialog(): JSX.Element | null {
  const plan = dupes.bulk.value;
  if (!plan) return null;
  const count = plan.copies;
  return (
    <Dialog
      title={t("dupes.bulk.title", { count: plan.groups })}
      cancel={t("dupes.ask.cancel")}
      confirm={t("dupes.bulk.confirm", { count })}
      onCancel={dupes.cancelBulk}
      onConfirm={() => void dupes.confirmBulk()}
    >
      <p>{t("dupes.bulk.body", { count, size: formatSize(plan.bytes) })}</p>
      {plan.left > 0 ? <p>{t("dupes.bulk.left", { count: plan.left })}</p> : null}
    </Dialog>
  );
}

/** The question before the copies picked go, with These to the bin or Keep only these; Cancel comes first. Nothing while it is not asked. */
export function PickedDialog(): JSX.Element | null {
  const group = dupes.current();
  const which = dupes.askingPicked.value;
  if (!group || which === "") return null;
  const picked = dupes.pickedCopies(group);
  const going = which === "bin" ? picked : dupes.onlyGoes(group, picked);
  const count = going.length;
  return (
    <Dialog
      title={which === "bin" ? t("dupes.ask.title", { count }) : t("dupes.only.title", { count: picked.length })}
      cancel={t("dupes.ask.cancel")}
      confirm={t("dupes.ask.confirm", { count })}
      onCancel={dupes.cancelPicked}
      onConfirm={() => void dupes.confirmPicked()}
    >
      <p class="delete__names">{named(going)}</p>
      {which === "bin" ? <BinBody group={group} count={count} /> : <OnlyBody group={group} picked={picked} />}
    </Dialog>
  );
}

export interface BinBodyProps {
  group: DuplicateGroup;
  count: number;
}

/** These to the bin: where their tags go, and that the files come back without them. */
function BinBody({ group, count }: BinBodyProps): JSX.Element {
  return <p>{t("dupes.pick.binBody", { count, name: dupes.keptCopy(group)?.row.name ?? "" })}</p>;
}

export interface OnlyBodyProps {
  group: DuplicateGroup;
  picked: readonly DuplicateCopy[];
}

/** Keep only these: where the tags go, the copy the mark moves to when the one marked is not picked, and the copies kept before, which stay (D5). */
function OnlyBody({ group, picked }: OnlyBodyProps): JSX.Element {
  const mark = group.copies.find((c) => c.id === dupes.onlyMark(group, picked));
  const before = dupes.keptCopy(group);
  const count = dupes.onlyGoes(group, picked).length;
  const name = mark?.row.name ?? "";
  const stay = group.copies.filter((c) => c.kept && !picked.includes(c));
  return (
    <>
      <p>
        {mark && before && mark.id !== before.id
          ? t("dupes.only.bodyInstead", { count, name, old: before.row.name })
          : t("dupes.only.body", { count, name })}
      </p>
      {stay.length > 0 ? <p>{t("dupes.only.stays", { count: stay.length, names: named(stay) })}</p> : null}
    </>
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
