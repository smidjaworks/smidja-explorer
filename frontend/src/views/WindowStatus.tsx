// The status bar under every tab (board 110): the open folder's counts at
// the left on Browse, then a segment per part of the background work, each
// opening the Queue at its section, then the version. It follows the model
// server from start-up, so the bar and the Queue say what runs now.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import * as copies from "../copies";
import { t } from "../i18n";
import * as missing from "../missing";
import * as server from "../modelserver";
import { size } from "../selection";
import * as s from "../state";
import * as boot from "../boot";
import { openQueueAt, toolShown } from "../tabs";
import { StatusBar, type StatusBarItem } from "../ui";
import { isOpen as viewerOpen } from "../viewer";
import { segments, type Segment } from "./statusSegments";

/** A segment as the bar draws it: a press opens the Queue at its section, or what the segment opens. */
const itemOf = ({ section, open, ...seg }: Segment): StatusBarItem => ({
  ...seg,
  onOpen: open ?? (() => openQueueAt(section)),
});

/** The window's last line, under every tab. */
export function WindowStatus(): JSX.Element {
  useEffect(() => server.follow(), []);
  useEffect(() => copies.watch(), []);
  const browsing = !viewerOpen() && !toolShown();
  return (
    <StatusBar
      aria-label={t("bar.label")}
      start={browsing ? <Counts /> : null}
      items={segments().map(itemOf)}
      {...(boot.info.value ? { end: boot.info.value.appVersion } : {})}
    />
  );
}

/** What the open folder holds and how much of it is selected; nothing until a folder is open. */
function Counts(): JSX.Element | null {
  const folders = s.dirs().length;
  const selected = size(s.selection.value);
  if (missing.shown.value) return <MissingCounts />;
  if (!s.location.value) return null;
  return (
    <>
      {folders > 0 ? <span>{t("folders.count", { count: folders })}</span> : null}
      <span>{t("files.count", { count: s.ids.value.length })}</span>
      {selected > 0 ? <span>{t("selection.status", { count: selected })}</span> : null}
    </>
  );
}

/** While the missing files are shown: how many, how many are chosen, and that leaving them keeps nothing. */
function MissingCounts(): JSX.Element {
  const count = missing.list.value?.length ?? missing.count.value;
  return (
    <>
      <span>{t("missing.status", { count, chosen: missing.chosen.value.size })}</span>
      <span>{t("missing.keepsNothing")}</span>
    </>
  );
}
