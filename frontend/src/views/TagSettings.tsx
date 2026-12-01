// Settings › Tags (board 59, ADR 0054): one row per kind, in the kind
// order, with its switch for the sidebar and its choices for the tiles and
// the viewer; "Back to the defaults"; and the tags pinned to the top of
// "Tags in this view", with "Pin a tag". Every choice is saved at once and
// is no step of undo. The only markup written here is layout.

import type { JSX } from "preact";
import { useEffect, useRef, useState } from "preact/hooks";
import type { TagKind } from "../api";
import { t } from "../i18n";
import { KINDS } from "../kinds";
import * as show from "../tagdisplay";
import * as tagging from "../tagging";
import { Button, Chip, Heading, ListRow, SegmentedControl, Switch, type ListCell, type Point } from "../ui";
import { PinPopover, under } from "./ChooseTags";
import { kindName } from "./kindText";

/** Kind, sidebar, tiles and viewer: the header and every row share them (board 59); the viewer's choice as wide as it is. */
const COLUMNS = "160px 120px 300px max-content";

/** The section: the table of kinds and the pinned tags. */
export function TagsSection(): JSX.Element {
  const d = show.display();
  return (
    <section class="settings__section settings__section--wide tagshow__section">
      <div class="settings__head">
        <Heading level={1} title={t("settings.section.tags")}>
          {t("settings.tags.lead")}
        </Heading>
        <Button variant="quiet" disabled={show.isDefault(d)} onClick={() => void show.resetDefaults()}>
          {t("settings.tags.reset")}
        </Button>
      </div>
      <KindTable display={d} />
      <p class="hint tagshow__hint">{t("settings.tags.hint")}</p>
      <PinnedTags />
    </section>
  );
}

export interface KindTableProps {
  display: show.Display;
}

/** The header and one row per kind. */
function KindTable({ display }: KindTableProps): JSX.Element {
  const head: ListCell[] = [
    { text: t("settings.tags.head.kind") },
    { text: t("settings.tags.head.sidebar") },
    { text: t("settings.tags.head.tiles") },
    { text: t("settings.tags.head.viewer") },
  ];
  return (
    <div class="tagshow" role="table" aria-label={t("settings.tags.table")}>
      <ListRow header columns={COLUMNS} cells={head} />
      {KINDS.map((kind) => (
        <KindRow key={kind} kind={kind} choice={display[kind]} />
      ))}
    </div>
  );
}

export interface KindRowProps {
  kind: TagKind;
  choice: show.KindShow;
}

/** Brings the row into sight and focuses its switch when the sidebar asked for this kind's row. */
function useFocusAsked(kind: TagKind): { current: HTMLDivElement | null } {
  const row = useRef<HTMLDivElement>(null);
  const asked = show.focusKind.value === kind;
  useEffect(() => {
    if (!asked) return;
    row.current?.scrollIntoView({ block: "center" });
    row.current?.querySelector<HTMLElement>("input, button")?.focus();
    show.focusKind.value = null;
  }, [asked]);
  return row;
}

/** One kind: its name, the sidebar's switch, and the choices of the tiles and the viewer. */
function KindRow({ kind, choice }: KindRowProps): JSX.Element {
  const row = useFocusAsked(kind);
  const name = kindName(kind);
  return (
    <div class="tagshow__row" role="row" ref={row} data-kind={kind} style={{ gridTemplateColumns: COLUMNS }}>
      <span class="tagshow__kind" role="cell">
        {name}
      </span>
      <span role="cell">
        <Switch
          aria-label={t("settings.tags.sidebarOf", { kind: name })}
          checked={choice.sidebar}
          onChange={(on) => void show.setKind(kind, { sidebar: on })}
        />
      </span>
      <span role="cell">
        <SegmentedControl
          aria-label={t("settings.tags.tilesOf", { kind: name })}
          options={show.TILE_SHOWS.map((value) => ({ value, label: t(`settings.tags.tiles.${value}`) }))}
          value={choice.tiles}
          onChange={(tiles) => void show.setKind(kind, { tiles })}
        />
      </span>
      <span role="cell">
        <SegmentedControl
          aria-label={t("settings.tags.viewerOf", { kind: name })}
          options={show.VIEWER_SHOWS.map((value) => ({ value, label: t(`settings.tags.viewer.${value}`) }))}
          value={choice.viewer}
          onChange={(viewer) => void show.setKind(kind, { viewer })}
        />
      </span>
    </div>
  );
}

/** The pinned tags as chips, each with its cross, and "Pin a tag". */
function PinnedTags(): JSX.Element {
  const [at, setAt] = useState<Point | null>(null);
  const anchor = useRef<HTMLSpanElement>(null);
  const pins = show.pinned().flatMap((id) => tagging.tagById(id) ?? []);
  return (
    <div class="tagshow__pins">
      <Heading title={t("settings.tags.pinned")} count={t("settings.tags.pinned.count", { count: pins.length })}>
        {t("settings.tags.pinned.lead")}
      </Heading>
      <div class="settings__chips">
        {pins.map((tag) => (
          <Chip
            key={tag.id}
            onRemove={() => void show.togglePin(tag.id)}
            removeLabel={t("settings.tags.unpin", { name: tag.name })}
          >
            {tag.name}
          </Chip>
        ))}
        <span ref={anchor}>
          <Button size="sm" variant="plain" icon="plus" onClick={() => setAt(under(anchor.current))}>
            {t("settings.tags.pin")}
          </Button>
        </span>
      </div>
      {at ? <PinPopover at={at} onClose={() => setAt(null)} /> : null}
    </div>
  );
}
