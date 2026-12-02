// "Tags in this view" at the foot of the sidebar (boards 32, 37, 53 and 59):
// every tag on the files the open folder shows, confirmed or suggested,
// with two counts under a small header. The tags pinned in Settings › Tags
// of the kinds set to All come first, with the pin icon; then each kind
// the setting lists, in the kind order, under its level 3 heading (board
// 65) with a small menu (Choose tags, its row in Settings › Tags): a kind
// set to All with its other tags, one set to Pinned only with its pinned
// tags alone. The kinds set to Off are named on one folded line, which
// shows them for now (ADR 0054: one choice per kind). Each kind shows its
// first 8, then "and N more" unfolds the rest. A click
// shows only the files with the tag confirmed or suggested, a second click
// all again; a right click opens the tag's menu. "Choose tags" and "Manage
// tags" end it. The two counts are as wide as their numbers, under an icon
// each, so the name has the rest of the row; a name still cut short shows
// in full as a tooltip. The only markup written here is layout.

import type { JSX, RefObject } from "preact";
import { useRef, useState } from "preact/hooks";
import type { TagInView, TagKind } from "../api";
import { titleWhenCut } from "../cut";
import { formatList, formatNumber, t } from "../i18n";
import * as s from "../state";
import { openTags } from "../tabs";
import * as show from "../tagdisplay";
import * as tagging from "../tagging";
import {
  Button,
  Heading,
  Icon,
  ListRow,
  MenuButton,
  SidebarRow,
  type IconName,
  type ListCell,
  type MenuEntry,
  type Point,
} from "../ui";
import { ChooseTagsPopover, openKindSettings, under } from "./ChooseTags";
import { kindName } from "./kindText";
import { SidebarSection } from "./SidebarHeading";
import { onTagContextMenu } from "./TagMenu";

/** Tag, files and suggested: every row takes the table's columns, whose counts are as wide as their content. */
const COLUMNS = "subgrid";

/** A count, blank at 0; the suggested one in the lighter style. */
const countCell = (n: number, light: boolean): ListCell => ({
  text: n === 0 ? "" : <span class={light ? "sidebar__sugg" : "sidebar__conf"}>{formatNumber(n)}</span>,
  mono: true,
});

export interface InViewRowProps {
  use: TagInView;
  /** Pinned in Settings › Tags: the pin icon before the name. */
  pinned?: boolean;
}

/** One tag: a click filters on it confirmed or suggested, or takes it off; a right click opens its menu. */
function InViewRow({ use, pinned = false }: InViewRowProps): JSX.Element | null {
  const known = tagging.tagById(use.tag);
  if (!known) return null;
  const chosen = s.filter.value.tags.includes(use.tag);
  const name = (
    <button
      type="button"
      class="sidebar__tagpress ap-ring"
      aria-pressed={chosen}
      onPointerEnter={(e) => titleWhenCut(e.currentTarget, known.name)}
    >
      {pinned ? <Icon name="pin" size={12} label={t("sidebar.tags.pinned")} /> : null}
      {known.name}
    </button>
  );
  return (
    <div
      role="none"
      class="sidebar__tagrow"
      onClick={() => s.toggleTagFilter(use.tag, true)}
      onContextMenu={onTagContextMenu(use.tag)}
    >
      <ListRow
        columns={COLUMNS}
        cells={[{ text: name }, countCell(use.count, false), countCell(use.suggested, true)]}
        selected={chosen}
      />
    </div>
  );
}

/** What a kind's menu and the hidden line's menu do. */
type KindCommand = "choose" | TagKind;

/** Choose tags, then the kinds' rows in Settings › Tags. */
const kindMenu = (kinds: readonly TagKind[]): MenuEntry<KindCommand>[] => [
  { value: "choose", label: t("sidebar.tags.choose") },
  "-",
  ...kinds.map((kind): MenuEntry<KindCommand> => ({
    value: kind,
    label: t("sidebar.tags.inSettings", { kind: kindName(kind) }),
  })),
];

export interface KindMenuProps {
  kinds: readonly TagKind[];
  label: string;
  onChoose: () => void;
}

/** The small menu at a kind's header: Choose tags, or the kind's row in Settings › Tags. */
function KindMenu({ kinds, label, onChoose }: KindMenuProps): JSX.Element {
  const pick = (command: KindCommand): void => (command === "choose" ? onChoose() : openKindSettings(command));
  return (
    <MenuButton
      icon="chevron-down"
      iconOnly
      variant="plain"
      size="xs"
      align="end"
      aria-label={label}
      items={kindMenu(kinds)}
      onSelect={pick}
    />
  );
}

export interface InViewKindProps {
  kind: TagKind;
  tags: readonly TagInView[];
  /** The kind lists only its pinned tags, each with the pin icon. */
  pinnedOnly: boolean;
  onChoose: () => void;
}

