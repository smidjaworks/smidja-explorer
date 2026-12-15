// The Extensions tab (boards 223 to 227): its own column (Discover,
// Installed, Updates, the sources, Add from a file…, Extension settings)
// beside the view, or under the medium breakpoint the column folded into segments over
// it; an extension's page in the view's place. Opened from Tools, the
// sidebar's Extensions, Ctrl+Shift+X and every notice about extensions.
// Escape closes it; Ctrl+1, 2 and 3 go to the views; Ctrl+F finds in
// Discover; Alt+Left goes back from a page. The only markup written here
// is layout.

import type { JSX } from "preact";
import { handle, run } from "../commands";
import * as x from "../extensions";
import { showView } from "../extensionsview";
import { commandFor } from "../keymap";
import { wantFind } from "../listfind";
import * as m from "../market";
import { closeExtensions, extensionsShown, openExtensions } from "../tabs";
import { BREAK_MEDIUM, useNarrow } from "../ui";
import { cx } from "../ui/cx";
import { ExtensionDialogs } from "./ExtensionDialogs";
import { ExtensionPage } from "./ExtensionPage";
import { ExtensionRefusals } from "./ExtensionRefusals";
import { ExtensionsInstalled } from "./ExtensionsInstalled";
import { ExtensionsNav, ExtensionsSegments } from "./ExtensionsNav";
import { VersionDialogs } from "./ExtensionVersions";
import { MarketBrowse } from "./MarketBrowse";
import { MarketUpdates } from "./MarketUpdates";
import { toolKeys } from "./takesKeys";
import { ToolTab } from "./ToolTab";

/** Back from a page: an installed extension's to Installed, a listed one's to Discover. */
function back(): void {
  if (x.back()) return;
  if (m.page.value.kind === "item") void m.backToList();
}

handle("extensions", {
  discover: () => openExtensions("discover"),
  installed: () => openExtensions("installed"),
  updates: () => openExtensions("updates"),
  find: () => {
    if (m.segment.value !== "discover" || x.shown.value !== null) void showView("discover");
    wantFind();
  },
  back,
});

/** A key of the tab: its command, run. */
function onTabKey(event: KeyboardEvent): void {
  const command = commandFor("extensions", event);
  if (command === undefined) return;
  event.preventDefault();
  run("extensions", command);
}

/** Escape closes the tab; Ctrl+F is the tab's from the search too. */
const onKey = toolKeys({
  close: closeExtensions,
  act: onTabKey,
  inField: (event) => commandFor("extensions", event) === "find",
});

/** The tab over the browser while it is shown, or nothing. */
export function ExtensionsTab(): JSX.Element | null {
  return extensionsShown() ? <OpenExtensions /> : null;
}

/** Under this width the column folds into segments (board 227). */
const NARROW_PX = BREAK_MEDIUM;

/** The open tab: the column and the view, or the segments over it. */
function OpenExtensions(): JSX.Element {
  const [ref, narrow] = useNarrow<HTMLDivElement>(NARROW_PX);
  return (
    <ToolTab name="extab" onKey={onKey}>
      <div ref={ref} class={cx("extab__body", narrow && "is-narrow")}>
        {narrow ? null : <ExtensionsNav />}
        <main class="panel extab__main">
          {narrow ? <ExtensionsSegments /> : null}
          <ExtensionRefusals />
          <ExtensionsView />
        </main>
      </div>
      <ExtensionDialogs />
      <VersionDialogs />
    </ToolTab>
  );
}

/** The view shown: an installed extension's page, Discover, Installed or Updates. */
function ExtensionsView(): JSX.Element | null {
  const e = x.byId(x.shown.value);
  if (e) return <ExtensionPage key={e.id} e={e} />;
  const view = m.segment.value;
  if (view === "discover") return <MarketBrowse />;
  if (view === "updates") return <MarketUpdates />;
  return <ExtensionsInstalled />;
}
