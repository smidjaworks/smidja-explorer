// Settings › Sidebar's "Inside the sections" (board 123): one Disclosure
// per section, folded at first, the order now as its summary; inside, the
// choice of a rule where the section offers more than one, the rows as a
// ReorderList (a drag or Ctrl+Shift+Up and Down, the same order as a drag
// in the sidebar), and Default order once the order is not the default.
// The only markup written here is layout.

import type { JSX } from "preact";
import type { DirNode } from "../api";
import * as coll from "../collections";
import { formatNumber, t } from "../i18n";
import * as rows from "../itemorder";
import * as medium from "../medium";
import * as pins from "../pins";
import * as views from "../savedviews";
import * as order from "../sidebarorder";
import * as src from "../sources";
import { Button, Disclosure, Heading, ReorderList, SegmentedControl, type ReorderItem } from "../ui";
import { ShownFirst } from "./ChooseTags";
import { libraryRoots, pcRoots } from "./Sidebar";
import { groupsInOrder, MEDIUM_ICONS } from "./SidebarMedium";
import { sectionName } from "./SidebarSectionMenu";
import { PICTURE_LOOK, pictureName, pictureOrder } from "./SidebarPictures";
import { WORK_LOOK, workName, workOrder } from "./SidebarWork";
import { sitesInOrder } from "./Sources";

/** A rule's choice: the sorts offered, the one in force. */
export interface RowsChoice {
  list: rows.List;
  /** The words of each sort; By name, By count and Your order unless given. */
  words?: (sort: rows.Sort) => string;
}

export interface RowsBodyProps<K extends string | number> {
  /** The section's name, which names its list. */
  name: string;
  items: readonly ReorderItem<K>[];
  onMove: (key: K, to: number) => void;
  /** In mute while there is no row. */
  empty: string;
  /** The choice of a rule, for a list kept here. */
  choice?: RowsChoice;
  /** A line in mute under the rows, such as Favourites stays first. */
  note?: string;
  /** Default order, shown while the order is not the default. */
  onReset?: () => void;
}

/** The words of a sort in the choice. */
const sortWord = (sort: rows.Sort): string => t(`settings.rows.sort.${sort}`);

export interface ChoiceProps {
  name: string;
  choice: RowsChoice;
}

/** The rules a list offers, Your order once the owner has one; nothing while only one is offered. */
function Choice({ name, choice }: ChoiceProps): JSX.Element | null {
  const offered = rows.choices(choice.list);
  if (offered.length === 0) return null;
  const words = choice.words ?? sortWord;
  return (
    <SegmentedControl<rows.Sort>
      aria-label={t("settings.rows.choice", { section: name })}
      options={offered.map((value) => ({ value, label: words(value) }))}
      value={rows.sortIn(choice.list)}
      onChange={(sort) => void rows.setSort(choice.list, sort)}
    />
  );
}

/** A line in mute over the rows: the rule in force before the owner has an order of their own. */
function ruleLine(choice: RowsChoice | undefined, count: number): string | null {
  if (count < 2 || !choice || rows.choices(choice.list).length > 0) return null;
  const sort = rows.sortIn(choice.list);
  return sort === "own" ? null : t("settings.rows.rule", { rule: sortWord(sort) });
}

/** One section's rows: the choice, the rows in order, a line in mute, and Default order. */
export function RowsBody<K extends string | number>(props: RowsBodyProps<K>): JSX.Element {
  const { name, items, onMove, empty, choice, note, onReset } = props;
  const rule = ruleLine(choice, items.length);
  return (
    <div class="settings__rows">
      {choice ? <Choice name={name} choice={choice} /> : null}
      {rule !== null ? <span class="hint">{rule}</span> : null}
      <ReorderList
        aria-label={t("settings.rows.label", { section: name })}
        items={items}
        onMove={onMove}
        empty={empty}
        {...(items.length > 1 ? { moveHint: t("settings.parts.move") } : {})}
      />
      {items.length === 1 ? <span class="hint">{t("settings.rows.one")}</span> : null}
      {note !== undefined && items.length > 0 ? <span class="hint">{note}</span> : null}
      {onReset ? (
        <span>
          <Button size="sm" variant="plain" onClick={onReset}>
            {t("settings.rows.reset")}
          </Button>
        </span>
      ) : null}
    </div>
  );
}

