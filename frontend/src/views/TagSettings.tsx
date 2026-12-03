// Settings › Tags (boards 59 and 89, ADR 0054): one row per kind, in the
// kind order, with whether it is among the most used of the sidebar's
// "Tags in this view" (the medium never is: it has its own section), and
// its choices for the tiles and the viewer; "Back to the defaults"; the
// tags shown first in "Tags in this view", with "Add a tag", and what
// follows them; the tags left out of the most used. Every choice is saved
// at once and is no step of undo. The only markup written here is layout.

import type { JSX } from "preact";
import { useEffect, useRef, useState } from "preact/hooks";
import type { TagKind } from "../api";
import { t } from "../i18n";
import { KINDS } from "../kinds";
import * as show from "../tagdisplay";
import * as tagging from "../tagging";
import {
  Button,
  Checkbox,
  Chip,
  Heading,
  SegmentedControl,
  Table,
  type Point,
  type TableColumn,
  type TableRow,
} from "../ui";
import { FillChoice, PinPopover, under } from "./ChooseTags";
import { kindName } from "./kindText";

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
      <LeftOutTags />
    </section>
  );
}

export interface KindTableProps {
  display: show.Display;
}

/**
 * Kind, sidebar, tiles and viewer (board 68): a table of settings, the kinds
 * in their fixed order and nothing sorts. The choices' columns as wide as
 * their widest choice, the same in every row.
 */
const kindColumns = (): readonly TableColumn<"kind" | "sidebar" | "tiles" | "viewer">[] => [
  { key: "kind", label: t("settings.tags.head.kind"), width: "140px" },
  { key: "sidebar", label: t("settings.tags.head.sidebar"), width: "max-content" },
  { key: "tiles", label: t("settings.tags.head.tiles"), width: "300px" },
  { key: "viewer", label: t("settings.tags.head.viewer"), width: "max-content" },
];

export interface SidebarCheckProps {
  kind: TagKind;
}

/** Whether a kind is among the most used of the sidebar, saved at once; Choose tags shows the same. */
function SidebarCheck({ kind }: SidebarCheckProps): JSX.Element {
  return (
    <Checkbox
      aria-label={t("settings.tags.sidebarOf", { kind: kindName(kind) })}
      checked={show.amongMostUsed(show.display(), kind)}
      onChange={(on) => void show.setAmongMostUsed(kind, on)}
    />
  );
}

/** One kind as a row: its name and the choices of the sidebar, the tiles and the viewer. */
const kindRow =
  (display: show.Display) =>
  (kind: TagKind): TableRow => {
    const choice = display[kind];
    const name = kindName(kind);
    return {
      key: kind,
      cells: [
        name,
        { text: kind === "medium" ? "" : <SidebarCheck kind={kind} /> },
        {
          text: (
            <SegmentedControl
              aria-label={t("settings.tags.tilesOf", { kind: name })}
              options={show.TILE_SHOWS.map((value) => ({ value, label: t(`settings.tags.tiles.${value}`) }))}
              value={choice.tiles}
              onChange={(tiles) => void show.setKind(kind, { tiles })}
            />
          ),
        },
        {
          text: (
            <SegmentedControl
              aria-label={t("settings.tags.viewerOf", { kind: name })}
              options={show.VIEWER_SHOWS.map((value) => ({ value, label: t(`settings.tags.viewer.${value}`) }))}
              value={choice.viewer}
              onChange={(viewer) => void show.setKind(kind, { viewer })}
            />
          ),
        },
      ],
    };
  };

/** Brings the asked kind's row into sight and focuses its first choice when the sidebar asked for it. */
function useFocusAsked(): { current: HTMLDivElement | null } {
  const table = useRef<HTMLDivElement>(null);
  const asked = show.focusKind.value;
  useEffect(() => {
    if (asked === null) return;
    const row = table.current?.querySelector<HTMLElement>(`[data-row="${KINDS.indexOf(asked)}"]`);
    row?.scrollIntoView({ block: "center" });
    row?.querySelector<HTMLElement>("input, button")?.focus();
    show.focusKind.value = null;
  }, [asked]);
  return table;
}

/** The header and one row per kind, as a Table. */
function KindTable({ display }: KindTableProps): JSX.Element {
  const table = useFocusAsked();
  return (
    <div class="tagshow" ref={table}>
      <Table aria-label={t("settings.tags.table")} columns={kindColumns()} rows={KINDS} draw={kindRow(display)} />
    </div>
  );
}

/** The tags shown first as chips, each with its cross, "Add a tag", and what follows them. */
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
      <div class="tagshow__fill">
        <span>{t("tags.choose.then")}</span>
        <FillChoice />
      </div>
      {at ? <PinPopover at={at} onClose={() => setAt(null)} /> : null}
    </div>
  );
}

/** The tags left out of the most used as chips, each with its cross to take it back; nothing while none is. */
function LeftOutTags(): JSX.Element | null {
  const out = show.leftOut().flatMap((id) => tagging.tagById(id) ?? []);
  if (out.length === 0) return null;
  return (
    <div class="tagshow__pins">
      <Heading title={t("settings.tags.out")} count={t("settings.tags.pinned.count", { count: out.length })}>
        {t("settings.tags.out.lead")}
      </Heading>
      <div class="settings__chips">
        {out.map((tag) => (
          <Chip
            key={tag.id}
            onRemove={() => void show.toggleLeftOut(tag.id)}
            removeLabel={t("settings.tags.out.back", { name: tag.name })}
          >
            {tag.name}
          </Chip>
        ))}
      </div>
    </div>
  );
}
