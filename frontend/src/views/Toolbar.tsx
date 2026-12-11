// Back, forward and up, the address field, the pin of the open folder; the
// search with, at its end, which files it looks through and the buttons that
// search with an image (board 72), a colour and a size; the sort, Filter,
// the view, View options, the size of the tiles, More and the way to the
// settings. The choices set once and left are menus (board 168), so the bar
// keeps one line.

import type { JSX, RefObject } from "preact";
import { useEffect, useRef, useState } from "preact/hooks";
import { run, selectedItems } from "../actions";
import type { SortBy } from "../api";
import * as coll from "../collections";
import { enabled, run as runCommand } from "../commands";
import { keysText, labelOf, titleOf, titleWith } from "../commandtext";
import { hintKey } from "../commands";
import { listsCollection } from "../filter";
import { t } from "../i18n";
import * as ord from "../order";
import "../tabcommands";
import * as missing from "../missing";
import * as pins from "../pins";
import * as src from "../sources";
import * as s from "../state";
import * as viewmode from "../viewmode";
import * as sorting from "../sorting";
import * as filtering from "../filtering";
import * as tiles from "../tilesize";
import { Button, Chip, Field, SegmentedControl, Slider, type IconName, type SegmentOption } from "../ui";
import { ColourSearchButton } from "./ColourSearch";
import { HelpMenu } from "./HelpMenu";
import { ImageSearchButton } from "./ImageSearch";
import { SearchField } from "./SearchField";
import { SizeSearchButton } from "./SizeSearch";
import { TagFilterChips, TagFilterMenu } from "./TagFilterChips";
import { KindFilterMenu, MoreMenu, ScopeMenu, ViewOptionsMenu } from "./ToolbarMenus";
import { segments } from "./segments";
import { nameOf } from "./Collections";
import { keyName, SortMore, withArrow } from "./SortOrder";
import { takeFocusSelected } from "../ui/focus";

const viewModes: readonly viewmode.ViewMode[] = ["grid", "cards", "list", "details"];

/** The bar at the top, on one line: back, forward and up, the address, the search, the sort, the filter, the view, More and the settings. */
export function Toolbar(): JSX.Element {
  return (
    <header class="panel toolbar" aria-label={t("toolbar.label")}>
      <History />
      {listsCollection(filtering.filter.value) ? (
        <CollectionTitle />
      ) : (
        <>
          <Address />
          <PinButton />
        </>
      )}
      <div class="toolbar__search">
        <NameFilter />
        <ScopeMenu />
        <ImageSearchButton />
        <ColourSearchButton />
        <SizeSearchButton />
      </div>
      <div class="toolbar__choices">
        <Sort />
        <KindFilterMenu />
        <View />
        <ViewOptionsMenu />
        <TileSize />
        <MoreMenu />
        <Button
          variant="plain"
          title={titleWith(t("toolbar.settings"), "tabs", "tab.settings")}
          onClick={() => runCommand("tabs", "tab.settings")}
        >
          {t("toolbar.settings")}
        </Button>
        <HelpMenu />
      </div>
    </header>
  );
}

export interface NavButtonProps {
  command: "back" | "forward" | "up";
  icon: IconName;
}

/** A button of the toolbar that runs a command of the browser; mute while the command leads nowhere, as the design draws it. */
function NavButton({ command, icon }: NavButtonProps): JSX.Element {
  const label = labelOf("browser", command);
  return (
    <Button
      variant="plain"
      icon={icon}
      iconOnly
      muted={!enabled("browser", command)}
      aria-label={label}
      title={label}
      onClick={() => run(command)}
    />
  );
}

/** Back, forward and up, read from the history and the open folder (the signals the commands read). */
function History(): JSX.Element {
  return (
    <div class="toolbar__nav">
      <NavButton command="back" icon="arrow-left" />
      <NavButton command="forward" icon="arrow-right" />
      {listsCollection(filtering.filter.value) ? null : <NavButton command="up" icon="arrow-up" />}
    </div>
  );
}

