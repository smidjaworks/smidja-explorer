// The panel at the left (board 65): a section per group, each a level 3
// Disclosure with its rows indented under its heading and space, not lines,
// between them. The pins (board 34), the collections and saved views (board
// 40), "To sort out": what waits for review (board 4), the duplicates
// (board 12), the look-alikes (board 11) and the missing files (board 18);
// "In the pictures": People, the Faces tab, and Descriptions (board 153);
// Extensions: the Extensions tab with the updates waiting, and each
// extension's tab place (board 223);
// the folder tree
// under a heading per group of roots, with the sites and batches of the
// library below them (board 36), the Medium section
// (board 58), and the tags of the open folder with the way to the tag
// manager. Every heading folds, and the folds are kept; the sections come
// in the owner's order, without those hidden, and each heading has a menu
// that moves or hides its section (board 103). The rows inside a section
// come in the owner's order too (board 123): a drag in the sidebar for the
// flat lists, Settings › Sidebar for every one.

import type { ComponentChildren, JSX } from "preact";
import type { DirNode } from "../api";
import { t } from "../i18n";
import * as rows from "../itemorder";
import * as boot from "../boot";
import { Status } from "../ui";
import type * as folds from "../folds";
import { Collections } from "./Collections";
import { FolderTree } from "./FolderTree";
import { LibraryMenu } from "./LibraryMenu";
import { Pins } from "./Pins";
import { SavedViews } from "./SavedViews";
import { SidebarSection } from "./SidebarHeading";
import { SidebarMedium } from "./SidebarMedium";
import { BatchesGroup, SitesGroup } from "./Sources";
import { SidebarHeadingMenu } from "./SidebarSectionMenu";
import * as order from "../sidebarorder";
import { TagsInView } from "./SidebarTags";
import { InThePictures } from "./SidebarPictures";
import { SidebarExtensions } from "./SidebarExtensions";
import { ToSortOut } from "./SidebarWork";

export interface TreeGroupProps {
  heading: folds.Heading;
  title: string;
  roots: readonly DirNode[];
  /** One control at the heading's end: Library folders' menu (board 90). */
  end?: ComponentChildren;
  /** A line in mute while there are no roots, the heading kept; without it the group is left out. */
  empty?: string;
}

/** How a folder at the top of a tree is ordered (board 123): by its path, named by its name. */
const ROOT: rows.RowOf<DirNode> = { key: (d) => d.path, name: (d) => d.name };

/** The library folders in the owner's order (Settings › Sidebar), by name until then. */
export const libraryRoots = (): DirNode[] => rows.rowsOf("library", boot.places.value?.library ?? [], ROOT);

/** The standard folders and the drives in the owner's order (Settings › Sidebar). */
export const pcRoots = (): DirNode[] => rows.rowsOf("pc", boot.roots(), ROOT);

/** The library folders, with its heading and menu while there are none yet (board 177). */
function LibraryGroup(): JSX.Element | null {
  return (
    <TreeGroup
      heading="library"
      title={t("sidebar.library")}
      roots={libraryRoots()}
      end={<LibraryMenu />}
      empty={t("sidebar.library.none")}
    />
  );
}

/** The standard folders and the drives. */
const PcGroup = (): JSX.Element | null => <TreeGroup heading="pc" title={t("sidebar.thisPc")} roots={pcRoots()} />;

/** Each section of the sidebar, by its name. */
const SECTION_DRAW: Readonly<Record<order.Section, () => JSX.Element | null>> = {
  pins: Pins,
  collections: Collections,
  views: SavedViews,
  work: ToSortOut,
  pictures: InThePictures,
  extensions: SidebarExtensions,
  library: LibraryGroup,
  medium: SidebarMedium,
  sites: SitesGroup,
  batches: BatchesGroup,
  pc: PcGroup,
  tags: TagsInView,
};

/** The sections in the owner's order (board 103), those hidden left out, and the menu of a heading. */
export function Sidebar(): JSX.Element {
  return (
    <nav class="panel sidebar" aria-label={t("sidebar.label")}>
      {boot.places.value ? (
        <>
          {order.shown().map((key) => {
            const Draw = SECTION_DRAW[key];
            return <Draw key={key} />;
          })}
          <SidebarHeadingMenu />
        </>
      ) : (
        <Status>{t("sidebar.loading")}</Status>
      )}
    </nav>
  );
}

/** One titled tree, folded or not; with no roots its empty line, or nothing. */
function TreeGroup({ heading, title, roots, end, empty }: TreeGroupProps): JSX.Element | null {
  if (roots.length === 0 && empty === undefined) return null;
  return (
    <SidebarSection heading={heading} title={title} end={end}>
      {roots.length === 0 ? <span class="hint sidebar__tagsnone">{empty}</span> : <FolderTree roots={roots} />}
    </SidebarSection>
  );
}
