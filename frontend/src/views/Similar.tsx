// Find similar (design board 25): a tab of its own for each search. The
// file asked about, or the files, with the heading; where to look; the
// files found most alike first, the likeness on each tile's badge. While
// the image index loads, a line says so; without the model, or before it
// read the files asked about, a banner says why. Alike by orders by the
// model or by layout (board 221), and I says why a file found by layout is
// here. The files picked get the
// browse grid's bar and the lines of its menu (board 112). Escape clears
// the selection, then closes the tab. The only markup written here is
// layout.

import type { JSX } from "preact";
import * as api from "../api";
import type { FileRow } from "../api";
import { enabled, handle, run } from "../commands";
import { t } from "../i18n";
import { commandFor } from "../keymap";
import { pictureProps } from "../picture";
import * as similar from "../similar";
import { lookInSimilar } from "../looks";
import { findSimilarOf } from "../findsimilar";
import { likePaletteOf } from "../palettelike";

import { closeActive, similarShown } from "../tabs";
import { Banner, GridTile, Heading, TabState, type MenuEntry, MenuButton } from "../ui";
import { FoundTiles } from "./FoundTiles";
import { MenuAt } from "./MenuAt";
import { NsfwHidden } from "./NsfwHidden";
import { pictureItems, runPicture, type PictureCommand } from "./pictureLines";
import { Problem } from "./Problem";
import { NeedsModel, TabFailed, ToolTab } from "./ToolTab";
import { OutsideHead, OutsideKept, OutsideState, outsideStops } from "./SimilarOutside";
import { alikeText, partlyText, scopeName, similarBody, similarTitle } from "./similarText";
import { toolKeys } from "./takesKeys";
import { PaletteBody, OwnPalette } from "./PaletteLike";
import { AskedFace, FaceBody } from "./SimilarFace";
import * as picked from "../pickedfiles";
import { FoundBar } from "./FoundBar";
import { fileLines, isFileLine, runFileLine, type FileLine } from "./fileLines";
import { AlikeBy, canWhy, layoutBadge, LayoutWhy, whyCursor } from "./SimilarLayout";

/** A find similar tab over the browser while one is shown, or nothing. */
export function Similar(): JSX.Element | null {
  const tab = similarShown();
  return tab === undefined ? null : <OpenSimilar key={tab} tab={tab} />;
}

export interface SimilarTabProps {
  /** The tab's ID, which names its search. */
  tab: number;
}

/** Opens the first of the files a command acts on in the look-only viewer, over the files of the tab (board 57). */
function openFirst(tab: number): void {
  const first = similar.targets(tab)[0];
  if (first) lookInSimilar(tab, first.id);
}

/** The tab's folder, as the scope of a find from its files; none when it looks in the whole library. */
function folderOf(tab: number): api.SimilarFolder | undefined {
  const search = similar.searchOf(tab);
  return search && search.dir > 0 ? { dir: search.dir, name: search.dirName } : undefined;
}

/** Find similar again, from the files selected here: their own tab. */
function findAgain(tab: number): void {
  void findSimilarOf(similar.targets(tab), folderOf(tab));
}

/** The IDs of the files a command acts on: those selected, else the one under the cursor. */
const targetIds = (tab: number): number[] => similar.targets(tab).map((r) => r.id);

/** A command on the find similar tab on screen, which is the one that has the keys; nothing with none. */
const onShown = (act: (tab: number) => void) => (): void => {
  const tab = similarShown();
  if (tab !== undefined) act(tab);
};

/** Whether the tab on screen looks by layout with a file under the cursor: I says why it is here. */
function whyShown(): boolean {
  const tab = similarShown();
  return tab !== undefined && canWhy(tab);
}

/** What each key does on the tab on screen. */
handle("similar", {
  open: onShown(openFirst),
  selectAll: onShown(similar.selectAll),
  toggle: onShown(similar.toggleCursor),
  findAgain: onShown(findAgain),
  palette: onShown((tab) => void likePaletteOf(similar.targets(tab), folderOf(tab))),
  why: { run: onShown(whyCursor), enabled: () => whyShown() },
  tags: onShown((tab) => picked.editTags(targetIds(tab))),
  favourite: onShown((tab) => picked.toggleFavourite(targetIds(tab))),
  nsfw: onShown((tab) => picked.toggleNsfw(targetIds(tab))),
});