/** Default order for a list kept here, while it is not the default. */
const resetOf = (list: rows.List): { onReset?: () => void } =>
  rows.isDefault(list) ? {} : { onReset: () => void rows.reset(list) };

/** A list kept here, moved by its keys in the order shown. */
const moveIn =
  (list: rows.List, keys: readonly string[]) =>
  (key: string, to: number): void =>
    void rows.moveTo(list, keys, keys, key, to);

/** The pins, in their order. */
function PinRows(): JSX.Element {
  const list = pins.list.value;
  const items = list.map((p): ReorderItem<number> => ({
    key: p.id,
    label: pins.labelOf(p),
    icon: pins.iconOf(p),
    title: p.path,
  }));
  const onMove = (id: number, to: number): void => {
    const pin = list.find((p) => p.id === id);
    if (pin) void pins.moveTo(pin, to);
  };
  return <RowsBody name={sectionName("pins")} items={items} onMove={onMove} empty={t("settings.rows.empty.pins")} />;
}

/** The owner's collections, Favourites first and not among them. */
function CollectionRows(): JSX.Element {
  const own = coll.list.value.filter((c) => !coll.isFavourites(c));
  const items = own.map((c): ReorderItem<number> => ({ key: c.id, label: c.name, icon: "images" }));
  return (
    <RowsBody
      name={sectionName("collections")}
      items={items}
      onMove={(id, to) => void coll.moveTo(id, to)}
      empty={t("settings.rows.empty.collections")}
      note={t("settings.rows.collections.note")}
    />
  );
}

/** The saved views, in their order. */
function ViewRows(): JSX.Element {
  const items = views.list.value.map((v): ReorderItem<number> => ({ key: v.id, label: v.name, icon: "search" }));
  return (
    <RowsBody
      name={sectionName("views")}
      items={items}
      onMove={(id, to) => void views.moveTo(id, to)}
      empty={t("settings.rows.empty.views")}
    />
  );
}

/** To sort out's rows, every one whether it has a count now or not. */
function WorkRows(): JSX.Element {
  const keys = workOrder();
  const items = keys.map((k): ReorderItem<string> => ({ key: k, label: workName(k), icon: WORK_LOOK[k].icon }));
  return (
    <RowsBody name={sectionName("work")} items={items} onMove={moveIn("work", keys)} empty="" {...resetOf("work")} />
  );
}

/** In the pictures' two rows, every one whether it is in use now or not. */
function PictureRows(): JSX.Element {
  const keys = pictureOrder();
  const items = keys.map((k): ReorderItem<string> => ({ key: k, label: pictureName(k), icon: PICTURE_LOOK[k].icon }));
  return (
    <RowsBody
      name={sectionName("pictures")}
      items={items}
      onMove={moveIn("pictures", keys)}
      empty=""
      {...resetOf("pictures")}
    />
  );
}

/** A folder at the top of a tree as a row: its name, its path in the tooltip. */
const folderItem = (d: DirNode): ReorderItem<string> => ({ key: d.path, label: d.name, icon: "folder", title: d.path });

/** The library folders: by name or in the owner's order. */
function LibraryRows(): JSX.Element {
  const roots = libraryRoots();
  return (
    <RowsBody
      name={sectionName("library")}
      items={roots.map(folderItem)}
      onMove={moveIn(
        "library",
        roots.map((d) => d.path),
      )}
      empty={t("settings.rows.empty.library")}
      choice={{ list: "library" }}
      {...resetOf("library")}
    />
  );
}

