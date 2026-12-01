// The tags the folder is filtered by, as chips in the toolbar (boards 24
// and 53): each with the cross that takes it out of the filter, and a menu
// that switches between "Confirmed or suggested" and "Confirmed only". A
// tag clicked in the sidebar starts with both; confirmed only reads as the
// tag's name alone. The only markup written here is layout.

import type { JSX } from "preact";
import { useRef } from "preact/hooks";
import { takesSuggested } from "../filter";
import { t } from "../i18n";
import * as s from "../state";
import * as tagging from "../tagging";
import { Chip, Menu, type MenuEntry } from "../ui";
import { Popover } from "./Popover";

type Takes = "both" | "confirmed";

export interface TagFilterChipProps {
  tag: number;
}

/** The menu's two choices, the one in use marked. */
const choices = (both: boolean): MenuEntry<Takes>[] => [
  { value: "both", label: t("tags.filter.both"), active: both },
  { value: "confirmed", label: t("tags.filter.confirmed"), active: !both },
];

/** One tag of the filter: its name, or "name, confirmed or suggested"; its menu, and its cross. */
function TagFilterChip({ tag }: TagFilterChipProps): JSX.Element {
  const name = tagging.tagById(tag)?.name ?? "";
  const both = takesSuggested(s.filter.value, tag);
  const box = useRef<HTMLSpanElement>(null);
  const open = (): void => {
    const r = box.current?.getBoundingClientRect();
    tagging.openFilterMenu(tag, r ? { x: r.left, y: r.bottom + 4 } : { x: 0, y: 0 });
  };
  return (
    <span ref={box}>
      <Chip
        variant="filter"
        {...(both ? { title: t("tags.filter.suggestedTitle", { name }) } : {})}
        onMenu={open}
        menuLabel={t("tags.filter.menu", { name })}
        menuOpen={tagging.filterMenu.value?.tag === tag}
        onRemove={() => s.toggleTagFilter(tag)}
        removeLabel={t("tags.filter.remove", { name })}
      >
        {both ? t("tags.filter.suggested", { name }) : name}
      </Chip>
    </span>
  );
}

/** The open menu of a tag chip, outside the search field so a press in it reaches no field: confirmed or suggested, or confirmed only. */
export function TagFilterMenu(): JSX.Element | null {
  const open = tagging.filterMenu.value;
  if (!open) return null;
  const both = takesSuggested(s.filter.value, open.tag);
  const pick = (takes: Takes): void => {
    tagging.closeFilterMenu();
    s.setTagSuggested(open.tag, takes === "both");
  };
  return (
    <Popover at={open.at} onClose={tagging.closeFilterMenu}>
      <Menu
        autoFocus
        aria-label={tagging.tagById(open.tag)?.name ?? ""}
        items={choices(both)}
        onSelect={pick}
        onClose={tagging.closeFilterMenu}
      />
    </Popover>
  );
}

/** The tags the folder is filtered by, in the order they were added. */
export function TagFilterChips(): JSX.Element | null {
  const tags = s.filter.value.tags;
  if (tags.length === 0) return null;
  return (
    <>
      {tags.map((id) => (
        <TagFilterChip key={id} tag={id} />
      ))}
    </>
  );
}
