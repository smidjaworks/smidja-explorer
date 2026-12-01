// The sidebar's Medium section (board 58, variant A): Photo, Art,
// AI-generated and Screenshot with how many files of the open folder are in
// each, the art tags one level in under Art. A click filters on a group or
// a tag, as a chip in the search field; Ctrl and a click adds a second one;
// a click on one chosen takes it out. With no medium in view yet, the
// groups stay at 0 under a short note. Shown, as the sites and batches
// are, while a library folder is open: only library files have tags. The
// heading folds, and the fold is kept. The only markup written here is
// layout.

import type { JSX } from "preact";
import * as folds from "../folds";
import { formatNumber, t } from "../i18n";
import * as medium from "../medium";
import type { MediumKey } from "../searchterms";
import { applies } from "../sources";
import * as s from "../state";
import * as tagging from "../tagging";
import { EmptyState, SidebarRow, type IconName } from "../ui";
import { SidebarHeading } from "./SidebarHeading";

/** Each group's icon, as board 58 draws it. */
const ICONS: Readonly<Record<MediumKey, IconName>> = {
  photo: "camera",
  art: "brush",
  ai: "sparkle",
  screenshot: "image",
};

export interface MediumRowProps {
  /** The value in the syntax: a group's key, or a tag's name. */
  value: string;
  label: string;
  count: number;
  icon?: IconName;
  level?: number;
}

/** A group or a tag: a click filters on it, with Ctrl beside the media chosen. */
function MediumRow({ value, label, count, icon, level = 0 }: MediumRowProps): JSX.Element {
  return (
    <SidebarRow
      label={label}
      count={formatNumber(count)}
      level={level}
      current={medium.isChosen(s.filter.value, value)}
      title={t("medium.add.hint")}
      onClick={(event) => medium.pick(value, event.ctrlKey)}
      {...(icon ? { icon } : {})}
    />
  );
}

export interface MediumGroupRowsProps {
  group: medium.MediumGroup;
}

/** A group, and under Art its tags one level in. */
function MediumGroupRows({ group }: MediumGroupRowsProps): JSX.Element {
  const tags = group.key === "art" ? group.tags : [];
  return (
    <>
      <MediumRow value={group.key} label={medium.groupName(group.key)} count={group.count} icon={ICONS[group.key]} />
      {tags.map((use) => {
        const name = tagging.tagById(use.tag)?.name;
        return name ? <MediumRow key={use.tag} value={name} label={name} count={use.count} level={1} /> : null;
      })}
    </>
  );
}

/** The Medium section: its heading, then the groups, and the note while no file in view has a medium; nothing outside the library. */
export function SidebarMedium(): JSX.Element | null {
  const list = medium.groups.value;
  if (!applies()) return null;
  return (
    <section class="sidebar__group" aria-label={t("sidebar.medium")}>
      <SidebarHeading heading="medium" title={t("sidebar.medium")} />
      {folds.isFolded("medium") ? null : (
        <>
          {list.map((group) => (
            <MediumGroupRows key={group.key} group={group} />
          ))}
          {medium.noneYet(list) ? (
            <EmptyState plain icon="image" title={t("medium.none.title")}>
              {t("medium.none.body")}
            </EmptyState>
          ) : null}
        </>
      )}
    </section>
  );
}
