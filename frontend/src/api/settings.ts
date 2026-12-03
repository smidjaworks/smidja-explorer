// The UI's calls to Go: the settings and what the UI keeps in them.
// Only the files of this folder talk to Go (ADR 0019).

import type {
  ListViewDTO as ListView,
  PanelDTO,
  SettingsDTO,
  TagShowDTO,
} from "../../bindings/reflib/internal/api/models";
import * as SettingsService from "../../bindings/reflib/internal/app/settingsservice";

/** The settings, as the boot information carries them. */
export type Settings = SettingsDTO;
/** Stores the settings. */
export const saveSettings = (next: Settings): Promise<void> => SettingsService.Set(next);
/** Stores the UI's record of its open tabs; it comes back in the settings' `tabs`. */
export const saveTabs = (tabs: string): Promise<void> => SettingsService.SaveTabs(tabs);
/** Which parts of the viewer's panel are open: the file's and the metadata (board 31). */
export type Panel = PanelDTO;
/** Stores which parts of the viewer's panel are open; they come back in the settings' `panel`. */
export const savePanel = (panel: Panel): Promise<void> => SettingsService.SavePanel(panel);
/** Stores which headings of the sidebar are folded; they come back in the settings' `folded`. */
export const saveFolded = (folded: readonly string[]): Promise<void> => SettingsService.SaveFolded([...folded]);
/** Where one kind's tags show (ADR 0054): in the sidebar or not, on the tiles none, confirmed or suggested too, in the viewer confirmed or suggested too. */
export type TagShow = TagShowDTO;
/** Stores the tags chosen to come first in "Tags in this view", in order; they come back in the settings' `sidebarTags`. */
export const saveSidebarTags = (tags: readonly number[]): Promise<void> => SettingsService.SaveSidebarTags([...tags]);
/** Stores the tags left out of the most used of "Tags in this view"; they come back in the settings' `sidebarTagsOut`. */
export const saveSidebarTagsOut = (tags: readonly number[]): Promise<void> =>
  SettingsService.SaveSidebarTagsOut([...tags]);
/** Stores the one size of the tiles, the height of a tile's picture (board 66); it comes back in the settings' `tileSize`. */
export const saveTileSize = (px: number): Promise<void> => SettingsService.SaveTileSize(px);
/** Puts a colour searched by first among the recent ones (board 78) and returns them, newest first; they come back in the settings' `recentColours`. */
export const saveRecentColour = async (hex: string): Promise<string[]> =>
  (await SettingsService.SaveRecentColour(hex)) ?? [];
/** How one list is shown: its sort and filters, by the list's name (board 50); it comes back in the settings' `lists`. */
export const saveList = (name: string, view: ListView): Promise<void> => SettingsService.SaveList(name, view);
export type { ListView };
