// The UI's calls to Go: the settings and what the UI keeps in them.
// Only the files of this folder talk to Go (ADR 0019).

import type { ItemOrder, ListView, Panel, Settings, TagShow } from "../../bindings/reflib/internal/api/models";
import * as SettingsService from "../../bindings/reflib/internal/app/settingsservice";

/** The settings, as the boot information carries them. */
export type { Settings };
/** Stores the settings a change carries; every other stays as Go has it. */
export const saveSettings = (change: Partial<Settings>): Promise<void> => SettingsService.Change({ ...change });
/** Stores the UI's record of its open tabs; it comes back in the settings' `tabs`. */
export const saveTabs = (tabs: string): Promise<void> => SettingsService.SaveTabs(tabs);
/** Which parts of the viewer's panel are open: the file's and the metadata (board 31). */
export type { Panel };
/** Stores which parts of the viewer's panel are open; they come back in the settings' `panel`. */
export const savePanel = (panel: Panel): Promise<void> => SettingsService.SavePanel(panel);
/** Stores which headings of the sidebar are folded; they come back in the settings' `folded`. */
export const saveFolded = (folded: readonly string[]): Promise<void> => SettingsService.SaveFolded([...folded]);
/** Stores the sidebar's sections in the owner's order (board 103); they come back in the settings' `sidebarOrder`. */
export const saveSidebarOrder = (order: readonly string[]): Promise<void> =>
  SettingsService.SaveSidebarOrder([...order]);
/** Stores the sidebar's sections not drawn (board 103); they come back in the settings' `sidebarHidden`. */
export const saveSidebarHidden = (hidden: readonly string[]): Promise<void> =>
  SettingsService.SaveSidebarHidden([...hidden]);
/** Stores the folders whose Not in the library banner is closed (board 168); they come back in the settings' `notInLibraryHidden`. */
export const saveNotInLibraryHidden = (paths: readonly string[]): Promise<void> =>
  SettingsService.SaveNotInLibraryHidden([...paths]);
/** Where one kind's tags show (ADR 0054): in the sidebar or not, on the tiles none, confirmed or suggested too, in the viewer confirmed or suggested too. */
export type { TagShow };
/** Stores the tags chosen to come first in "Tags in this view", in order; they come back in the settings' `sidebarTags`. */
export const saveSidebarTags = (tags: readonly number[]): Promise<void> => SettingsService.SaveSidebarTags([...tags]);
/** Stores the tags left out of the most used of "Tags in this view"; they come back in the settings' `sidebarTagsOut`. */
export const saveSidebarTagsOut = (tags: readonly number[]): Promise<void> =>
  SettingsService.SaveSidebarTagsOut([...tags]);
/** Stores the one size of the tiles, the height of a tile's picture (board 66); it comes back in the settings' `tileSize`. */
export const saveTileSize = (px: number): Promise<void> => SettingsService.SaveTileSize(px);

/** Stores the one spacing of the grids (board 154); it comes back in the settings' `gridSpacing`. */
export const saveGridSpacing = (spacing: string): Promise<void> => SettingsService.SaveGridSpacing(spacing);

/** Stores how the Descriptions tab lists (board 239); it comes back in the settings' `descriptionsView`. */
export const saveDescriptionsView = (view: string): Promise<void> => SettingsService.SaveDescriptionsView(view);
/** Puts a colour searched by first among the recent ones (board 78) and returns them, newest first; they come back in the settings' `recentColours`. */
export const saveRecentColour = async (hex: string): Promise<string[]> =>
  (await SettingsService.SaveRecentColour(hex)) ?? [];
/** How one list is shown: its sort and filters, by the list's name (board 50); it comes back in the settings' `lists`. */
export const saveList = (name: string, view: ListView): Promise<void> => SettingsService.SaveList(name, view);
export type { ListView };
/** How the rows of one list are ordered (board 123): its sort, empty for the default, and the owner's keys. */
export type { ItemOrder };
/** Stores how the rows of one list are ordered; it comes back in the settings' `itemOrders` under the list's name. */
export const saveItemOrder = (list: string, order: ItemOrder): Promise<void> =>
  SettingsService.SaveItemOrder(list, { sort: order.sort, keys: [...(order.keys ?? [])] });
