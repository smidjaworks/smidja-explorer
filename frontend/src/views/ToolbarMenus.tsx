// The toolbar's menus of the choices set once and left (board 168): which
// files the search and the view look through, at the search field's end;
// Filter, the kind of file; View options, the date groups and the two
// switches of the sequences; and More, New folder and Import a folder. They
// keep the toolbar on one line.

import * as groups from "../filegroups";
import type { JSX } from "preact";
import { importTarget, run } from "../actions";
import { hintOf, labelOf } from "../commandtext";
import { kindFilters, listsCollection, type KindFilter } from "../filter";
import * as filtering from "../filtering";
import * as fi from "../folderimport";
import { canGroup, groupsOn, setGroupsOn } from "../grouping";
import { t } from "../i18n";
import * as hiding from "../nsfwhiding";
import { shown } from "../nsfwshown";
import * as scope from "../scope";
import { inLibrary } from "../searchfield";
import * as seq from "../sequences";
import * as settings from "../settings";
import * as s from "../state";
import { MenuButton, type MenuEntry, type SegmentOption } from "../ui";
import * as viewmode from "../viewmode";
import { segments } from "./segments";

/** The options as the lines of a menu, the one chosen checked. */
const choiceLines = <V extends string>(options: readonly SegmentOption<V>[], chosen: V): MenuEntry<V>[] =>
  options.map((o) => ({ value: o.value, label: o.label, checked: o.value === chosen }));

/** The label of the option chosen. */
const labelOfChoice = <V extends string>(options: readonly SegmentOption<V>[], chosen: V): string =>
  options.find((o) => o.value === chosen)?.label ?? "";

export interface ChoiceMenuProps<V extends string> {
  /** What the choice is, for the button and its menu. */
  name: string;
  options: readonly SegmentOption<V>[];
  value: V;
  onChange: (value: V) => void;
}

/** A small menu at the search field's end whose button says the choice made, as the board draws the scope. */
function ChoiceMenu<V extends string>({ name, options, value, onChange }: ChoiceMenuProps<V>): JSX.Element {
  return (
    <MenuButton
      label={labelOfChoice(options, value)}
      variant="plain"
      size="sm"
      aria-label={name}
      menuLabel={name}
      title={name}
      items={choiceLines(options, value)}
      onSelect={onChange}
    />
  );
}

/** A search in a library folder: the menu chooses where it looks, the whole library too (board 37). */
const searchScoped = (): boolean => s.searched.value.search.active && inLibrary();

/** The scope of a search in a library folder: this folder, with subfolders or the whole library. */
function SearchScope(): JSX.Element {
  return (
    <ChoiceMenu
      name={t("search.scope.label")}
      options={scope.scopes.map((value) => ({ value, label: t(`search.scope.${value}`) }))}
      value={scope.shownScope(filtering.filter.value)}
      onChange={filtering.setScope}
    />
  );
}

/** This folder alone, or with everything below it (the expanded view). */
type ViewScope = "folder" | "below";

/**
 * Which files are shown and searched, at the search field's end: while a library folder is searched, where
 * the search looks; else this folder alone or with its subfolders. A collection has no folders.
 */
export function ScopeMenu(): JSX.Element | null {
  if (listsCollection(filtering.filter.value)) return null;
  if (searchScoped()) return <SearchScope />;
  if (!s.canExpand(s.location.value)) return null;
  return (
    <ChoiceMenu<ViewScope>
      name={t("toolbar.scope.label")}
      options={segments<ViewScope, "toolbar.scope">(["folder", "below"], "toolbar.scope")}
      value={s.expanded.value ? "below" : "folder"}
      onChange={(next) => s.setExpanded(next === "below")}
    />
  );
}

/** Filter: the kind of file shown; the button names the kind chosen (board 168). */
export function KindFilterMenu(): JSX.Element {
  const options = segments(kindFilters, "filter.kind");
  const kind = filtering.filter.value.kind;
  return (
    <MenuButton<KindFilter>
      label={t("toolbar.kindFilter", { kind: labelOfChoice(options, kind) })}
      icon="layers"
      aria-label={t("toolbar.kindFilter.label")}
      menuLabel={t("toolbar.kindFilter.label")}
      items={choiceLines(options, kind)}
      onSelect={filtering.setFilterKind}
    />
  );
}

