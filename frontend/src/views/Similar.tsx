// Find similar (design board 25): a tab of its own for each search. The
// file asked about, or the files, with the heading; where to look; the
// files found most alike first, the likeness on each tile's badge. While
// the image index loads, a line says so; without the model, or before it
// read the files asked about, a banner says why. Escape clears the
// selection, then closes the tab. The only markup written here is layout.

import type { JSX } from "preact";
import { useRef, useState } from "preact/hooks";
import * as api from "../api";
import type { FileRow } from "../api";
import { t } from "../i18n";
import { isTyping } from "../keymap";
import { failedPictures, pictureFailed, pictureUrl } from "../picture";
import * as sel from "../selection";
import * as similar from "../similar";
import { complain } from "../state";
import { closeActive, openSimilar, showFile, similarShown } from "../tabs";
import { Banner, EmptyState, GridTile, Heading, Menu, Picker, Status, type MenuEntry } from "../ui";
import { FoundTiles } from "./FoundTiles";
import { Popover } from "./Popover";
import { Problem } from "./Problem";
import { alikeText, partlyText, scopeName, similarBody, similarTitle } from "./similarText";
import { questionOpen, useTakesKeys } from "./takesKeys";

/** A find similar tab over the browser while one is shown, or nothing. */
export function Similar(): JSX.Element | null {
  const tab = similarShown();
  return tab === undefined ? null : <OpenSimilar key={tab} tab={tab} />;
}

export interface SimilarTabProps {
  /** The tab's ID, which names its search. */
  tab: number;
}

/** Opens the files a command acts on: the first in the viewer, in a tab on its folder. */
function openFirst(tab: number): void {
  const first = similar.targets(tab)[0];
  if (first) void showFile(first.id);
}

/** Find similar again, from the files selected here: their own tab. */
function findAgain(tab: number): void {
  const asked = similar.askedFrom(tab, similar.targets(tab));
  if (asked) openSimilar(asked);
}

/** The keys of the tab: Escape, Ctrl+A, Enter and Shift+S. */
function keysOf(tab: number): (event: KeyboardEvent) => void {
  return (event) => {
    if (event.defaultPrevented || questionOpen() || isTyping(event.target)) return;
    const run = command(tab, event);
    if (!run) return;
    event.preventDefault();
    run();
  };
}

/** What a key asks of the tab, or undefined. */
function command(tab: number, e: KeyboardEvent): (() => void) | undefined {
  if (e.key === "Escape") return () => similar.clearSelection(tab) || closeActive();
  if (e.key === "Enter" && !e.ctrlKey && !e.altKey) return () => openFirst(tab);
  if (e.key.toLowerCase() === "a" && e.ctrlKey && !e.altKey && !e.shiftKey) return () => similar.selectAll(tab);
  if (e.key.toLowerCase() === "s" && e.shiftKey && !e.ctrlKey && !e.altKey) return () => findAgain(tab);
  return undefined;
}

/** The open tab. It takes the keyboard while it is open and gives it back after. */
function OpenSimilar({ tab }: SimilarTabProps): JSX.Element {
  const root = useTakesKeys(keysOf(tab));
  const search = similar.searchOf(tab);
  return (
    <div class="tagman similar" ref={root} tabIndex={-1}>
      <section class="panel similar__panel" aria-label={search ? similarTitle(search) : undefined}>
        {search ? <Head search={search} /> : null}
        {search && !search.group ? <ScopeLine tab={tab} search={search} /> : null}
        <Problem />
        {search ? <Body tab={tab} search={search} /> : null}
      </section>
      <FileMenu tab={tab} />
    </div>
  );
}

export interface SearchProps {
  search: similar.SimilarSearch;
}

