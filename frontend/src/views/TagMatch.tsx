// "Images for a tag" (board 27, phase 4): a tab of its own, on demand. The
// heading says what the images were ranked by; a banner says when image
// similarity, or the face models for a person recognised by face, have not
// read every image, or the tag can be found by neither description nor
// examples. The images, most alike first, with their score, and the face
// that matched when ranked by faces;
// under the heading, the description model's check of them (board 91);
// each tile has its tick, a click ticks it, and the keys are Review's files'
// (board 113, D5): the arrows move the cursor, Space ticks, Shift and an
// arrow runs, Ctrl+A ticks all, Enter opens, A confirms and R rejects. The
// bar confirms or rejects the tag on those ticked, as Review (board 134);
// "Find images like these" comes first on it, Clear last, and each picture
// has Find similar on its tile, in its menu and with Shift+S (board 71).
// A double click, Enter or Open shows a picture in the look-only viewer over
// the tab (board 57). Escape unticks, then closes it. The tiles take the one
// tile size, so Ctrl+ and Ctrl- step it here too (board 66). The only markup written here is layout.

import type { JSX } from "preact";
import type { FaceBox, FileRow, TagMatches } from "../api";
import { enabled, handle, run } from "../commands";
import { findSimilarOf } from "../findsimilar";
import { formatNumber, formatPercent, t } from "../i18n";
import { commandFor } from "../keymap";
import { pictureProps } from "../picture";
import { showMenu } from "../picturemenu";
import { pointOf } from "../ui";
import { lookInTagMatch } from "../looks";
import { closeTagMatch, tagMatchShown } from "../tabs";
import * as tagging from "../tagging";
import * as tm from "../tagmatch";
import { Banner, Button, GridTile, Heading, SelectionBar, TabState, VirtualGrid } from "../ui";
import { MatchedFace } from "./MatchedFace";
import { NsfwHidden } from "./NsfwHidden";
import { Problem } from "./Problem";
import { NeedsModel, ToolFailed, ToolState, ToolTab } from "./ToolTab";
import { pressesButton, toolKeys, unpickOrClose } from "./takesKeys";
import { tileAction } from "./TileFind";
import { TagCheck } from "./TagCheck";
import { shownTagName } from "../shipped";
import { GAP, cellWidth, size, wantsLargeAt } from "../tilesize";

/** The row a tile sits in: its picture's height with the gap under it (board 66). */
const rowOf = (tile: number): number => tile + GAP;

/** Those ticked, else the file under the cursor: what Shift+S finds similar to (board 71). */
function similarRows(): FileRow[] {
  const ticked = tm.pickedRows();
  const at = tm.cursorRow();
  return ticked.length > 0 ? ticked : at ? [at] : [];
}

/** The cursor is on a file. */
const onFile = (): boolean => tm.cursorRow() !== undefined;

/** Opens a picture found in the look-only viewer over the tab (board 57): Back and Escape return here. */
const openOver = (id: number): void => lookInTagMatch(id, tagging.shownNameOf(tm.tag.value));

/** A or R: the tag confirmed or rejected on those ticked, else the file under the cursor; not offered with none. */
const answer = (act: tm.Act): { run: () => void; enabled: () => boolean } => ({
  run: () => void tm.answerTicked(act, tagging.shownNameOf(tm.tag.value)),
  enabled: () => tm.answerable().length > 0,
});

/** What each key does; one that is not offered has nothing to act on, and its key goes on. */
handle("tagMatch", {
  tick: { run: tm.toggleCursor, enabled: onFile },
  tickAll: () => tm.pickAll(true),
  confirm: answer("confirm"),
  reject: answer("reject"),
  open: {
    run: () => {
      const at = tm.cursorRow();
      if (at) openOver(at.id);
    },
    enabled: onFile,
  },
  similar: {
    run: () => {
      const rows = similarRows();
      if (rows.length > 0) void findSimilarOf(rows);
    },
    enabled: () => similarRows().length > 0,
  },
});

/** A key of the tab, used only when its command had something to act on. Space and Enter on a button are the button's. */
function onTagMatchKey(event: KeyboardEvent): void {
  const command = commandFor("tagMatch", event);
  if (command === undefined || !enabled("tagMatch", command)) return;
  if (pressesButton(event)) return;
  event.preventDefault();
  run("tagMatch", command);
}

