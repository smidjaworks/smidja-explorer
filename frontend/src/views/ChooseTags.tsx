// "Choose tags" (board 89): a popover opened from the menu of the
// sidebar's "Tags in this view" to find tags and add them to those shown
// first, take them off with their cross or put them in order (a
// ReorderList: a drag with its drop line, or Ctrl+Shift+Up and Down as on a
// pin, board 100); to say what follows them
// (the most used here, or nothing); and to tick the kinds among the most
// used. The medium is not offered: it has its own section. The same
// choices as Settings › Tags, nearer at hand; each takes effect at once and
// is kept. "Add a tag" in Settings is its first part alone. The only markup
// written here is layout.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import type { TagKind } from "../api";
import { t } from "../i18n";
import { KIND_ICONS, kindOf, kindOrder } from "../kinds";
import { openSettingsAt } from "../tabs";
import * as show from "../tagdisplay";
import * as tagging from "../tagging";
import {
  Button,
  COLUMN_LG,
  COLUMN_MD,
  Checkbox,
  Field,
  Heading,
  Icon,
  Popover,
  ReorderList,
  SegmentedControl,
  type Point,
} from "../ui";
import { kindName } from "./kindText";
import { shownTagName } from "../shipped";

/** Opens Settings › Tags at a kind's row: the row is brought into sight and its first choice focused. */
export function openKindSettings(kind: TagKind | null): void {
  show.focusKind.value = kind;
  openSettingsAt("tags");
}

/** The kinds that can be among the most used, in the kind order: every one but the medium. */
export const listedKinds = (): TagKind[] => kindOrder().filter((k) => k !== "medium");

/** How many tags the find lists. */
const FOUND = 6;

/** A field to find a tag by its name or another name, and the tags found, ticked to show them first. */
function TagFinder(): JSX.Element {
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
            <Checkbox
              key={tag.id}
              label={shownTagName(tag)}
              checked={false}
              onChange={() => void show.togglePin(tag.id)}
            />
          ))}
        </div>
      )}
    </>
  );
}

export interface ShownFirstProps {
  /** Shown with no tag chosen; leave out to draw nothing then. */
  empty?: string;
}

/**
 * The tags shown first, in their order (board 100, Q5): a ReorderList under
 * "Shown first", each tag with its kind's icon and its cross; a drag or
 * Ctrl+Shift+Up and Down moves one. Settings › Tags shows the same.
 */
export function ShownFirst({ empty }: ShownFirstProps): JSX.Element | null {
  const tags = show.pinned().flatMap((id) => tagging.tagById(id) ?? []);
  if (tags.length === 0 && empty === undefined) return null;
  return (
    <ReorderList
      aria-label={t("tags.shownFirst")}
      items={tags.map((tag) => ({ key: tag.id, label: shownTagName(tag), icon: KIND_ICONS[kindOf(tag.type)] }))}
      onMove={(tag, to) => void show.movePinnedTo(tag, to)}
      onRemove={(tag) => void show.togglePin(tag)}
      removeLabel={(name) => t("settings.tags.unpin", { name })}
      moveHint={t("tags.shownFirst.order")}
      {...(empty !== undefined ? { empty } : {})}
    />
  );
}

/** The chosen tags under their heading; nothing while none is chosen. */
function ChosenTags(): JSX.Element | null {
  if (show.pinned().length === 0) return null;
  return (
    <>
      <Heading level={3} flush title={t("tags.shownFirst")} />
      <ShownFirst />
    </>
  );
}

/** What follows the chosen tags, saved at once; Settings › Tags shows the same. */
export function FillChoice(): JSX.Element {
  return (
    <SegmentedControl
      aria-label={t("tags.choose.then.label")}
      options={[
        { value: "top", label: t("tags.choose.then.top", { count: show.MOST_USED }) },
        { value: "none", label: t("tags.choose.then.none") },
      ]}
      value={show.fill()}
      onChange={(next) => void show.setFill(next)}
    />
  );
}

export interface KindCheckProps {
  kind: TagKind;
}

/** Whether a kind is among the most used, with its icon and name, saved at once; Settings › Tags shows the same. */
export function KindCheck({ kind }: KindCheckProps): JSX.Element {
  return (
    <Checkbox
      aria-label={t("settings.tags.sidebarOf", { kind: kindName(kind) })}
      checked={show.amongMostUsed(show.display(), kind)}
      onChange={(on) => void show.setAmongMostUsed(kind, on)}
    >
      <span class="choosetags__kindname">
        <Icon name={KIND_ICONS[kind]} />
        {kindName(kind)}
      </span>
    </Checkbox>
  );
}

/** Each kind but the medium, ticked when among the most used. */
function KindChecks(): JSX.Element {
  return (
    <>
      <Heading level={3} flush title={t("tags.choose.kinds")} />
      <div class="choosetags__kinds">
        {listedKinds().map((kind) => (
          <KindCheck key={kind} kind={kind} />
        ))}
      </div>
      <span class="hint">{t("tags.choose.medium")}</span>
    </>
  );
}

export interface ChooseTagsPopoverProps {
  at: Point;
  onClose: () => void;
}

/** "Choose tags": what comes first, what fills the rest, and the way to Settings › Tags. */
export function ChooseTagsPopover({ at, onClose }: ChooseTagsPopoverProps): JSX.Element {
  const more = (): void => {
    onClose();
    openKindSettings(null);
  };
  const footer = (
    <Button size="sm" variant="plain" onClick={more}>
      {t("tags.choose.more")}
    </Button>
  );
  return (
    <Popover
      title={t("tags.choose.title")}
      width={COLUMN_LG}
      at={at}
      onClose={onClose}
      closeLabel={t("tags.choose.close")}
      footer={footer}
      autoFocus
    >
      <div class="choosetags">
        <TagFinder />
        <ChosenTags />
        <Heading level={3} flush title={t("tags.choose.then")} />
        <FillChoice />
        <KindChecks />
      </div>
    </Popover>
  );
}

/** "Add a tag" in Settings › Tags: the find alone. */
export function PinPopover({ at, onClose }: ChooseTagsPopoverProps): JSX.Element {
  return (
    <Popover
      title={t("tags.pin.title")}
      width={COLUMN_MD}
      at={at}
      onClose={onClose}
      closeLabel={t("tags.choose.close")}
      autoFocus
    >
      <div class="choosetags">
        <TagFinder />
      </div>
    </Popover>
  );
}