/** The heading: the file asked about beside it, or the files asked about under it. */
function Head({ search }: SearchProps): JSX.Element {
  const found = search.found?.files.length;
  const heading = (
    <Heading
      title={similarTitle(search)}
      {...(found === undefined ? {} : { count: t("similar.count", { count: found }) })}
    >
      {similarBody(search)}
    </Heading>
  );
  const one = search.files.length === 1 ? search.rows[0] : undefined;
  if (one) {
    return (
      <div class="similar__head">
        <span class="similar__asked">
          <Picture row={one} height={72} />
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
  const src = pictureUrl(row, failedPictures.value);
  return (
    <GridTile
      state="selected"
      title={row.name}
      alt={row.name}
      {...(height === undefined ? { ratio: "1" } : { height })}
      {...(src === undefined ? {} : { src, onPictureError: () => pictureFailed(src) })}
    />
  );
}

export interface ScopeLineProps extends SearchProps {
  tab: number;
}

/** Where to look: a picker with the whole library, the folder, and it and below it. */
function ScopeLine({ tab, search }: ScopeLineProps): JSX.Element {
  const [open, setOpen] = useState(false);
  const box = useRef<HTMLSpanElement>(null);
  const items: MenuEntry<api.SimilarScope>[] = similar.scopesOf(search).map((scope) => ({
    value: scope,
    label: scopeName(scope, search.dirName),
    active: scope === search.scope,
  }));
  const at = (): { x: number; y: number } => {
    const r = box.current?.getBoundingClientRect();
    return { x: r?.left ?? 0, y: r?.bottom ?? 0 };
  };
  const pick = (scope: api.SimilarScope): void => {
    setOpen(false);
    void similar.setScope(tab, scope);
  };
  return (
    <div class="similar__scope">
      <span ref={box}>
        <Picker
          label={t("similar.in")}
          value={scopeName(search.scope, search.dirName)}
          expanded={open}
          onClick={() => setOpen(!open)}
        />
      </span>
      {open ? (
        <Popover at={at()} onClose={() => setOpen(false)}>
          <Menu
            autoFocus
            aria-label={t("similar.scope.label")}
            items={items}
            onSelect={pick}
            onClose={() => setOpen(false)}
          />
        </Popover>
      ) : null}
    </div>
  );
}

export interface BodyProps extends SearchProps {
  tab: number;
}

/** Why nothing can be looked for, the line while the index loads, nothing found, or the files found. */
function Body({ tab, search }: BodyProps): JSX.Element {
  if (search.failed === api.REASON_NO_EMBEDDER) return <Banner>{t("similar.noModel")}</Banner>;
  if (search.failed === api.REASON_NOT_EMBEDDED)
    return <Banner tone="warn">{t("similar.notRead", { count: search.files.length })}</Banner>;
  const found = search.found;
  if (!found) {
    return (
      <div class="similar__state">
        <Status>{t("similar.loading")}</Status>
      </div>
    );
  }
  return (
    <>
      {similar.partlyRead(found) ? <Banner tone="warn">{partlyText(found.read, found.inScope)}</Banner> : null}
      {found.files.length === 0 ? (
        <div class="similar__state">
          <EmptyState plain icon="images" title={t("similar.none")}>
            {t("similar.noneBody")}
          </EmptyState>
        </div>
      ) : (
        <FoundTiles
          rows={found.files}
          badges={found.similarity.map(alikeText)}
          selection={search.selection}
          listKey={`${search.scope}`}
          aria-label={t("similar.grid")}
          onClick={(i, held) => similar.click(tab, i, held)}
          onMove={(i, extend) => similar.moveTo(tab, i, extend)}
          onOpen={(r) => void showFile(r.id)}
          onMenu={(i, at) => similar.openMenu(tab, i, at)}
        />
      )}
    </>
  );
}

type FileCommand = "open" | "similar" | "reveal";

/** Open, Find similar (or Find images like these on several), Show in Explorer: as the board's file menu. */
function fileItems(count: number): MenuEntry<FileCommand>[] {
  return [
    { value: "open", label: t("action.open"), hint: t("key.open") },
    {
      value: "similar",
      label: t(count > 1 ? "action.findLikeThese" : "action.findSimilar"),
      hint: t("key.similar"),
      active: true,
    },
    { value: "reveal", label: t("action.reveal") },
  ];
}

/** Runs a command of the menu on the files selected. */
function runFile(tab: number, command: FileCommand): void {
  similar.menu.value = null;
  if (command === "open") openFirst(tab);
  else if (command === "similar") findAgain(tab);
  else {
    const first = similar.targets(tab)[0];
    if (first) void api.reveal(first.id).catch(complain);
  }
}

/** The menu of the files selected, while it is open. */
function FileMenu({ tab }: SimilarTabProps): JSX.Element | null {
  const at = similar.menu.value;
  if (!at) return null;
  const search = similar.searchOf(tab);
  const count = search ? sel.size(search.selection) : 0;
  const close = (): void => {
    similar.menu.value = null;
  };
  return (
    <Popover at={at} onClose={close}>
      <Menu
        autoFocus
        aria-label={t("similar.menu.label")}
        items={fileItems(count)}
        onSelect={(c) => runFile(tab, c)}
        onClose={close}
      />
    </Popover>
  );
}
