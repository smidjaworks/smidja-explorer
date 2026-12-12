// The status bar under every tab (board 110): the open folder's counts at
// the left on Browse, then that NSFW files are hidden while they are
// (board 233), then a segment per part of the background work, each
// opening the Queue at its section, then the version. It follows the model
// server from start-up, so the bar and the Queue say what runs now.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import * as copies from "../copies";
import { t } from "../i18n";
import * as missing from "../missing";
import * as server from "../modelserver";
import * as hiding from "../nsfwhiding";
import { shown } from "../nsfwshown";
import { size } from "../selection";
import * as s from "../state";
import * as boot from "../boot";
import { openQueueAt, toolShown } from "../tabs";
import { Button, Popover, StatusBar, type StatusBarItem } from "../ui";
import { isOpen as viewerOpen } from "../viewer";
import { segments, type Segment } from "./statusSegments";

/** The width of what the NSFW part opens (board 233). */
const ABOUT_WIDTH = 320;

/** A segment as the bar draws it: a press opens the Queue at its section, or what the segment opens. */
const itemOf = ({ section, open, ...seg }: Segment): StatusBarItem => ({
  ...seg,
  onOpen: open ?? (() => openQueueAt(section)),
});

/** NSFW files are hidden (board 233): said first, in every tab, for as long as they are; a press opens what that means. */
const hiddenItem = (): StatusBarItem => ({
  key: "nsfw",
  tone: "idle",
  label: t("nsfw.hidden"),
  title: t("nsfw.hidden.title"),
  onOpen: (button) => hiding.toggleAbout(button),
});

/** What the status bar's part opens (board 233, 2): what is hidden, and the button that shows it. */
function AboutHidden(): JSX.Element | null {
  const at = hiding.about.value;
  if (!at || shown()) return null;
  return (
    <Popover
      title={t("nsfw.hidden")}
      width={ABOUT_WIDTH}
      at={at}
      above
      autoFocus
      onClose={hiding.closeAbout}
      closeLabel={t("nsfw.hidden.close")}
      footer={
        <Button size="sm" variant="primary" onClick={hiding.show}>
          {t("nsfw.show")}
        </Button>
      }
    >
      {t("nsfw.hidden.text")}
    </Popover>
  );
}

/** The window's last line, under every tab. */
export function WindowStatus(): JSX.Element {
  useEffect(() => server.follow(), []);
  useEffect(() => copies.watch(), []);
  const browsing = !viewerOpen() && !toolShown();
  return (
    <>
      <StatusBar
        aria-label={t("bar.label")}
        start={browsing ? <Counts /> : null}
        items={[...(shown() ? [] : [hiddenItem()]), ...segments().map(itemOf)]}
        {...(boot.info.value ? { end: boot.info.value.appVersion } : {})}
      />
      <AboutHidden />
    </>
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