/** Escape unticks, then closes the tab; Space, Ctrl+A, Enter and Shift+S as the key map says. */
const onKey = toolKeys({ close: unpickOrClose(tm.unpick, closeTagMatch), tiles: true, act: onTagMatchKey });

/** The tab over the browser while it is shown, or nothing. */
export function TagMatch(): JSX.Element | null {
  return tagMatchShown() ? <OpenTagMatch /> : null;
}

/** The open tab. It takes the keyboard while it is open and gives it back after. */
function OpenTagMatch(): JSX.Element {
  return (
    <ToolTab name="tagmatch" onKey={onKey}>
      <Problem />
      <Body />
    </ToolTab>
  );
}

/** What the images were ranked by, in words. */
function rankedBy(from: string): "tagmatch.by.faces" | "tagmatch.by.examples" | "tagmatch.by.description" {
  if (from === "faces") return "tagmatch.by.faces";
  return from === "examples" ? "tagmatch.by.examples" : "tagmatch.by.description";
}

export interface UnreadProps {
  found: TagMatches;
  /** The tag's name, as shown. */
  name: string;
}

/** That the models have not read every image yet, so more may be found; nothing once they have. */
function Unread({ found, name }: UnreadProps): JSX.Element | null {
  if (found.looking > 0) return <Banner>{t("person.banner.looking", { count: found.looking, name })}</Banner>;
  if (!tm.partly(found)) return null;
  return (
    <Banner tone="warn">
      {t("tagmatch.partly", { embedded: formatNumber(found.embedded), images: formatNumber(found.images) })}
    </Banner>
  );
}

/** While the images are looked for, why none can be, or the images. */
function Body(): JSX.Element {
  const problem = tm.problem.value;
  if (problem) return <Refused problem={problem} />;
  const found = tm.found.value;
  if (!found) return <ToolState title={t("tagmatch.reading")} />;
  const name = tagging.shownNameOf(tm.tag.value);
  return (
    <div class="panel tagmatch__body">
      <Heading title={t("tagmatch.title", { name })} count={t("tagmatch.count", { count: found.files.length })}>
        {t(rankedBy(found.from))}
      </Heading>
      <TagCheck tag={tm.tag.value} name={name} />
      <Unread found={found} name={name} />
      {found.files.length === 0 ? (
        <TabState state="empty" icon="search" title={t("tagmatch.none")}>
          <NsfwHidden />
          {t(found.from === "faces" ? "tagmatch.noneFaces" : "tagmatch.noneBody")}
        </TabState>
      ) : (
        <Images found={found} />
      )}
      <Picked name={name} />
    </div>
  );
}

export interface RefusedProps {
  problem: "no_embedder" | "not_described" | "failed";
}

/** Why no image can be found: no description, no image similarity model, or a failure. */
function Refused({ problem }: RefusedProps): JSX.Element {
  const tag = tagging.tagById(tm.tag.value);
  if (problem === "not_described" && tag) {
    return (
      <div class="panel tagmatch__body">
        <Banner action={t("tagmatch.describe")} onAction={() => tagging.describe(tag)}>
          {t("tagmatch.notDescribed", { name: shownTagName(tag) })}
        </Banner>
      </div>
    );
  }
  if (problem === "no_embedder") {
    return (
      <NeedsModel title={t("tagmatch.needs")} cardTitle={t("tagmatch.needsCard")}>
        {t("tabstate.needsModel")}
      </NeedsModel>
    );
  }
  return <ToolFailed title={t("tagmatch.failed")} error={tm.failure.value} onRetry={() => void tm.again()} />;
}

export interface ImagesProps {
  found: TagMatches;
}