/** The tags of one kind under its heading, which does not fold: the first 8, then "and N more", which unfolds the rest. */
function InViewKind({ kind, tags, pinnedOnly, onChoose }: InViewKindProps): JSX.Element {
  const [all, setAll] = useState(false);
  const shown = all ? tags : tags.slice(0, tagging.IN_VIEW_FIRST);
  const more = tags.length - shown.length;
  const name = kindName(kind);
  return (
    <>
      <Heading
        level={3}
        title={name}
        count={formatNumber(tags.length)}
        end={<KindMenu kinds={[kind]} label={t("sidebar.tags.kindMenu", { kind: name })} onChoose={onChoose} />}
      />
      {shown.map((use) => (
        <InViewRow key={use.tag} use={use} pinned={pinnedOnly} />
      ))}
      {more > 0 ? (
        <span class="sidebar__more">
          <Button size="xs" variant="plain" onClick={() => setAll(true)}>
            {t("sidebar.tags.more", { count: formatNumber(more) })}
          </Button>
        </span>
      ) : null}
    </>
  );
}

export interface HiddenLineProps {
  kinds: readonly TagKind[];
  onChoose: () => void;
}

/** The kinds left out here, named on one folded line: opened, their tags show for now. */
function HiddenLine({ kinds, onChoose }: HiddenLineProps): JSX.Element {
  const open = show.hiddenShown.value;
  return (
    <Heading
      level={3}
      title={t("sidebar.tags.hidden", { kinds: formatList(kinds.map(kindName)) })}
      open={open}
      onToggle={(next) => (show.hiddenShown.value = next)}
      toggleLabel={t(open ? "sidebar.tags.hidden.hide" : "sidebar.tags.hidden.show")}
      end={<KindMenu kinds={kinds} label={t("sidebar.tags.hidden.menu")} onChoose={onChoose} />}
    />
  );
}

/** A count's column header: its icon, named by the label and with the label as its tooltip. */
const headCell = (icon: IconName, label: string): ListCell => ({
  text: (
    <span class="sidebar__counthead" title={label}>
      <Icon name={icon} label={label} />
    </span>
  ),
});

export interface InViewTableProps {
  list: readonly TagInView[];
  title: string;
  onChoose: () => void;
}

/** The header, the pinned tags, the kinds and the line of the kinds set to Off; a folder opened afresh folds every kind back to its first 8. */
function InViewTable({ list, title, onChoose }: InViewTableProps): JSX.Element | null {
  if (list.length === 0) return null;
  const layout = show.inViewLayout(list, show.display(), show.pinned(), show.hiddenShown.value);
  const head: ListCell[] = [
    { text: t("sidebar.tags.head.tag") },
    headCell("images", t("sidebar.tags.head.files")),
    headCell("sparkle", t("sidebar.tags.head.suggested")),
  ];
  return (
    <div class="sidebar__tags" role="table" aria-label={title} key={s.location.value?.dir.id}>
      <ListRow header columns={COLUMNS} cells={head} />
      {layout.pinned.map((use) => (
        <InViewRow key={use.tag} use={use} pinned />
      ))}
      {layout.groups.map((g) => (
        <InViewKind key={g.kind} kind={g.kind} tags={g.tags} pinnedOnly={g.pinnedOnly} onChoose={onChoose} />
      ))}
      {layout.hidden.length > 0 ? <HiddenLine kinds={layout.hidden} onChoose={onChoose} /> : null}
    </div>
  );
}

export interface TagsFootProps {
  /** Where the popover of "Choose tags" is open; null while closed. */
  chosen: Point | null;
  onChoose: (at: Point | null) => void;
  /** The row of "Choose tags", which the popover opens under. */
  anchor: RefObject<HTMLDivElement | null>;
}

/** "Choose tags" and "Manage tags" at the foot, the popover opening under the first. */
function TagsFoot({ chosen, onChoose, anchor }: TagsFootProps): JSX.Element {
  return (
    <>
      <div ref={anchor}>
        <SidebarRow icon="tag" label={t("sidebar.tags.choose")} onClick={() => onChoose(under(anchor.current))} />
      </div>
      <SidebarRow icon="tag" label={t("tags.manage")} onClick={() => openTags()} />
      {chosen ? <ChooseTagsPopover at={chosen} onClose={() => onChoose(null)} /> : null}
    </>
  );
}

/** The tags of the files the open folder shows, "Choose tags" and "Manage tags" at the foot; nothing while the library has no tag. While a search is shown, the tags of its results (board 37). */
export function TagsInView(): JSX.Element | null {
  const [chosen, setChosen] = useState<Point | null>(null);
  const anchor = useRef<HTMLDivElement>(null);
  const list = tagging.inView.value;
  if (list.length === 0 && tagging.vocabulary.value.length === 0) return null;
  const title = t(s.searched.value.search.active ? "search.tagsInResults" : "sidebar.tagsInView");
  const choose = (): void => setChosen(under(anchor.current));
  return (
    <SidebarSection heading="tags" title={title}>
      <InViewTable list={list} title={title} onChoose={choose} />
      <TagsFoot chosen={chosen} onChoose={setChosen} anchor={anchor} />
    </SidebarSection>
  );
}