/** A key of the tab on screen. Space on a button is the button's. */
function onSimilarKey(event: KeyboardEvent): void {
  const command = commandFor("similar", event);
  if (command === undefined || !enabled("similar", command)) return;
  if (command === "toggle" && event.target instanceof HTMLButtonElement) return;
  event.preventDefault();
  run("similar", command);
}

/** The keys of the tab: Escape clears the selection, then closes it; Ctrl+A, Space, Enter, Shift+S, T and S; Ctrl+ and Ctrl- step the size of the tiles. */
function keysOf(tab: number): (event: KeyboardEvent) => void {
  return toolKeys({ close: () => similar.clearSelection(tab) || closeActive(), tiles: true, act: onSimilarKey });
}

/** The open tab. It takes the keyboard while it is open and gives it back after. */
function OpenSimilar({ tab }: SimilarTabProps): JSX.Element {
  const search = similar.searchOf(tab);
  return (
    <ToolTab name="similar" onKey={keysOf(tab)}>
      <section class="panel similar__panel" aria-label={search ? similarTitle(search) : undefined}>
        {search ? <Head search={search} /> : null}
        {search && !search.group ? <ScopeLine tab={tab} search={search} /> : null}
        <Problem />
        {search ? <Body tab={tab} search={search} /> : null}
      </section>
      <FileMenu tab={tab} />
      <LayoutWhy tab={tab} />
    </ToolTab>
  );
}

export interface SearchProps {
  search: similar.SimilarSearch;
}

/** The heading: the file asked about beside it, or the files asked about under it. */
function Head({ search }: SearchProps): JSX.Element {
  if (search.outside && !(search.saved && search.rows[0])) return <OutsideHead search={search} img={search.outside} />;
  const found = search.found?.files.length;
  const heading = (
    <>
      <Heading
        title={similarTitle(search)}
        {...(found === undefined ? {} : { count: t("similar.count", { count: found }) })}
      >
        {similarBody(search)}
      </Heading>
      {search.palette ? <OwnPalette name={search.name} look={search.palette} /> : null}
    </>
  );
  const one = search.files.length === 1 ? search.rows[0] : undefined;
  if (one) {
    return (
      <div class="similar__head">
        <span class="similar__asked">
          {search.face ? <AskedFace row={one} look={search.face} /> : <Picture row={one} height={72} />}
        </span>
        <span class="similar__heading">{heading}</span>
      </div>
    );
  }
  return (
    <div class="similar__many">
      {heading}
      {search.group ? null : <AskedRow rows={search.rows.slice(0, similar.SHOWN_ASKED)} />}
    </div>
  );
}

export interface AskedRowProps {
  rows: readonly FileRow[];
}

/** The files asked about, side by side. */
function AskedRow({ rows }: AskedRowProps): JSX.Element | null {
  if (rows.length === 0) return null;
  return (
    <div class="similar__chosen">
      {rows.map((r) => (
        <Picture key={r.id} row={r} />
      ))}
    </div>
  );
}

export interface PictureProps {
  row: FileRow;
  /** A fixed height; without one the tile is square. */
  height?: number;
}

/** A file asked about, drawn selected as the board draws it. */
function Picture({ row, height }: PictureProps): JSX.Element {
  const picture = pictureProps(row);
  return (
    <GridTile
      state="selected"
      title={row.name}
      alt={row.name}
      {...(height === undefined ? { ratio: "1" } : { height })}
      {...picture}
    />
  );
}

export interface ScopeLineProps extends SearchProps {
  tab: number;
}

/** Where to look: a picker with the whole library, the folder, and it and below it. */
function ScopeLine({ tab, search }: ScopeLineProps): JSX.Element {
  const items: MenuEntry<api.SimilarScope>[] = similar.scopesOf(search).map((scope) => ({
    value: scope,
    label: scopeName(scope, search.dirName),
    checked: scope === search.scope,
  }));
  return (
    <div class="similar__scope">
      <MenuButton
        label={t("similar.in")}
        value={scopeName(search.scope, search.dirName)}
        menuLabel={t("similar.scope.label")}
        items={items}
        onSelect={(scope) => void similar.setScope(tab, scope)}
      />
      <AlikeBy tab={tab} search={search} />
      {search.outside && !search.saved ? <OutsideKept /> : null}
    </div>
  );
}

