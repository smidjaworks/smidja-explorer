// "Tags in this view" at the foot of the sidebar (boards 53, 59 and 89):
// one flat list of the tags on the files the open folder shows, confirmed
// or suggested, each with its kind's icon and one count, the files a press
// shows; the kind and the split of the count are in its tooltip. The tags
// the owner chose come first, in the owner's order; an 8px gap, then the
// most used here up to 10 rows in all, from the kinds among the most used,
// unless the owner asked for only the chosen ones. The chosen tags are
// dragged among themselves (or Ctrl+Shift+Up and Down), the same order as
// Settings › Tags and Settings › Sidebar; the rest come by count or by name
// (board 123). Show all lists every tag
// here; the media are never listed, having their own section, Medium. A
// press shows only the files with the tag confirmed or suggested, a second
// press all again; a right click opens the tag's menu; files dragged onto
// a row get the tag (board 104, tagdrop.ts). Choose tags, what
// follows the chosen tags, Manage tags and Settings › Tags are in the
// section's menu. The only markup written here is layout.

import type { JSX } from "preact";
import { useRef, useState } from "preact/hooks";
import type { TagInView } from "../api";
import { isCut } from "../cut";
import { formatNumber, t } from "../i18n";
import { KIND_ICONS, kindOf } from "../kinds";
import * as s from "../state";
import * as filtering from "../filtering";
import { openTags } from "../tabs";
import * as show from "../tagdisplay";
import * as tagdrop from "../tagdrop";
import * as tagging from "../tagging";
import { Button, MenuButton, ReorderList, type MenuEntry, type Point, type ReorderItem, under } from "../ui";
import { ChooseTagsPopover, openKindSettings } from "./ChooseTags";
import { kindName } from "./kindText";
import { SidebarSection } from "./SidebarHeading";
import { isSectionCommand, runSectionCommand, sectionMenuItems, type SectionCommand } from "./SidebarSectionMenu";
import { onTagContextMenu } from "./TagMenu";
import { personPicture, WaitingCount } from "./PersonFace";
import * as pf from "../personfaces";

/** A tag's tooltip: its kind, then the files here with it confirmed and those where it is only suggested. */
export const tipOf = (use: TagInView): string =>
  t("sidebar.tags.tip", {
    kind: kindName(use.kind),
    confirmed: t("sidebar.tags.tip.confirmed", { count: use.count }),
    suggested: t("sidebar.tags.tip.suggested", { count: use.suggested }),
  });

/** Gives the row its tooltip, with the whole name first while the name is cut short. */
function titleRow(row: HTMLElement, name: string, tip: string): void {
  const button = row.querySelector("button");
  const label = row.querySelector<HTMLElement>(".ap-reorder__press .ap-row__label");
  if (button && label) button.title = isCut(label) ? t("sidebar.tags.tipCut", { name, tip }) : tip;
}

/** The pointer came onto a row of a list of `rows`: its tooltip, the whole name first when it is cut short. */
function retitle(event: PointerEvent, rows: readonly TagInView[]): void {
  const row = event.target instanceof Element ? event.target.closest<HTMLElement>("[data-reorder-index]") : null;
  const use = row ? rows[Number(row.dataset["reorderIndex"])] : undefined;
  const known = use ? tagging.tagById(use.tag) : undefined;
  if (row && use && known) titleRow(row, known.name, tipOf(use));
}

/** The tag of a row as a place that takes files (board 104): a tag only suggested here is confirmed by a drop. */
const placeOf = (use: TagInView, name: string): tagdrop.TagPlace => ({
  key: `view:${use.tag}`,
  tag: use.tag,
  name,
  medium: false,
  suggested: use.count === 0,
});

/** A person recognised by face (board 146, section 6): one of its faces in place of the kind's icon, and what waits for it in Review as the row's own press. */
function faceOf(tag: number): Pick<ReorderItem<number>, "face" | "end"> {
  const face = pf.faceOf.value.get(tag);
  const waits = pf.waitingFor(tag);
  return {
    ...(face ? { face: personPicture(face) } : {}),
    ...(waits > 0 ? { end: <WaitingCount tag={tag} count={waits} /> } : {}),
  };
}

/** One tag as a row: its kind's icon, its name and the files a press shows, pressed while it filters; files dropped on it get it. */
function itemOf(use: TagInView): ReorderItem<number> | [] {
  const known = tagging.tagById(use.tag);
  if (!known) return [];
  return {
    key: use.tag,
    label: known.name,
    icon: KIND_ICONS[kindOf(use.kind)],
    ...faceOf(use.tag),
    count: formatNumber(show.filesOf(use)),
    pressed: filtering.filter.value.tags.includes(use.tag),
    title: tipOf(use),
    drop: tagdrop.tagDrop(placeOf(use, known.name)),
  };
}

export interface TagRowsProps {
  rows: readonly TagInView[];
  label: string;
  /** A drag or Ctrl+Shift+Up and Down: the owner's tags move among themselves (board 123); the most used are not moved. */
  onMove?: (tag: number, to: number) => void;
}

