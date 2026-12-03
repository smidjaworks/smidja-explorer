// "Images for a tag" (board 27, phase 4): a tab of its own, on demand. The
// heading says what the images were ranked by; a banner says when image
// similarity has not read every image, or the tag can be found by neither
// description nor examples. The images, most alike first, with their score;
// under the heading, the description model's check of them (board 91);
// a click picks one, and the bar adds the tag to those picked; "Find images
// like these" comes first on it, and each picture has Find similar on its
// tile, in its menu and with Shift+S (board 71). Escape closes it. The only
// markup written here is layout.

import type { JSX } from "preact";
import type { FileRow } from "../api";
import { findSimilarOf, isFindKey } from "../findsimilar";
import { formatNumber, formatPercent, t } from "../i18n";
import { pictureProps } from "../picture";
import { showMenu } from "../picturemenu";
import { pointOf } from "../ui";
import { closeTagMatch, showFile, tagMatchShown } from "../tabs";
import * as tagging from "../tagging";
import * as tm from "../tagmatch";
import { Banner, Button, GridTile, Heading, SelectionBar, TabState, VirtualGrid } from "../ui";
import { Problem } from "./Problem";
import { NeedsModel, ToolFailed, ToolState, ToolTab } from "./ToolTab";
import { tagName } from "./reviewText";
import { toolKeys, unpickOrClose } from "./takesKeys";
import { tileAction } from "./TileFind";
import { TagCheck } from "./TagCheck";

/** The height of a tile's picture, and the cell it sits in with the gap beside and under it. */
const TILE = 136;
const CELL = 102 + 8;
const ROW = TILE + 8;

/** The file whose tile holds the focus, else those picked: what Shift+S finds similar to (board 71). */
function focusedRows(): FileRow[] {
  const tile = document.activeElement?.closest("[data-file]");
  const id = Number(tile?.getAttribute("data-file"));
  const row = tm.found.value?.files.find((f) => f.id === id);
  return row ? [row] : tm.pickedRows();
}

/** Escape unpicks, then closes the tab; Shift+S finds similar to the file in focus, or to those picked. */
const onKey = toolKeys({ close: unpickOrClose(tm.unpick, closeTagMatch), tiles: true, act: findFocused });

/** Shift+S: finds similar to the file in focus, or to those picked. */
function findFocused(event: KeyboardEvent): void {
  if (!isFindKey(event)) return;
  const rows = focusedRows();
  if (rows.length === 0) return;
  event.preventDefault();
  void findSimilarOf(rows);
}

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

/** While the images are looked for, why none can be, or the images. */
function Body(): JSX.Element {
  const problem = tm.problem.value;
  if (problem) return <Refused problem={problem} />;
  const found = tm.found.value;
  if (!found) return <ToolState title={t("tagmatch.reading")} />;
  const name = tagName(tm.tag.value);
  return (
    <div class="panel tagmatch__body">
      <Heading title={t("tagmatch.title", { name })} count={t("tagmatch.count", { count: found.files.length })}>
        {t(found.from === "examples" ? "tagmatch.by.examples" : "tagmatch.by.description")}
      </Heading>
      <TagCheck tag={tm.tag.value} name={name} />
      {tm.partly(found) ? (
        <Banner tone="warn">
          {t("tagmatch.partly", { embedded: formatNumber(found.embedded), images: formatNumber(found.images) })}
        </Banner>
      ) : null}
      {found.files.length === 0 ? (
        <TabState state="empty" icon="search" title={t("tagmatch.none")}>
          {t("tagmatch.noneBody")}
        </TabState>
      ) : (
        <Images files={found.files} scores={found.similarity} />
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
          {t("tagmatch.notDescribed", { name: tag.name })}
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
  files: readonly FileRow[];
  scores: readonly number[];
}

/** The images, most alike first, each with its score. */
function Images({ files, scores }: ImagesProps): JSX.Element {
  const rows = files.map((f, i) => ({ file: f, score: scores[i] ?? 0 }));
  return (
    <div class="tagmatch__files">
      <VirtualGrid
        sections={[{ key: "found", items: rows, cellWidth: CELL, rowHeight: ROW }]}
        listKey={tm.tag.value}
        itemKey={(r) => r.file.id}
        aria-label={t("tagmatch.grid", { name: tagName(tm.tag.value) })}
        renderItem={(r, i) => <Tile file={r.file} score={r.score} at={i} />}
      />
    </div>
  );
}

export interface TileProps {
  file: FileRow;
  score: number;
  /** Its place in the list. */
  at: number;
}

/** The menu of a picture found (board 71): the first three lines, then Add the tag; on a picked file, for all picked. */
function openMenu(e: MouseEvent, file: FileRow): void {
  e.preventDefault();
  const rows = tm.menuFiles(file);
  const own = [{ value: "add", label: t("tagmatch.add", { name: tagName(tm.tag.value) }) }];
  const onOwn = (): void => void tm.addTo(rows.map((r) => r.id));
  showMenu({ at: pointOf(e), rows, open: () => void showFile(file.id), own, onOwn });
}

/**
 * One image: a click picks it or takes it out of the pick, with Shift every image from the one clicked
 * last; a double click opens it in the viewer; Find similar on its tile.
 */
function Tile({ file, score, at }: TileProps): JSX.Element {
  const picture = pictureProps(file);
  const picked = tm.picked.value.has(file.id);
  return (
    <div
      class="review__tile"
      data-file={file.id}
      onClick={(e) => tm.click(at, e)}
      onContextMenu={(e) => openMenu(e, file)}
    >
      <GridTile
        state={picked ? "selected" : "default"}
        height={TILE}
        title={file.name}
        badge={formatPercent(score)}
        onDblClick={() => void showFile(file.id)}
        {...tileAction(file)}
        {...picture}
      />
    </div>
  );
}

export interface PickedProps {
  name: string;
}

/** The bar while images are picked: how many, and "Add 'tag'"; else "Pick all". */
function Picked({ name }: PickedProps): JSX.Element | null {
  const count = tm.picked.value.size;
  if ((tm.found.value?.files.length ?? 0) === 0) return null;
  if (count === 0) {
    return (
      <div class="tagmatch__bar">
        <span class="hint">{t("tagmatch.pickHint")}</span>
        <Button size="sm" variant="plain" onClick={() => tm.pickAll(true)}>
          {t("tagmatch.pickAll")}
        </Button>
      </div>
    );
  }
  return (
    <SelectionBar summary={t("tagmatch.picked", { count })} aria-label={t("tagmatch.bar")}>
      <Button size="sm" onClick={() => void findSimilarOf(tm.pickedRows())}>
        {count > 1 ? t("action.findLikeThese") : t("action.findSimilar")}
      </Button>
      <Button size="sm" variant="primary" onClick={() => void tm.addToPicked()}>
        {t("tagmatch.add", { name })}
      </Button>
      <Button size="sm" variant="plain" onClick={() => tm.pickAll(false)}>
        {t("tagmatch.pickNone")}
      </Button>
    </SelectionBar>
  );
}
