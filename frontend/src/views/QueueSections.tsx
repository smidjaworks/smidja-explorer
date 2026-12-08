// The Queue's sections at its left (board 110), in the sidebar's look as
// Settings has them: each jumps to its part of the one page, the part at
// the page's top is current as it scrolls, a kind of work says when it is
// held, paused, at work or has failures; Only what needs you above them
// leaves only what waits on the owner (board 137). The page's scroll, its
// jumps and its keys (Ctrl+Up, Ctrl+Down, F6) are here too. The only markup written
// here is layout.

import type { JSX, RefObject } from "preact";
import { useEffect } from "preact/hooks";
import { handle, run } from "../commands";
import { formatNumber, t } from "../i18n";
import { commandFor } from "../keymap";
import * as lines from "../queuelines";
import * as nav from "../queuenav";
import * as picks from "../queuepicks";
import * as boot from "../boot";
import { closeQueue } from "../tabs";
import { Checkbox, Heading, SidebarRow, useWindowKey } from "../ui";
import * as work from "../worknow";
import { escapeCloses, questionOpen, unpickOrClose } from "./takesKeys";
import { takeFocus } from "../ui/focus";

/** A part that is always there, not a kind of work. */
type Part = Extract<nav.Section, "summary" | "now" | "failed" | "activity" | "processed" | "worker">;

/** The parts before the kinds of work, and after them. */
const PARTS_BEFORE: readonly Part[] = ["summary", "now"];
const PARTS_AFTER: readonly Part[] = ["failed", "activity", "processed", "worker"];

/** The count beside a part's row: the files in hand now, those that failed. */
function partCount(section: Part): { count?: string; alert?: boolean } {
  if (section === "now") {
    const n = nav.inHand(work.lanes.value);
    return n > 0 ? { count: formatNumber(n) } : {};
  }
  if (section === "failed") {
    const n = lines.failedAll();
    return n > 0 ? { count: formatNumber(n), alert: true } : {};
  }
  return {};
}

/** The words beside a kind of work's row: its failures as an alert count, else held, paused or at work. */
function groupMark(group: lines.Group): { count?: string; alert?: boolean; note?: string } {
  const mark = nav.markOf(group, boot.worker.value?.state);
  if (mark.failed > 0) return { count: formatNumber(mark.failed), alert: true };
  if (mark.state === "held" || mark.state === "paused" || mark.state === "working")
    return { note: t(`queue.nav.${mark.state}`) };
  return {};
}

export interface PartRowProps {
  section: Part;
}

/** A part's row: its name and count, current while it is at the page's top. */
function PartRow({ section }: PartRowProps): JSX.Element {
  return (
    <SidebarRow
      label={t(`queue.nav.${section}`)}
      current={nav.current.value === section}
      {...partCount(section)}
      onClick={() => nav.goTo(section)}
    />
  );
}

/** The list of the Queue's sections, under Only what needs you (board 137): with it ticked, only those that wait on the owner. */
export function QueueSections(): JSX.Element {
  const worker = boot.worker.value?.state;
  const only = nav.onlyNeeds.value;
  const groups = nav.shownGroups(worker);
  return (
    <nav class="panel queue__sections" aria-label={t("queue.nav.label")}>
      <div class="queue__sections-group">
        <Checkbox checked={only} label={t("queue.onlyNeeds")} onChange={(on) => (nav.onlyNeeds.value = on)} />
      </div>
      <div class="queue__sections-group">
        {PARTS_BEFORE.filter((p) => !only || p === "summary").map((p) => (
          <PartRow key={p} section={p} />
        ))}
      </div>
      <div class="queue__sections-group">
        <Heading level={3} title={t("queue.nav.kinds")} />
        {groups.map((g) => (
          <SidebarRow
            key={g.id}
            label={t(`lines.group.${g.id}`)}
            current={nav.current.value === g.id}
            muted={nav.quiet(g)}
            {...groupMark(g)}
            onClick={() => nav.goTo(g.id)}
          />
        ))}
      </div>
      <div class="queue__sections-group">
        {PARTS_AFTER.filter((p) => nav.partShown(p, worker)).map((p) => (
          <PartRow key={p} section={p} />
        ))}
      </div>
    </nav>
  );
}

/** Each part's top, from the page's top. */
function topsIn(page: HTMLElement): nav.SectionTop[] {
  const at = page.getBoundingClientRect().top;
  const parts = Array.from(page.querySelectorAll<HTMLElement>("[data-section]"));
  return parts.flatMap((el) => {
    const section = nav.sections(boot.worker.value?.state).find((x) => x === el.dataset["section"]);
    return section ? [{ section, top: el.getBoundingClientRect().top - at }] : [];
  });
}

/** The page scrolled by a jump, not by the owner: its scroll does not choose the current part. */
let jumped = false;

/** The part at the page's top becomes current as the owner scrolls. */
export function followScroll(page: HTMLElement | null): void {
  if (!page) return;
  if (jumped) {
    jumped = false;
    return;
  }
  const top = nav.atTop(topsIn(page));
  if (top && top !== nav.current.value) nav.current.value = top;
}

/** Scrolls the page to the part asked for, its top at the page's top. */
export function useJump(page: RefObject<HTMLDivElement | null>): void {
  const wanted = nav.wanted.value;
  useEffect(() => {
    const box = page.current;
    if (!box || wanted === null) return;
    const part = box.querySelector<HTMLElement>(`[data-section="${wanted}"]`);
    if (part) {
      jumped = true;
      box.scrollTop += part.getBoundingClientRect().top - box.getBoundingClientRect().top;
    }
    nav.wanted.value = null;
  }, [wanted, page]);
}

/** F6: from the list to the page, or from the page to the current part's row. */
function switchFocus(page: HTMLElement | null): void {
  const list = document.querySelector<HTMLElement>(".queue__sections");
  if (list?.contains(document.activeElement)) {
    takeFocus(page);
    return;
  }
  takeFocus(list?.querySelector<HTMLElement>('[aria-current="page"]'));
}

/** Ctrl+Up and Ctrl+Down go to the part before or after; F6 goes between the list and the page, found by its class. */
handle("queue", {
  "section.previous": () => nav.step(-1, boot.worker.value?.state),
  "section.next": () => nav.step(1, boot.worker.value?.state),
  "section.focus": () => switchFocus(document.querySelector<HTMLElement>(".queue__page")),
});

/** Escape on the tab: the first unpicks the rows picked in either list, the next closes it (board 113, D7). */
const escape = escapeCloses(unpickOrClose(picks.clearAny, closeQueue));

/** Escape, Ctrl+Up and Ctrl+Down to the part before or after, F6 between the list and the page; not while a question is asked. */
export function useQueueKeys(page: RefObject<HTMLDivElement | null>): void {
  useWindowKey((event) => {
    escape(event);
    if (event.defaultPrevented || questionOpen()) return;
    const command = commandFor("queue", event);
    if (command === undefined) return;
    event.preventDefault();
    // The page is this Queue's own, held by its ref: F6 is given it here.
    if (command === "section.focus") switchFocus(page.current);
    else run("queue", command);
  });
}