/** The four groups of Medium. */
function MediumRows(): JSX.Element {
  const groups = groupsInOrder(medium.groups.value);
  const items = groups.map((g): ReorderItem<string> => ({
    key: g.key,
    label: medium.groupName(g.key),
    icon: MEDIUM_ICONS[g.key],
  }));
  return (
    <RowsBody
      name={sectionName("medium")}
      items={items}
      onMove={moveIn(
        "medium",
        groups.map((g) => g.key),
      )}
      empty=""
      {...resetOf("medium")}
    />
  );
}

/** The sites known: by count, by name or in the owner's order; Not known last. */
function SiteRows(): JSX.Element {
  const known = sitesInOrder(src.sites.value);
  const items = known.map((k): ReorderItem<string> => ({
    key: k.site,
    label: src.siteName(k),
    icon: "cloud",
    count: formatNumber(k.files),
  }));
  return (
    <RowsBody
      name={sectionName("sites")}
      items={items}
      onMove={moveIn(
        "sites",
        known.map((k) => k.site),
      )}
      empty={t("settings.rows.empty.sites")}
      choice={{ list: "sites" }}
      note={t("settings.rows.sites.note")}
      {...resetOf("sites")}
    />
  );
}

/** The batches are not ordered: newest first. */
const BatchRows = (): JSX.Element => <span class="hint">{t("settings.rows.batches")}</span>;

/** Extensions are not ordered: the tab first, then each extension's tab place by name (board 223). */
const ExtensionRows = (): JSX.Element => <span class="hint">{t("settings.rows.extensions")}</span>;

/** The standard folders and the drives. */
function PcRows(): JSX.Element {
  const roots = pcRoots();
  return (
    <RowsBody
      name={sectionName("pc")}
      items={roots.map(folderItem)}
      onMove={moveIn(
        "pc",
        roots.map((d) => d.path),
      )}
      empty=""
      {...resetOf("pc")}
    />
  );
}

/** The words of how the most used tags follow yours. */
const restWord = (sort: rows.Sort): string =>
  sort === "name" ? t("settings.rows.tags.name") : t("settings.rows.tags.count");

/** Your tags first, the same list as Settings › Tags; then how the most used here are ordered. */
function TagRows(): JSX.Element {
  return (
    <div class="settings__rows">
      <span class="hint">{t("settings.rows.tags.lead")}</span>
      <ShownFirst empty={t("settings.rows.empty.tags")} />
      <Choice name={sectionName("tags")} choice={{ list: "tags", words: restWord }} />
    </div>
  );
}

/** Each section's rows, by its name. */
const SECTION_ROWS: Readonly<Record<order.Section, () => JSX.Element>> = {
  pins: PinRows,
  collections: CollectionRows,
  views: ViewRows,
  work: WorkRows,
  pictures: PictureRows,
  extensions: ExtensionRows,
  library: LibraryRows,
  medium: MediumRows,
  sites: SiteRows,
  batches: BatchRows,
  pc: PcRows,
  tags: TagRows,
};

/** The order now, as a section's folded Disclosure says it. */
export function summaryOf(section: order.Section): string {
  if (section === "collections") return t("settings.rows.summary.collections");
  if (section === "batches") return t("settings.rows.summary.batches");
  if (section === "extensions") return t("settings.rows.summary.extensions");
  if (section === "tags") {
    return rows.sortIn("tags") === "name" ? t("settings.rows.summary.tagsByName") : t("settings.rows.summary.tags");
  }
  if (section === "library" || section === "sites") return sortWord(rows.sortIn(section));
  return sortWord("own");
}

/** Inside the sections: one Disclosure per section, in the sections' order, folded at first. */
export function SidebarRowsSettings(): JSX.Element {
  return (
    <div class="settings__block">
      <Heading title={t("settings.rows.title")}>{t("settings.rows.lead")}</Heading>
      {order.order().map((key) => {
        const Body = SECTION_ROWS[key];
        return (
          <Disclosure key={key} title={sectionName(key)} summary={summaryOf(key)}>
            <Body />
          </Disclosure>
        );
      })}
    </div>
  );
}
