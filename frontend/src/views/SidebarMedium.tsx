// The sidebar's Medium section (board 58, variant A): Photo, Art,
// AI-generated, Screenshot and, by the kind of file, Video (board 253) with
// how many files of the open folder are in each, the art tags one level in under Art. A click filters on a group or
// a tag, as a chip in the search field; Ctrl and a click adds a second one;
// a click on one chosen takes it out. With no medium in view yet, the
// groups stay at 0 under a short note. Shown, as the sites and batches
// are, while a library folder is open: only library files have tags. The
// heading folds, and the fold is kept. The groups come in the owner's
// order, set in Settings › Sidebar (board 123). Files dragged onto a medium take it
// as their medium, in place of what it was; Art, a group of several kinds,
// says to drop on one of them (board 104, tagdrop.ts). The only markup
// written here is layout.

import type { JSX } from "preact";
import { formatNumber, t } from "../i18n";
import * as rows from "../itemorder";
import * as medium from "../medium";
import type { MediumKey } from "../searchterms";
import { applies } from "../sources";
import * as filtering from "../filtering";
import * as tagdrop from "../tagdrop";
import { shownTagName } from "../shipped";
import * as tagging from "../tagging";
import { EmptyState, SidebarRow, useDrop, type DropProps, type IconName } from "../ui";
import { cx } from "../ui/cx";
import { SidebarSection } from "./SidebarHeading";

/** Each group's icon, as board 58 draws it. */
export const MEDIUM_ICONS: Readonly<Record<MediumKey, IconName>> = {
  photo: "camera",
  art: "brush",
  ai: "sparkle",
  screenshot: "image",
  video: "film",
};

export interface MediumRowProps {
  /** The value in the syntax: a group's key, or a tag's name. */
  value: string;
  label: string;
  count: number;
  icon?: IconName;
  level?: number;
  /** What a drag of files over it does: a medium takes them, a group of several kinds says to drop on one (board 104). */
  drop?: DropProps;
}

/** A group or a tag: a click filters on it, with Ctrl beside the media chosen; files dropped on it take it as their medium. */
function MediumRow({ value, label, count, icon, level = 0, drop }: MediumRowProps): JSX.Element {
  const dropping = useDrop<HTMLDivElement>(drop);
  return (
    <div
      ref={dropping.ref}
      {...dropping.attributes}
      {...dropping.handlers}
      class={cx("sidebar__medium", dropping.classes)}
    >
      <SidebarRow
        label={label}
        count={formatNumber(count)}
        level={level}
        pressed={medium.isChosen(filtering.filter.value, value)}
        title={t("medium.add.hint")}
        onClick={(event) => medium.pick(value, event.ctrlKey)}
        {...(icon ? { icon } : {})}
      />
    </div>
  );
}

/** A medium tag as a place that takes files, under the name the row shows. */
const placeOf = (tag: number, name: string): tagdrop.TagPlace => ({ key: `medium:${tag}`, tag, name, medium: true });

/** What a group's row does with a drag: its one medium takes the files; Art, a group of kinds, says to drop on one; a group with no tag yet, nothing; Video says it is for video files. */
function groupDrop(group: medium.MediumGroup, name: string): DropProps | undefined {
  if (group.key === "video") return tagdrop.groupDrop(name, "forVideo");
  if (group.key === "art") return group.tags.length > 0 ? tagdrop.groupDrop(name) : undefined;
  const only = group.tags[0];
  return only ? tagdrop.tagDrop(placeOf(only.tag, name)) : undefined;
}

export interface MediumGroupRowsProps {
  group: medium.MediumGroup;
}

/** A group, and under Art its tags one level in. */
function MediumGroupRows({ group }: MediumGroupRowsProps): JSX.Element {
  const tags = group.key === "art" ? group.tags : [];
  const name = medium.groupName(group.key);
  const drop = groupDrop(group, name);
  return (
    <>
      <MediumRow
        value={group.key}
        label={name}
        count={group.count}
        icon={MEDIUM_ICONS[group.key]}
        {...(drop ? { drop } : {})}
      />
      {tags.map((use) => {
        const tag = tagging.tagById(use.tag);
        if (!tag) return null;
        const label = shownTagName(tag);
        const at = tagdrop.tagDrop(placeOf(use.tag, label));
        return <MediumRow key={use.tag} value={tag.name} label={label} count={use.count} level={1} drop={at} />;
      })}
    </>
  );
}

/** The groups in the owner's order (Settings › Sidebar, board 123); the default Photo, Art, AI-generated, Screenshot, Video. */
export const groupsInOrder = (list: readonly medium.MediumGroup[]): medium.MediumGroup[] =>
  rows.rowsOf("medium", list, { key: (g) => g.key, name: (g) => medium.groupName(g.key) });

/** The Medium section: its heading, then the groups, and the note while no file in view has a medium; nothing outside the library. */
export function SidebarMedium(): JSX.Element | null {
  const list = medium.groups.value;
  if (!applies()) return null;
  return (
    <SidebarSection heading="medium" title={t("sidebar.medium")}>
      {groupsInOrder(list).map((group) => (
        <MediumGroupRows key={group.key} group={group} />
      ))}
      {medium.noneYet(list) ? (
        <EmptyState plain icon="image" title={t("medium.none.title")}>
          {t("medium.none.body")}
        </EmptyState>
      ) : null}
    </SidebarSection>
  );
}