/**
 * Puts the cursor into the field inside the element the ref is on, its text
 * selected, each time `asked` goes up (a key asked for it); 0 is never asked.
 */
export function useFocusWhenAsked<T extends HTMLElement>(asked: number): RefObject<T | null> {
  const box = useRef<T>(null);
  useEffect(() => {
    if (asked === 0) return;
    const input = box.current!.querySelector("input");
    takeFocusSelected(input);
  }, [asked]);
  return box;
}

/** A typed path; Enter opens it. It shows the open folder's path until edited. */
function Address(): JSX.Element {
  const path = s.location.value?.dir.path ?? "";
  const [text, setText] = useState<string>("");
  // The path, not the location: the folder read again after a change on disk must not take what is typed.
  useEffect(() => setText(path), [path]);
  const box = useFocusWhenAsked<HTMLFormElement>(s.addressFocus.value);
  const submit = (e: SubmitEvent): void => {
    e.preventDefault();
    if (text.trim()) void s.openPath(text);
  };
  return (
    <form ref={box} class="toolbar__address" onSubmit={submit}>
      <Field
        rounded
        aria-label={t("toolbar.address.label")}
        placeholder={t("toolbar.address.placeholder")}
        spellcheck={false}
        value={text}
        onChange={setText}
      />
    </form>
  );
}

/** In a collection, its name and "Collection" where the address is (board 40). */
function CollectionTitle(): JSX.Element {
  const shown = coll.shown();
  return (
    <div class="toolbar__title">
      <span class="toolbar__name">{shown ? nameOf(shown) : ""}</span>
      <span class="toolbar__kind">{t("collection.kind")}</span>
    </div>
  );
}

/** The pin's tooltip: Ctrl D beside it only while nothing is selected, when Ctrl D pins this folder (board 158). */
function pinTitle(pinned: boolean): string {
  const text = t(pinned ? "pins.toolbar.unpin" : "pins.toolbar.pin");
  const chosen = selectedItems();
  return chosen.files.length + chosen.dirs.length === 0 ? titleWith(text, "browser", "togglePin") : text;
}

/** Pins the open folder to the sidebar, or unpins it; filled while it is pinned (board 34). */
function PinButton(): JSX.Element | null {
  const here = s.location.value?.dir;
  if (!here) return null;
  const target: pins.Target = { kind: "dir", id: here.id };
  const pinned = pins.pinFor(pins.list.value, target) !== undefined;
  return (
    <Button
      variant={pinned ? "quiet" : "plain"}
      icon="pin"
      iconOnly
      aria-label={t(pinned ? "pins.toolbar.unpin.label" : "pins.toolbar.pin.label")}
      title={pinTitle(pinned)}
      onClick={() => void pins.togglePinned([target])}
    />
  );
}

/** The search of the open folder (board 37), with the chips of the filters picked elsewhere. Ctrl+K puts the cursor here. */
function NameFilter(): JSX.Element {
  const box = useFocusWhenAsked<HTMLDivElement>(filtering.filterFocus.value);
  return (
    <div class="toolbar__filter" ref={box}>
      <SearchField>
        <MissingChip />
        <SourceFilterChips />
        <TagFilterChips />
      </SearchField>
      <TagFilterMenu />
    </div>
  );
}

/** While the missing files are shown: the filter, with the cross that shows the folder again. */
function MissingChip(): JSX.Element | null {
  if (!missing.shown.value) return null;
  return (
    <Chip variant="filter" onRemove={missing.hide} removeLabel={t("missing.hide")}>
      {t("missing.label")}
    </Chip>
  );
}

/** The site and the batch the view is filtered by, each with the cross that takes it out of the filter (board 36). */
function SourceFilterChips(): JSX.Element | null {
  const { site, batch } = filtering.filter.value;
  const siteLabel = src.siteNamed(site);
  const shown = src.shown.value;
  const batchLabel = shown ? src.batchName(shown) : "";
  return (
    <>
      {site === "" ? null : (
        <Chip
          variant="filter"
          onRemove={() => src.toggleSite(site)}
          removeLabel={t("sources.filter.removeSite", { name: siteLabel })}
        >
          {siteLabel}
        </Chip>
      )}
      {batch === 0 ? null : (
        <Chip
          variant="filter"
          onRemove={() => filtering.toggleBatchFilter(batch)}
          removeLabel={t("sources.filter.removeBatch", { name: batchLabel })}
        >
          {batchLabel}
        </Chip>
      )}
    </>
  );
}