export interface BodyProps extends SearchProps {
  tab: number;
}

/** Why nothing can be looked for, the line while the index loads, nothing found, or the files found. */
function Body({ tab, search }: BodyProps): JSX.Element {
  if (search.palette) return <PaletteBody tab={tab} search={search} look={search.palette} folder={folderOf(tab)} />;
  if (search.face) return <FaceBody tab={tab} search={search} look={search.face} folder={folderOf(tab)} />;
  if (search.outside && outsideStops(search, search.outside)) {
    return <OutsideState search={search} img={search.outside} />;
  }
  if (search.failed === api.REASON_NO_EMBEDDER) {
    return (
      <NeedsModel panel={false} title={t("similar.needs")} cardTitle={t("similar.needsCard")}>
        {t("tabstate.needsModel")}
      </NeedsModel>
    );
  }
  if (search.failed === api.REASON_NOT_EMBEDDED)
    return <Banner tone="warn">{t("similar.notRead", { count: search.files.length })}</Banner>;
  if (search.failed === api.REASON_LAYOUT_NOT_READ)
    return <Banner tone="warn">{t("similar.layout.notRead", { count: search.files.length })}</Banner>;
  if (search.failure) {
    return <TabFailed title={t("similar.failed")} error={search.failure} onRetry={() => void similar.look(tab)} />;
  }
  const found = search.found;
  if (!found) return <TabState title={t("similar.loading")} />;
  return (
    <>
      {similar.partlyRead(found) ? (
        <Banner tone="warn">{partlyText(found.read, found.inScope, search.by)}</Banner>
      ) : null}
      {found.files.length === 0 ? (
        <Nothing tab={tab} search={search} />
      ) : (
        <FoundTiles
          rows={found.files}
          badges={found.similarity.map(search.by === "layout" ? layoutBadge : alikeText)}
          selection={search.selection}
          folder={folderOf(tab)}
          listKey={`${search.scope}`}
          aria-label={t("similar.grid")}
          onClick={(i, held) => similar.click(tab, i, held)}
          onMove={(i, extend) => similar.moveTo(tab, i, extend)}
          onOpen={(r) => lookInSimilar(tab, r.id)}
          onMenu={(i, at) => similar.openMenu(tab, i, at)}
        />
      )}
      <FoundBar
        rows={similar.selectedFiles(tab)}
        total={found.files.length}
        folder={folderOf(tab)}
        onClear={() => void similar.clearSelection(tab)}
      />
    </>
  );
}

/** Nothing alike in the scope: the action that widens it while it is not the whole library (board 75). */
function Nothing({ tab, search }: BodyProps): JSX.Element {
  const widen = search.scope !== "library";
  return (
    <TabState
      state="empty"
      icon="images"
      title={t("similar.none")}
      {...(widen ? { action: t("similar.widen"), onAction: () => void similar.setScope(tab, "library") } : {})}
    >
      <NsfwHidden />
      {t("similar.noneBody")}
    </TabState>
  );
}

/** Runs a line of the menu, the picture's first lines (board 71) or those on the files picked (board 112), on the files selected. */
function runFile(tab: number, command: PictureCommand | FileLine): void {
  if (isFileLine(command)) runFileLine("similar", command, targetIds(tab));
  else runPicture(command, { rows: similar.targets(tab), open: () => openFirst(tab), folder: folderOf(tab) });
}

/** The menu of the files selected, while it is open. */
function FileMenu({ tab }: SimilarTabProps): JSX.Element | null {
  const open = similar.menu.value;
  if (!open) return null;
  return (
    <MenuAt
      at={open.at}
      label={t("similar.menu.label")}
      items={pictureItems("similar", similar.targets(tab), fileLines("similar", similar.targets(tab)))}
      onSelect={(c) => runFile(tab, c)}
      onClose={similar.closeMenu}
    />
  );
}
