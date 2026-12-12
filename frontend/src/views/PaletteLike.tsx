// Like this palette (design board 80): the parts of find similar's tab that
// differ when it looks by the palettes. The picture's own palette under the
// heading, the one Palette at md as in the viewer's Colours (board 79); the files found, each with its palette under its name
// and how close it is in the tooltip, no number; the banner while the
// palette job has images left; and its states: loading, nothing alike, the
// picture's colours not read yet, could not load; the bar of the files
// picked is find similar's (board 112).

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import type { Closeness, FileRow, SimilarFolder } from "../api";
import { t } from "../i18n";
import { lookInSimilar } from "../looks";
import { readCoverage, readSoFar, shareText, stripOf } from "../palettes";
import * as similar from "../similar";
import { openQueue } from "../tabs";
import { Banner, Palette, TabState } from "../ui";
import { FoundBar } from "./FoundBar";
import { FoundTiles, type TileCaption } from "./FoundTiles";
import { NsfwHidden } from "./NsfwHidden";
import { TabFailed } from "./ToolTab";

export interface OwnPaletteProps {
  /** The picture's name, for the strip's label. */
  name: string;
  look: similar.PaletteLook;
}

/** The picture's own palette under the heading, the strip and its codes; nothing until read. */
export function OwnPalette({ name, look }: OwnPaletteProps): JSX.Element | null {
  const own = look.own;
  if (!own?.made) return null;
  const colors = stripOf(own.swatches).map((c) => ({ ...c, shareText: shareText(c.share) }));
  return (
    <div class="palette-like__own">
      <Palette colors={colors} aria-label={t("palette.of", { name })} />
    </div>
  );
}

/** A file found under its tile: its palette, and how close it is in words as the tooltip. */
function captionOf(row: FileRow, closeness: Closeness | undefined, look: similar.PaletteLook, i: number): TileCaption {
  const swatches = look.palettes[i]?.swatches ?? [];
  return {
    label: (
      <span class="tile-strip">
        <Palette size="sm" colors={stripOf(swatches)} aria-label={t("palette.of", { name: row.name })} />
      </span>
    ),
    title: t(`palette.close.${closeness ?? "somewhat"}`, { name: row.name }),
  };
}

export interface PaletteBodyProps {
  tab: number;
  search: similar.SimilarSearch;
  look: similar.PaletteLook;
  /** The scope's folder of a tile's Find similar; none in the whole library. */
  folder: SimilarFolder | undefined;
}

/** Nothing like it in the scope: Look in the whole library while it is not the whole library. */
function Nothing({ tab, search }: Pick<PaletteBodyProps, "tab" | "search">): JSX.Element {
  const widen = search.scope !== "library";
  return (
    <TabState
      state="empty"
      icon="palette"
      title={t("palette.found.none")}
      {...(widen ? { action: t("similar.widen"), onAction: () => void similar.setScope(tab, "library") } : {})}
    >
      <NsfwHidden />
      {t("palette.found.noneBody")}
    </TabState>
  );
}

/** The files found, the banner while palettes are read, or the state in their place. */
export function PaletteBody({ tab, search, look, folder }: PaletteBodyProps): JSX.Element {
  useEffect(readCoverage, []);
  if (search.failure) {
    return (
      <TabFailed title={t("palette.found.failed")} error={search.failure} onRetry={() => void similar.look(tab)} />
    );
  }
  const found = search.found;
  if (!found) return <TabState title={t("palette.loading")} />;
  if (!look.made) {
    return (
      <TabState
        state="empty"
        icon="palette"
        title={t("palette.found.notRead")}
        action={t("palette.openQueue")}
        onAction={openQueue}
      >
        {t("palette.found.notReadBody")}
      </TabState>
    );
  }
  const banner = readSoFar();
  return (
    <>
      {banner === null ? null : <Banner tone="warn">{banner}</Banner>}
      {found.files.length === 0 ? (
        <Nothing tab={tab} search={search} />
      ) : (
        <FoundTiles
          rows={found.files}
          captions={found.files.map((r, i) => captionOf(r, look.closeness[i], look, i))}
          captionKind="strip"
          selection={search.selection}
          folder={folder}
          listKey={`palette:${search.scope}`}
          aria-label={t("palette.grid")}
          onClick={(i, held) => similar.click(tab, i, held)}
          onMove={(i, extend) => similar.moveTo(tab, i, extend)}
          onOpen={(r) => lookInSimilar(tab, r.id)}
          onMenu={(i, at) => similar.openMenu(tab, i, at)}
        />
      )}
      <FoundBar
        rows={similar.selectedFiles(tab)}
        total={found.files.length}
        folder={folder}
        onClear={() => void similar.clearSelection(tab)}
      />
    </>
  );
}
