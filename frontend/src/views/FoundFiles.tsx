// The files found in find similar's tab, whatever was asked: like files
// (Similar.tsx), like a face (SimilarFace.tsx) or like a palette
// (PaletteLike.tsx). The tiles and the bar of the files picked under them,
// or what stands in their place when nothing was found.

import type { ComponentChildren, JSX } from "preact";
import { t } from "../i18n";
import { lookInSimilar } from "../looks";
import * as similar from "../similar";
import { TabState, type TabStateProps } from "../ui";
import { FoundBar } from "./FoundBar";
import { FoundTiles, type FoundTilesProps } from "./FoundTiles";
import { NsfwHidden } from "./NsfwHidden";

export interface FoundFilesProps extends Pick<
  FoundTilesProps,
  "badges" | "captions" | "captionKind" | "listKey" | "folder" | "aria-label"
> {
  tab: number;
  search: similar.SimilarSearch;
  found: NonNullable<similar.SimilarSearch["found"]>;
  /** In place of the tiles when nothing was found. */
  none: JSX.Element;
}

/** The files found, most alike first, with the bar of those picked; `none` in place of the tiles when there is none. */
export function FoundFiles({ tab, search, found, none, ...tiles }: FoundFilesProps): JSX.Element {
  return (
    <>
      {found.files.length === 0 ? (
        none
      ) : (
        <FoundTiles
          {...tiles}
          rows={found.files}
          selection={search.selection}
          onClick={(i, held) => similar.click(tab, i, held)}
          onMove={(i, extend) => similar.moveTo(tab, i, extend)}
          onOpen={(r) => lookInSimilar(tab, r.id)}
          onMenu={(i, at) => similar.openMenu(tab, i, at)}
        />
      )}
      <FoundBar
        rows={similar.selectedFiles(tab)}
        total={found.files.length}
        folder={tiles.folder}
        onClear={() => void similar.clearSelection(tab)}
      />
    </>
  );
}

export interface NothingFoundProps extends Required<Pick<TabStateProps, "icon" | "title">> {
  tab: number;
  search: similar.SimilarSearch;
  /** What to try instead. */
  children: ComponentChildren;
}

/** Nothing alike in the scope: the action that widens it while it is not the whole library (board 75). */
export function NothingFound({ tab, search, icon, title, children }: NothingFoundProps): JSX.Element {
  const widen = search.scope !== "library";
  return (
    <TabState
      state="empty"
      icon={icon}
      title={title}
      {...(widen ? { action: t("similar.widen"), onAction: () => void similar.setScope(tab, "library") } : {})}
    >
      <NsfwHidden />
      {children}
    </TabState>
  );
}