/** Tags as rows: a press filters on one or takes it off, a right click opens its menu. */
function TagRows({ rows, label, onMove }: TagRowsProps): JSX.Element | null {
  const known = rows.filter((u) => tagging.tagById(u.tag) !== undefined);
  if (known.length === 0) return null;
  return (
    <div onPointerOver={(e) => retitle(e, known)}>
      <ReorderList
        aria-label={label}
        items={known.flatMap(itemOf)}
        onPress={(tag) => filtering.toggleTagFilter(tag, true)}
        onContextMenu={(tag, e) => onTagContextMenu(tag)(e)}
        {...(onMove ? { onMove } : {})}
      />
    </div>
  );
}

/** What the section's menu does. */
type TagsCommand = "choose" | show.Fill | "manage" | "kinds";

/** Choose tags; what follows the chosen tags, the one in force marked; Manage tags; Tags in Settings; then every heading's menu (board 103). */
const sectionItems = (fill: show.Fill): MenuEntry<TagsCommand | SectionCommand>[] => [
  { value: "choose", label: t("sidebar.tags.choose") },
  "-",
  { value: "top", label: t("sidebar.tags.fill.top", { count: show.MOST_USED }), checked: fill === "top" },
  { value: "none", label: t("sidebar.tags.fill.none"), checked: fill === "none" },
  "-",
  { value: "manage", label: t("tags.manage") },
  { value: "kinds", label: t("sidebar.tags.settings") },
  "-",
  ...sectionMenuItems("tags"),
];

export interface SectionMenuProps {
  onChoose: () => void;
}

/** The small menu at the section's heading. */
function SectionMenu({ onChoose }: SectionMenuProps): JSX.Element {
  const pick = (command: TagsCommand | SectionCommand): void => {
    if (isSectionCommand(command)) runSectionCommand("tags", command);
    else if (command === "choose") onChoose();
    else if (command === "manage") openTags();
    else if (command === "kinds") openKindSettings(null);
    else void show.setFill(command);
  };
  return (
    <MenuButton
      icon="chevron-down"
      iconOnly
      variant="plain"
      size="xs"
      align="end"
      aria-label={t("sidebar.tags.menu")}
      items={sectionItems(show.fill())}
      onSelect={pick}
    />
  );
}

export interface InViewListProps {
  layout: show.InViewLayout;
  all: boolean;
  onAll: (all: boolean) => void;
}

/** The chosen tags here, an 8px gap, the rest; "None of your tags" when only they are asked for and none is here; Show all or Show fewer. */
function InViewList({ layout, all, onAll }: InViewListProps): JSX.Element {
  const noneOfMine = !all && layout.chosen.length === 0 && layout.rest.length === 0 && layout.total > 0;
  return (
    <div class="sidebar__tags" role="group" aria-label={t("sidebar.tagsInView")}>
      <TagRows
        rows={layout.chosen}
        label={t("sidebar.tags.mine")}
        onMove={(tag, to) =>
          void show.movePinnedAmong(
            layout.chosen.map((u) => u.tag),
            tag,
            to,
          )
        }
      />
      {layout.chosen.length > 0 && layout.rest.length > 0 ? <div class="sidebar__tagsgap" /> : null}
      <TagRows rows={layout.rest} label={t("sidebar.tags.rest")} />
      {noneOfMine ? <span class="hint sidebar__tagsnone">{t("sidebar.tags.noneOfMine")}</span> : null}
      {layout.more || all ? (
        <span class="sidebar__more">
          <Button size="xs" variant="plain" onClick={() => onAll(!all)}>
            {all ? t("sidebar.tags.fewer") : t("sidebar.tags.all", { count: formatNumber(layout.total) })}
          </Button>
        </span>
      ) : null}
    </div>
  );
}

/** The section's count: every tag here, whatever the list shows of them; none while there is none. */
const countOf = (layout: show.InViewLayout): string | undefined =>
  layout.total === 0 ? undefined : formatNumber(layout.total);

export interface InViewSectionProps {
  list: readonly TagInView[];
}

/** The section with its count, its menu and the list; a folder opened afresh folds Show all back. */
function InViewSection({ list }: InViewSectionProps): JSX.Element {
  const [all, setAll] = useState(false);
  const [chosen, setChosen] = useState<Point | null>(null);
  const anchor = useRef<HTMLSpanElement>(null);
  const layout = show.inViewLayout(
    list,
    show.choices(all, (id) => tagging.tagById(id)?.name ?? ""),
  );
  const title = t(s.searched.value.search.active ? "search.tagsInResults" : "sidebar.tagsInView");
  const end = (
    <span ref={anchor}>
      <SectionMenu onChoose={() => setChosen(under(anchor.current))} />
    </span>
  );
  return (
    <>
      <SidebarSection heading="tags" title={title} count={countOf(layout)} end={end}>
        <InViewList layout={layout} all={all} onAll={setAll} />
      </SidebarSection>
      {chosen ? <ChooseTagsPopover at={chosen} onClose={() => setChosen(null)} /> : null}
    </>
  );
}

/** The tags of the files the open folder shows; nothing while the library has no tag. While a search is shown, the tags of its results (board 37). */
export function TagsInView(): JSX.Element | null {
  const list = tagging.inView.value;
  if (list.length === 0 && tagging.vocabulary.value.length === 0) return null;
  return <InViewSection key={s.location.value?.dir.id} list={list} />;
}