/** The images, most alike first, each with its score and, ranked by faces, the face that matched. */
function Images({ found }: ImagesProps): JSX.Element {
  const rows = found.files.map((f, i) => ({ file: f, score: found.similarity[i] ?? 0, face: found.faces[i] }));
  const tile = size.value;
  return (
    <div class="tagmatch__files">
      <VirtualGrid
        sections={[{ key: "found", items: rows, cellWidth: cellWidth(tile), fixed: true, rowHeight: rowOf(tile) }]}
        listKey={tm.tag.value}
        itemKey={(r) => r.file.id}
        cursor={tm.cursor.value}
        onMove={(i, e) => tm.moveTo(i, e.shiftKey)}
        ring
        aria-label={t("tagmatch.grid", { name: tagging.shownNameOf(tm.tag.value) })}
        renderItem={(r, i) => <Tile file={r.file} score={r.score} face={r.face} at={i} />}
      />
    </div>
  );
}

export interface TileProps {
  file: FileRow;
  score: number;
  /** The face that matched, when the images are ranked by faces. */
  face: FaceBox | undefined;
  /** Its place in the list. */
  at: number;
}

/** The menu of a picture found (board 71): the first three lines, then Confirm and Reject the tag; on a picked file, for all picked. */
function openMenu(e: MouseEvent, file: FileRow): void {
  e.preventDefault();
  const rows = tm.menuFiles(file);
  const name = tagging.shownNameOf(tm.tag.value);
  const own = [
    { value: "confirm", label: t("tagmatch.confirm", { name }) },
    { value: "reject", label: t("tagmatch.reject", { name }) },
  ];
  const onOwn = (value: string): void =>
    void tm.answer(
      value === "reject" ? "reject" : "confirm",
      rows.map((r) => r.id),
      name,
    );
  showMenu({ at: pointOf(e), screen: "tagMatch", rows, open: () => openOver(file.id), own, onOwn });
}

/** A click on a tile's box ticks as a click on the tile does, once: the tile's own click does not follow. */
function boxClick(at: number): (e: MouseEvent) => void {
  return (e) => {
    e.stopPropagation();
    e.preventDefault();
    tm.click(at, e);
  };
}

/**
 * One image with its tick at the top left: a click ticks it or unticks it, with Shift every image from
 * the one ticked last takes its tick; the cursor goes there; a double click opens it in the viewer; Find
 * similar on its tile.
 */
function Tile({ file, score, face, at }: TileProps): JSX.Element {
  const height = size.value;
  const picture = pictureProps(file, wantsLargeAt(height));
  const ticked = tm.picked.value.has(file.id);
  return (
    <div
      class="review__tile"
      data-file={file.id}
      onClick={(e) => tm.click(at, e)}
      onContextMenu={(e) => openMenu(e, file)}
    >
      <GridTile
        height={height}
        title={file.name}
        badge={formatPercent(score)}
        onDblClick={() => openOver(file.id)}
        {...tileAction(file)}
        {...picture}
        tick={{ checked: ticked, label: file.name, onTick: boxClick(at) }}
      >
        {face ? <MatchedFace file={file} box={face} turn={0} /> : null}
      </GridTile>
    </div>
  );
}

export interface PickedProps {
  name: string;
}

/** The bar while images are ticked: how many of how many, Find similar, Confirm and Reject as Review's, and Clear last (board 134); else the hint. */
function Picked({ name }: PickedProps): JSX.Element | null {
  const count = tm.picked.value.size;
  const total = tm.found.value?.files.length ?? 0;
  if (total === 0) return null;
  if (count === 0) {
    return (
      <div class="tagmatch__bar">
        <span class="hint">{t("tagmatch.pickHint", { name })}</span>
      </div>
    );
  }
  return (
    <SelectionBar
      moreLabel={t("selection.more")}
      summary={t("tagmatch.picked", { count, total })}
      aria-label={t("tagmatch.bar")}
    >
      <Button size="sm" onClick={() => void findSimilarOf(tm.pickedRows())}>
        {count > 1 ? t("action.findLikeThese") : t("action.findSimilar")}
      </Button>
      <Button size="sm" onClick={() => void tm.answerTicked("confirm", name)}>
        {t("review.confirmTicked", { count })}
      </Button>
      <Button size="sm" onClick={() => void tm.answerTicked("reject", name)}>
        {t("review.rejectTicked", { count })}
      </Button>
      <Button size="sm" variant="primary" onClick={() => tm.pickAll(false)}>
        {t("selection.clear")}
      </Button>
    </SelectionBar>
  );
}
