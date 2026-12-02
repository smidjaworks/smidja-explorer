// "Choose tags" (board 59, variant 2): a popover beside the sidebar's
// "Tags in this view" to find and pin tags, untick the pinned ones, and
// set what the sidebar lists of each kind (All, Pinned only, Off); the same
// choices as Settings › Tags, nearer at hand. "Pin a tag" in Settings is its first part alone. The only
// markup written here is layout.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import type { TagKind } from "../api";
import { t } from "../i18n";
import { KINDS } from "../kinds";
import * as set from "../settings";
import { openSettings } from "../tabs";
import * as show from "../tagdisplay";
import * as tagging from "../tagging";
import { Button, Checkbox, Field, Heading, Popover, SegmentedControl, type Point } from "../ui";
import { kindName } from "./kindText";

/** Where a popover opens: under the element, at its left edge; null without one. */
export function under(el: Element | null): Point | null {
  if (!el) return null;
  const box = el.getBoundingClientRect();
  return { x: box.left, y: box.bottom + 4 };
}

/** Opens Settings › Tags at a kind's row: the row is brought into sight and its first choice focused. */
export function openKindSettings(kind: TagKind | null): void {
  set.section.value = "tags";
  show.focusKind.value = kind;
  openSettings();
}

/** How many tags the find lists. */
const FOUND = 6;

/** A field to find a tag by its name or another name, and the tags found, ticked to pin them. */
function PinFinder(): JSX.Element {
  const [text, setText] = useState("");
  const found = tagging.offered(text, tagging.vocabulary.value, new Set(show.pinned()), FOUND);
  return (
    <>
      <Field
        search
        aria-label={t("tags.choose.find")}
        placeholder={t("tags.choose.find")}
        value={text}
        onChange={setText}
      />
      {text.trim() === "" ? null : (
        <div class="choosetags__list" role="group" aria-label={t("tags.choose.found")}>
          {found.length === 0 ? <span class="hint">{t("tags.choose.none")}</span> : null}
          {found.map((tag) => (
            <Checkbox key={tag.id} label={tag.name} checked={false} onChange={() => void show.togglePin(tag.id)} />
          ))}
        </div>
      )}
    </>
  );
}

/** The pinned tags, ticked: unticking one unpins it. */
function PinnedChecks(): JSX.Element | null {
  const pins = show.pinned().flatMap((id) => tagging.tagById(id) ?? []);
  if (pins.length === 0) return null;
  return (
    <>
      <Heading level={3} title={t("tags.choose.pinned")} />
      <div class="choosetags__list">
        {pins.map((tag) => (
          <Checkbox key={tag.id} label={tag.name} checked onChange={() => void show.togglePin(tag.id)} />
        ))}
      </div>
    </>
  );
}

export interface SidebarChoiceProps {
  kind: TagKind;
  value: show.SidebarShow;
}

/** What the sidebar lists of a kind: All, Pinned only or Off, saved at once; Settings › Tags and Choose tags show the same. */
export function SidebarChoice({ kind, value }: SidebarChoiceProps): JSX.Element {
  return (
    <SegmentedControl
      aria-label={t("settings.tags.sidebarOf", { kind: kindName(kind) })}
      options={show.SIDEBAR_SHOWS.map((v) => ({ value: v, label: t(`settings.tags.sidebar.${v}`) }))}
      value={value}
      onChange={(sidebar) => void show.setKind(kind, { sidebar })}
    />
  );
}

/** Each kind with its choice for the sidebar, as in Settings › Tags. */
function KindChoices(): JSX.Element {
  const d = show.display();
  return (
    <>
      <Heading level={3} title={t("tags.choose.kinds")} />
      <div class="choosetags__kinds">
        {KINDS.map((kind) => (
          <div key={kind} class="choosetags__kind">
            <span>{kindName(kind)}</span>
            <SidebarChoice kind={kind} value={d[kind].sidebar} />
          </div>
        ))}
      </div>
    </>
  );
}

export interface ChooseTagsPopoverProps {
  at: Point;
  onClose: () => void;
}

/** "Choose tags": what to pin, what the sidebar lists of each kind, and the way to Settings › Tags. */
export function ChooseTagsPopover({ at, onClose }: ChooseTagsPopoverProps): JSX.Element {
  const more = (): void => {
    onClose();
    openKindSettings(null);
  };
  return (
    <Popover
      title={t("tags.choose.title")}
      width={400}
      at={at}
      onClose={onClose}
      closeLabel={t("tags.choose.close")}
      autoFocus
    >
      <div class="choosetags">
        <PinFinder />
        <PinnedChecks />
        <KindChoices />
        <span>
          <Button size="sm" variant="plain" onClick={more}>
            {t("tags.choose.more")}
          </Button>
        </span>
      </div>
    </Popover>
  );
}

/** "Pin a tag" in Settings › Tags: the find alone. */
export function PinPopover({ at, onClose }: ChooseTagsPopoverProps): JSX.Element {
  return (
    <Popover
      title={t("tags.pin.title")}
      width={320}
      at={at}
      onClose={onClose}
      closeLabel={t("tags.choose.close")}
      autoFocus
    >
      <div class="choosetags">
        <PinFinder />
      </div>
    </Popover>
  );
}
