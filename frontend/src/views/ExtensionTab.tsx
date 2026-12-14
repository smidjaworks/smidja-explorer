// An extension's tool tab (board 197): a tab of kind extension holding the
// view of one of its tab places, asked of its tool when the tab is shown
// and forgotten when it is left, in its frame at level 2 with its own edge,
// at most measure wide, or as wide as the tab when its first block is an
// image or a table (board 197, D3). Escape closes it, as any tool tab. Its extension
// switched off, the tab stays in the Off state; removed, its tab closes, pinned too.
// The only markup written here is layout.

import { useEffect } from "preact/hooks";
import type { JSX } from "preact";
import type { Extension, ExtensionPlace } from "../api";
import * as x from "../extensions";
import { placeTitle, shownFor, tabPlace, widensTab } from "../extensionshown";
import * as tabs from "../tabs";
import { cx } from "../ui/cx";
import { ExtensionShownFrame } from "./ExtensionShownFrame";
import { toolKeys } from "./takesKeys";
import { ToolTab } from "./ToolTab";

/** The extension's tab in front, or nothing. */
export function ExtensionTab(): JSX.Element | null {
  const id = tabs.extensionTabShown();
  const tab = tabs.activeTab();
  const on = tab ? tabs.extensionTabOf(tab) : null;
  if (id === undefined || !on) return null;
  return <OpenExtensionTab key={tab?.path} tab={id} on={on} />;
}

export interface OpenExtensionTabProps {
  tab: number;
  on: tabs.ExtensionTabOf;
}

/** The tab of a place: closed, pinned or not, once the list, read, lacks its extension or place. */
function OpenExtensionTab({ tab, on }: OpenExtensionTabProps): JSX.Element | null {
  const list = x.list.value;
  const found = list ? tabPlace(list.extensions, on) : undefined;
  useEffect(() => {
    if (list && !found) tabs.drop(tab);
  }, [list, found, tab]);
  if (!found) return null;
  return <ExtensionTabPlace e={found.e} place={found.place} aim={on.aim} tab={tab} />;
}

export interface ExtensionTabPlaceProps {
  e: Extension;
  place: ExtensionPlace;
  aim: string;
  tab: number;
}

/** The place's view in the tab, asked while it is shown. */
function ExtensionTabPlace({ e, place, aim, tab }: ExtensionTabPlaceProps): JSX.Element {
  const shown = shownFor("tab", e, place, aim);
  useEffect(() => {
    shown.show("shown");
    return () => shown.hide();
  }, [shown]);
  return (
    <ToolTab name="exttab" onKey={toolKeys({ close: () => tabs.close(tab) })}>
      <section class={cx("panel", "exttab__panel", widensTab(shown.place.shown.value?.view) && "exttab__panel--wide")}>
        <ExtensionShownFrame shown={shown} e={e} title={placeTitle(place)} />
      </section>
    </ToolTab>
  );
}