type SortChoice = ord.QuickKey | "match" | "position" | "none";

/** "Your order", in a collection (board 40): first, before the quick keys. */
const yourOrderOption = (): SegmentOption<SortChoice>[] =>
  listsCollection(filtering.filter.value) ? [{ value: "position", label: t("sort.yourOrder") }] : [];

/** "Best match", offered while words or a sentence are searched (boards 37, 73): first, before the quick keys. */
const bestMatchOption = (): SegmentOption<SortChoice>[] =>
  ord.ranked(s.searched.value.search) ? [{ value: "match", label: t("search.sort.match") }] : [];

/** The segment chosen: the best match, the quick key alone in use, or none. */
function chosenSort(best: boolean, quick: SortBy | undefined): SortChoice {
  if (sorting.yourOrder()) return "position";
  if (best) return "match";
  return quick && ord.isQuick(quick.key) ? quick.key : "none";
}

/**
 * The four quick keys and "More", with "Best match" first while words are searched. With one quick key in
 * use it shows its arrow; with several keys, or the best match, no key is chosen.
 */
function Sort(): JSX.Element {
  const best = filtering.filter.value.bestMatch;
  const alone = ord.single(sorting.order.value);
  const quick = !best && !sorting.yourOrder() && alone && ord.isQuick(alone.key) ? alone : undefined;
  const options = ord.quickKeys.map((key): SegmentOption<SortChoice> => ({
    value: key,
    label: quick?.key === key ? withArrow(quick) : keyName(key),
  }));
  const choose = (key: SortChoice): void => {
    if (key === "match") filtering.setBestMatch(true);
    else if (key === "position") sorting.setYourOrder();
    else if (key !== "none") sorting.quickSort(key);
  };
  return (
    <div class="toolbar__sort">
      <SegmentedControl
        aria-label={t("toolbar.sort.label")}
        options={[...yourOrderOption(), ...bestMatchOption(), ...options]}
        value={chosenSort(best, quick)}
        onChange={choose}
      />
      <SortMore />
    </div>
  );
}

/** Grid, cards (board 115), list or details. The open folder keeps the one it is given. */
function View(): JSX.Element {
  return (
    <SegmentedControl
      aria-label={t("toolbar.view.label")}
      options={segments(viewModes, "view").map((o) => ({ ...o, title: titleOf("browser", `view.${o.value}`) }))}
      value={viewmode.view.value}
      onChange={viewmode.setView}
    />
  );
}

/** The slider's tooltip: the size, then the keys that step it (board 157). */
function sizeTitle(): string {
  const keys = [hintKey("browser", "bigger"), hintKey("browser", "smaller")].filter((k) => k !== undefined);
  return t("toolbar.size.title", { size: t("toolbar.size.value", { count: tiles.size.value }), keys: keysText(keys) });
}

/**
 * The size of the tiles (board 66): a slider over the six sizes, so it stops only on them, saying the size in
 * words. Ctrl+ and Ctrl- step the same size and it follows. Only with Grid and Cards: List and Details have no tiles.
 */
function TileSize(): JSX.Element | null {
  if (viewmode.view.value !== "grid" && viewmode.view.value !== "cards") return null;
  const at = tiles.sizes.indexOf(tiles.size.value);
  const choose = (index: number): void => {
    const next = tiles.sizes[index];
    if (next !== undefined) tiles.setSize(next);
  };
  return (
    <Slider
      label={t("toolbar.size")}
      value={at}
      min={0}
      max={tiles.sizes.length - 1}
      step={1}
      valueText={t("toolbar.size.value", { count: tiles.size.value })}
      title={sizeTitle()}
      onChange={choose}
    />
  );
}
