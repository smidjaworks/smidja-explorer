// The tags the folder is filtered by, as chips in the toolbar (boards 24
// and 53): each with the cross that takes it out of the filter, and a menu
// that switches between "Confirmed or suggested" and "Confirmed only". A
// tag clicked in the sidebar starts with both; confirmed only reads as the
// tag's name alone. The only markup written here is layout.

import type { JSX } from "preact";
import { useRef } from "preact/hooks";
import { takesSuggested } from "../filter";
import { t } from "../i18n";
import * as filtering from "../filtering";
import * as tagging from "../tagging";
import { Chip, type MenuEntry, under } from "../ui";
import { MenuAt } from "./MenuAt";
import { tipOf } from "../tagcontext";

type Takes = "both" | "confirmed";

export interface TagFilterChipProps {
  tag: number;
}

/** The menu's two choices, the one in use marked. */
const choices = (both: boolean): MenuEntry<Takes>[] => [
  { value: "both", label: t("tags.filter.both"), checked: both },
  { value: "confirmed", label: t("tags.filter.confirmed"), checked: !both },
];

/** One tag of the filter: its name, or "name, confirmed or suggested"; its menu, and its cross. */
function TagFilterChip({ tag }: TagFilterChipProps): JSX.Element {
  const name = tagging.tagById(tag)?.name ?? "";
  const both = takesSuggested(filtering.filter.value, tag);
  const box = useRef<HTMLSpanElement>(null);
  const open = (): void => {
    tagging.openFilterMenu({ tag }, under(box.current));
  };
  return (
    <span ref={box}>
      <Chip
        variant="filter"
        {...(both ? { title: t("tags.filter.suggestedTitle", { name }) } : tipOf(tag))}
        onMenu={open}
        menuLabel={t("tags.filter.menu", { name })}
        menuOpen={tagging.filterMenu.value?.tag === tag}
        onRemove={() => filtering.toggleTagFilter(tag)}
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
  const both = takesSuggested(filtering.filter.value, open.tag);
  const pick = (takes: Takes): void => {
    filtering.setTagSuggested(open.tag, takes === "both");
  };
  return (
    <MenuAt
      at={open.at}
      label={tagging.tagById(open.tag)?.name ?? ""}
      items={choices(both)}
      onSelect={pick}
      onClose={tagging.closeFilterMenu}
    />
  );
}

/** The tags the folder is filtered by, in the order they were added. */
export function TagFilterChips(): JSX.Element | null {
  const tags = filtering.filter.value.tags;
  if (tags.length === 0) return null;
  return (
    <>
      {tags.map((id) => (
        <TagFilterChip key={id} tag={id} />
      ))}
    </>
  );
}
