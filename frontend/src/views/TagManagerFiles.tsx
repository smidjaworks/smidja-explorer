// The tag manager's third region (board 248), from the broad breakpoint:
// the chosen tag's files, or the files it is only suggested on, newest
// first, at the tile size of every grid, the rows read as the tiles come
// on screen (tagfiles.ts). The arrow keys move the cursor; a double click
// or Enter opens the file in the look-only viewer, as on every result
// screen; Show all opens the files view filtered by the tag. The only
// markup written here is layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import type { Tag } from "../api";
import { t } from "../i18n";
import { lookInTagFiles } from "../looks";
import { pictureProps } from "../picture";
import { shownTagName } from "../shipped";
import { showTagged } from "../tabs";
import * as tf from "../tagfiles";
import { cellWidth, size, wantsLargeAt } from "../tilesize";
import { Button, EmptyState, GridTile, Heading, SegmentedControl, VirtualGrid, type DrawnRange } from "../ui";
import { nsfwBadge } from "./nsfwLines";
import { tileAction } from "./TileFind";

/** The row a tile sits in, with the gap under it, as Review's grid. */
const rowOf = (tile: number): number => tile + 8;

export interface TagFilesProps {
  /** The chosen tag; none while no tag is chosen. */
  tag: Tag | undefined;
}

/** The region: its heading with the two sets and Show all, then the grid. */
export function TagFiles({ tag }: TagFilesProps): JSX.Element {
  useEffect(() => tf.stop, []);
  useEffect(() => tf.follow(tag?.id ?? 0), [tag?.id]);
  return (
    <section class="panel tagman__files" aria-label={t("tagman.its.title")}>
      {tag ? <FilesOf tag={tag} /> : <EmptyState plain icon="tag" title={t("tagman.its.choose")} />}
    </section>
  );
}

export interface FilesOfProps {
  tag: Tag;
}

/** The heading and the grid of one tag's files. */
function FilesOf({ tag }: FilesOfProps): JSX.Element {
  const options = [
    { value: "tagged" as const, label: t("tagman.its.tagged", { count: tag.count }) },
    { value: "suggested" as const, label: t("tagman.its.suggested", { count: tag.suggested }) },
  ];
  const end = (
    <>
      <SegmentedControl
        aria-label={t("tagman.its.which")}
        options={options}
        value={tf.which.value}
        onChange={tf.choose}
      />
      <Button size="sm" variant="plain" onClick={() => void showTagged(tag.id)}>
        {t("tagman.its.showAll")}
      </Button>
    </>
  );
  return (
    <>
      <Heading title={t("tagman.its.title")} end={end} />
      <Grid tag={tag} />
    </>
  );
}

/** Enter opens the file under the cursor in the viewer, and goes no further. */
const onEnter =
  (open: () => void) =>
  (e: KeyboardEvent): void => {
    if (e.key !== "Enter" || e.defaultPrevented) return;
    e.preventDefault();
    e.stopPropagation();
    open();
  };

/** The files, drawn only as they come on screen; with none, what is missing. */
function Grid({ tag }: FilesOfProps): JSX.Element {
  const list = tf.ids.value;
  if (list === null) return <div class="tagman__grid grid-fill" />;
  if (list.length === 0) {
    const none = tf.which.value === "tagged" ? t("tagman.its.none") : t("tagman.its.noneSuggested");
    return <EmptyState plain icon="tag" title={none} />;
  }
  const tile = size.value;
  const name = shownTagName(tag);
  const open = (id: number | undefined): void => {
    if (id !== undefined) lookInTagFiles(id, name);
  };
  const onRange = (drawn: readonly DrawnRange[]): void => tf.needRows(drawn.flatMap((d) => list.slice(d.start, d.end)));
  return (
    <div class="tagman__grid grid-fill" onKeyDown={onEnter(() => open(list[tf.cursor.value]))}>
      <VirtualGrid
        sections={[{ key: "files", items: list, cellWidth: cellWidth(tile), fixed: true, rowHeight: rowOf(tile) }]}
        listKey={`${tag.id}:${tf.which.value}`}
        itemKey={(id) => id}
        cursor={tf.cursor.value}
        onMove={(i) => (tf.cursor.value = i)}
        onRange={onRange}
        ring
        aria-label={t("tagman.its.grid", { name })}
        renderItem={(id, i) => <FileTile id={id} index={i} onOpen={() => open(id)} />}
      />
    </div>
  );
}

export interface FileTileProps {
  id: number;
  index: number;
  onOpen: () => void;
}

/** One file: its picture, loading until its row is here; a click puts the cursor on it, a double click opens it. */
function FileTile({ id, index, onOpen }: FileTileProps): JSX.Element {
  const row = tf.rowOf(id);
  const height = size.value;
  const name = row?.name ?? "";
  return (
    <div class="tagman__tile" onClick={() => (tf.cursor.value = index)}>
      <GridTile
        state={row ? "default" : "loading"}
        height={height}
        title={name}
        alt={name}
        onDblClick={onOpen}
        {...(row ? nsfwBadge(row, "") : {})}
        {...(row ? tileAction(row) : {})}
        {...pictureProps(row, wantsLargeAt(height))}
      />
    </div>
  );
}