/** A switch of View options. */
export type ViewOption = "groups" | "suggested" | "fold" | "foldGroups" | "nsfw";

/** Grid and Cards show the suggested sequences' badge; List and Details do not. */
const showsBadges = (): boolean => viewmode.view.value === "grid" || viewmode.view.value === "cards";

/** The lines of View options, each with its state: the date groups while the first key is a date, the sequences' switches, and NSFW files shown or not (board 233). */
export function viewOptionLines(): MenuEntry<ViewOption>[] {
  return [
    { value: "groups", label: t("toolbar.groups"), toggle: true, checked: groupsOn(), disabled: !canGroup() },
    "-",
    {
      value: "suggested",
      label: t("toolbar.suggestedSequences"),
      toggle: true,
      checked: seq.suggestedShown(),
      disabled: !showsBadges(),
    },
    { value: "fold", label: t("toolbar.foldSequences"), toggle: true, checked: seq.foldShown() },
    { value: "foldGroups", label: t("toolbar.foldGroups"), toggle: true, checked: groups.foldShown() },
    "-",
    {
      value: "nsfw",
      label: labelOf("tabs", "nsfw.show"),
      hint: hintOf("tabs", "nsfw.show") ?? "",
      toggle: true,
      checked: shown(),
    },
  ];
}

/** Turns the switch a line of View options names. */
export function toggleViewOption(option: ViewOption): void {
  if (option === "groups") void setGroupsOn(!groupsOn());
  else if (option === "suggested") void seq.setSuggestedShown(!seq.suggestedShown());
  else if (option === "nsfw") hiding.toggle();
  else if (option === "foldGroups") void groups.setFoldShown(!groups.foldShown());
  else void settings.setFoldShown(!seq.foldShown());
}

/** View options: the date groups (board 30) and the sequences' two switches (boards 117 and 128). */
export function ViewOptionsMenu(): JSX.Element {
  return (
    <MenuButton
      label={t("toolbar.viewOptions")}
      items={viewOptionLines()}
      onSelect={toggleViewOption}
      menuLabel={t("toolbar.viewOptions")}
    />
  );
}

/** An action of More. */
export type MoreAction = "newFolder" | "import";

/** The lines of More: New folder outside a collection, Import a folder in a library folder (board 90), each with its key. */
export function moreLines(): MenuEntry<MoreAction>[] {
  if (listsCollection(filtering.filter.value)) return [];
  const here = s.location.value?.dir;
  const folderKey = hintOf("browser", "newFolder");
  const newFolder: MenuEntry<MoreAction> = {
    value: "newFolder",
    label: labelOf("browser", "newFolder"),
    ...(folderKey === undefined ? {} : { hint: folderKey }),
  };
  if (!fi.takesImport(here)) return [newFolder];
  const importKey = importTarget()?.id === here.id ? hintOf("browser", "importHere") : undefined;
  const importLine: MenuEntry<MoreAction> = {
    value: "import",
    label: t("folderImport.button"),
    title: t("folderImport.button.title"),
    ...(importKey ? { hint: importKey } : {}),
  };
  return [newFolder, importLine];
}

/** Runs what a line of More names. */
function runMore(action: MoreAction): void {
  const here = s.location.value?.dir;
  if (action === "newFolder") run("newFolder");
  else if (here) void fi.begin(here.path, t("folderImport.pickFrom"));
}

/** More, after the size of the tiles: New folder and Import a folder; none in a collection. */
export function MoreMenu(): JSX.Element | null {
  const lines = moreLines();
  if (lines.length === 0) return null;
  return (
    <MenuButton
      icon="chevron-down"
      iconOnly
      variant="plain"
      align="end"
      aria-label={t("toolbar.more")}
      title={t("toolbar.more")}
      items={lines}
      onSelect={runMore}
    />
  );
}
