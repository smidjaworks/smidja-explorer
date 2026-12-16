// The group chosen on the review screen (board 4): a tag with its files
// ticked, Confirm and Reject of the ticked ones; a conflict with its
// candidates and one answer for every file; a tag to check again, confirmed
// through an other name since split off (ADR 0049 §7), nothing ticked
// first; or a new name (ReviewNames.tsx).
// The files are a grid that draws only the rows on screen, with the
// confidence on each tile; the arrow keys move the cursor in it. Each
// picture has Find similar on its tile and in its menu (board 71), per
// picture only: the ticks answer a tag.

import type { JSX } from "preact";
import { NO_FACE, type ReviewFile, type ReviewGroup as Group } from "../api";
import { formatPercent, t } from "../i18n";
import { handle, run, type CommandId } from "../commands";
import { hintPartsOf } from "../commandtext";
import { commandFor } from "../keymap";
import { pictureProps } from "../picture";
import * as review from "../review";
import { lookInReview } from "../looks";
import * as answers from "../reviewAnswers";
import { allState } from "../reviewTicks";
import { openFaces, openTags } from "../tabs";
import { tagById } from "../tagging";
import { cellWidth, size, wantsLargeAt } from "../tilesize";
import {
  Banner,
  Button,
  Checkbox,
  GridTile,
  Heading,
  KeyHints,
  Table,
  VirtualGrid,
  pointOf,
  type DrawnRange,
  type KeyHint,
  type TableColumn,
  type TableRow,
} from "../ui";
import { showMenu } from "../picturemenu";
import { ReviewName } from "./ReviewNames";
import { tileAction } from "./TileFind";
import { conflictTitle, foundFrom, groupBody, groupMeta, tagName } from "./reviewText";
import { kindName } from "./kindText";
import { SourceChips } from "./SourceChips";
import { producerSources } from "./sourceText";

/** The row a tile sits in at a picture height (the one size, board 66), with the gap under it. */
const rowOf = (tile: number): number => tile + 8;

export interface ReviewGroupProps {
  group: Group;
}

/** The group chosen, by its kind. */
export function ReviewGroup({ group }: ReviewGroupProps): JSX.Element {
  return (
    <section class="panel tool__main review__group" aria-label={review.groupName(group)}>
      {group.kind === "conflict" ? <Conflict group={group} /> : null}
      {group.kind === "unresolved" ? <ReviewName group={group} /> : null}
      {group.kind === "suggested" || group.kind === "unsure" ? <TagHead group={group} /> : null}
      {group.kind === "recheck" ? <Recheck group={group} /> : null}
      <Files group={group} ticks={review.ticksFiles(group)} />
      <ReviewKeys group={group} />
    </section>
  );
}

export interface GroupSourcesProps {
  files: readonly ReviewFile[];
}

/** "Found from" and the sources behind the group's files, each with on how many (board 60); nothing before the files are read. */
function GroupSources({ files }: GroupSourcesProps): JSX.Element | null {
  const items = producerSources(files);
  if (items.length === 0) return null;
  return (
    <div class="review__sources">
      <span class="hint">{t("source.foundFrom")}</span>
      <SourceChips items={items} aria-label={t("source.foundFrom")} />
    </div>
  );
}

export interface FaceQueueProps {
  group: Group;
  files: readonly ReviewFile[];
}

/** A person found by face: one line that this is the same queue as the person's Suggested faces, with Answer by face (board 172, G2). */
function FaceQueue({ group, files }: FaceQueueProps): JSX.Element | null {
  const tag = tagById(group.tags[0] ?? 0);
  const count = files.filter((f) => f.producers.includes("face_match")).length;
  if (!tag?.byFace || count === 0) return null;
  return (
    <Banner
      action={t("review.faceQueue.action")}
      onAction={() => openFaces({ kind: "person", tag: tag.id, group: NO_FACE })}
    >
      {t("review.faceQueue", { count, name: review.groupName(group) })}
    </Banner>
  );
}

/** The tag, how sure, Confirm and Reject of the ticked files, and the box that ticks them all. */
function TagHead({ group }: ReviewGroupProps): JSX.Element {
  const list = review.files.value ?? [];
  const ids = list.map((f) => f.file);
  const count = review.tickedFiles().length;
  const unticked = ids.length - count;
  const tag = group.tags[0] ?? 0;
  return (
    <>
      <Heading
        title={review.groupName(group)}
        meta={groupMeta(group)}
        end={
          <>
            <Button
              variant="primary"
              icon="check"
              disabled={count === 0}
              title={t("review.confirmTicked", { count })}
              onClick={() => void answers.onTicked("confirm")}
            >
              {t("review.confirmCount", { count })}
            </Button>
            <Button
              disabled={count === 0}
              title={t("review.rejectTicked", { count })}
              onClick={() => void answers.onTicked("reject")}
            >
              {t("review.rejectCount", { count })}
            </Button>
          </>
        }
      >
        {groupBody(group, list)}
      </Heading>
      <FaceQueue group={group} files={list} />
      <GroupSources files={list} />
      <div class="review__ticks">
        <Checkbox
          label={t("review.all", { count: ids.length })}
          checked={allState(review.ticked.value, ids)}
          onChange={review.tickAll}
        />
        {unticked > 0 && ids.length > 0 ? <span class="hint">{untickedText(group, unticked)}</span> : null}
        <span class="dupes__push">
          <Button variant="plain" size="sm" onClick={() => openTags(tag)}>
            {t("review.manageTag")}
          </Button>
        </span>
      </div>
    </>
  );
}

/** A tag to check again: Keep on the ticked files, or Take it off them; nothing is ticked first. */
function Recheck({ group }: ReviewGroupProps): JSX.Element {
  const ids = review.fileIds();
  const count = review.tickedFiles().length;
  return (
    <>
      <Heading
        title={review.groupName(group)}
        meta={kindName(group.type)}
        count={t("review.name.files", { count: group.files })}
      >
        {recheckBody(group)}
      </Heading>
      <div class="review__ticks">
        <Checkbox
          label={t("review.all", { count: ids.length })}
          checked={allState(review.ticked.value, ids)}
          onChange={review.tickAll}
        />
      </div>
      <div class="review__actions">
        <Button size="sm" disabled={count === 0} onClick={() => void answers.recheck(true)}>
          {t("review.recheck.keep", { count })}
        </Button>
        <Button size="sm" disabled={count === 0} onClick={() => void answers.recheck(false)}>
          {t("review.recheck.takeOff", { count })}
        </Button>
        <Button size="sm" variant="plain" onClick={() => void review.step(1)}>
          {t("review.later")}
        </Button>
      </div>
    </>
  );
}

/** Why the tag is asked again: the other name it was confirmed through, when known. */
const recheckBody = (group: Group): string =>
  group.name !== "" && group.name !== review.groupName(group)
    ? t("review.recheck.body", { name: review.groupName(group), alias: group.name })
    : t("review.recheck.bodyPlain", { name: review.groupName(group) });

/** "2 unticked stay suggested", or "stay not sure". */
const untickedText = (group: Group, count: number): string =>
  t(group.kind === "unsure" ? "review.unticked.unsure" : "review.unticked.suggested", { count });

/** A candidate's button: the whole group's answer, or the ticked files' with their count (board 152). */
const pickLabel = (tag: number, count: number, all: number): string =>
  count > 0
    ? t("review.conflict.pickTicked", { name: tagName(tag), count })
    : t("review.conflict.pickAll", { name: tagName(tag), count: all });

/** The box that ticks every file of a conflict, and how many stay open while some are ticked (board 152). */
function ConflictTicks(): JSX.Element {
  const ids = review.fileIds();
  const count = review.tickedFiles().length;
  const unticked = ids.length - count;
  return (
    <div class="review__ticks">
      <Checkbox
        label={t("review.all", { count: ids.length })}
        checked={allState(review.ticked.value, ids)}
        onChange={review.tickAll}
      />
      {count > 0 && unticked > 0 ? (
        <span class="hint">{t("review.unticked.conflict", { count: unticked })}</span>
      ) : null}
    </div>
  );
}

/** The candidates of a conflict, what each was found from on the file under the cursor, and the answer: for the ticked files, else for the whole group (board 152). */
function Conflict({ group }: ReviewGroupProps): JSX.Element {
  const entry = review.fileReview.value?.entries.find((e) => e.key === group.key);
  const count = review.tickedFiles().length;
  const candidate = (tag: number): TableRow => {
    const c = entry?.candidates.find((x) => x.tag === tag);
    return { key: tag, cells: [tagName(tag), foundFrom(c), c ? formatPercent(c.score) : ""] };
  };
  return (
    <div class="review__conflict">
      <Heading title={conflictTitle(group)}>{t("review.conflict.body", { count: group.files })}</Heading>
      <Table
        aria-label={t("review.conflict.table")}
        columns={conflictColumns(group)}
        rows={group.tags}
        draw={candidate}
      />
      <ConflictTicks />
      <div class="review__actions">
        {group.tags.map((tag) => (
          <Button key={tag} size="sm" onClick={() => void answers.pick(tag, tagName(tag))}>
            {pickLabel(tag, count, group.files)}
          </Button>
        ))}
        <Button size="sm" variant="quiet" onClick={() => void answers.pick(0, review.groupName(group))}>
          {count > 0
            ? t("review.conflict.neitherTicked", { count })
            : t("review.conflict.neitherAll", { count: group.files })}
        </Button>
        <Button size="sm" variant="plain" onClick={() => void review.step(1)}>
          {t("review.later")}
        </Button>
      </div>
    </div>
  );
}

/** The columns of a conflict: the candidate (headed by its kind), where it was found, how sure; nothing sorts. */
const conflictColumns = (group: Group): TableColumn<"tag" | "found" | "sure">[] => [
  { key: "tag", label: kindName(group.type), width: "minmax(0, 1fr)" },
  { key: "found", label: t("review.conflict.found"), width: "minmax(0, 1.4fr)" },
  { key: "sure", label: t("review.conflict.sure"), width: "var(--column-short)", mono: true },
];

export interface FilesProps {
  group: Group;
  /** Each tile has its tick. */
  ticks: boolean;
}

/** The rows of the files drawn are read as they come on screen. */
function onRange(list: readonly ReviewFile[]): (drawn: readonly DrawnRange[]) => void {
  return (drawn) => void review.needRows(drawn.flatMap((d) => list.slice(d.start, d.end).map((f) => f.file)));
}

handle("reviewFiles", { tickAll: () => review.tickAll(true) });

/** Ctrl+A in the files: every file of the group ticked, as the box All N; the window's Ctrl+A does not hear it (board 109). */
function tickAllKey(e: KeyboardEvent): void {
  if (commandFor("reviewFiles", e) !== "tickAll") return;
  e.preventDefault();
  e.stopPropagation();
  run("reviewFiles", "tickAll");
}

/** A click on a tile: with Shift a run of ticks, with Ctrl its tick as its box; the cursor goes there (board 109). */
function tileClick(index: number, file: number, ticks: boolean): (e: MouseEvent) => void {
  return (e) => {
    if (ticks && e.shiftKey) return void review.tickRun(index);
    if (ticks && e.ctrlKey) review.toggleTick(file);
    void review.moveTo(index);
  };
}

/** A click on a tile's box: with Shift a run in place of its own tick; the cursor goes there, and the tile's click does not follow. */
function boxClick(index: number): (e: MouseEvent) => void {
  return (e) => {
    e.stopPropagation();
    if (!e.shiftKey) return void review.moveTo(index);
    e.preventDefault();
    void review.tickRun(index);
  };
}

/** The files of the group, the most confident first; the cursor follows the arrow keys and a click; Shift ticks a run (board 109). */
function Files({ group, ticks }: FilesProps): JSX.Element | null {
  const list = review.files.value;
  if (list === null) return <div class="review__files grid-fill" />;
  const tile = size.value;
  return (
    <div class="review__files grid-fill" onKeyDown={ticks ? tickAllKey : undefined}>
      <VirtualGrid
        sections={[{ key: group.key, items: list, cellWidth: cellWidth(tile), fixed: true, rowHeight: rowOf(tile) }]}
        listKey={group.key}
        itemKey={(f) => f.file}
        cursor={review.cursor.value}
        onMove={(i, e) => void (ticks && e.shiftKey ? review.tickPassing(i) : review.moveTo(i))}
        onRange={onRange(list)}
        aria-label={t("review.grid", { name: review.groupName(group) })}
        renderItem={(f, i) => <FileTile file={f} index={i} ticks={ticks} />}
      />
    </div>
  );
}

export interface FileTileProps {
  file: ReviewFile;
  index: number;
  ticks: boolean;
}

/** One file: its picture, its tick at the top left, how sure on the tile's badge. A click puts the cursor on it, with Ctrl ticks it, with Shift ticks a run; a double-click opens it in the look-only viewer (board 57). */
function FileTile({ file, index, ticks }: FileTileProps): JSX.Element {
  const row = review.rowOf(file.file);
  const height = size.value;
  const picture = pictureProps(row, wantsLargeAt(height));
  const name = row?.name ?? "";
  const state = !row ? "loading" : index === review.cursor.value ? "focus" : "default";
  const onMenu = (e: MouseEvent): void => {
    e.preventDefault();
    void review.moveTo(index);
    if (row) showMenu({ at: pointOf(e), screen: "review", rows: [row], open: () => lookInReview(file.file) });
  };
  const tick = {
    checked: review.ticked.value.has(file.file),
    label: name,
    onTick: boxClick(index),
    onChange: () => review.toggleTick(file.file),
  };
  return (
    <div class="review__tile" onClick={tileClick(index, file.file, ticks)} onContextMenu={onMenu}>
      <GridTile
        state={state}
        height={height}
        title={name}
        badge={formatPercent(file.score)}
        onDblClick={() => lookInReview(file.file)}
        {...(row ? tileAction(row) : {})}
        {...picture}
        {...(ticks ? { tick } : {})}
      />
    </div>
  );
}

/** The key of a command of the review, as the strip draws it. */
const key = (id: CommandId<"review">): string[] => hintPartsOf("review", id);

/** The keys that tick (board 109): Space, a run with Shift and a click or Shift and the arrows, every file with Ctrl+A. */
const tickHints = (): KeyHint[] => [
  { keys: key("tick"), text: t("review.keys.tick") },
  { keys: [t("key.name.shift"), t("key.name.click")], text: t("review.keys.run") },
  { keys: [t("key.name.shift"), t("key.name.arrows")], text: t("review.keys.runKeys") },
  { keys: [t("key.name.ctrl"), t("key.name.a")], text: t("review.keys.all") },
];

/** The keys of the screen, as the board's hints say; Space, A and R only where files are ticked. */
function ReviewKeys({ group }: ReviewGroupProps): JSX.Element {
  const tags = group.kind === "suggested" || group.kind === "unsure";
  const recheck = group.kind === "recheck";
  const conflict = group.kind === "conflict";
  const items: KeyHint[] = [
    ...(tags || recheck || conflict ? tickHints() : []),
    ...(conflict ? [{ keys: [...key("pickFirst"), ...key("pickSecond")], text: t("review.keys.pick") }] : []),
    ...(tags ? [{ keys: key("confirm"), text: t("review.keys.confirm") }] : []),
    ...(tags ? [{ keys: key("reject"), text: t("review.keys.reject") }] : []),
    {
      keys: [...key("nextGroup"), ...key("previousGroup")],
      text: tags ? t("review.keys.stepTag") : t("review.keys.stepGroup"),
    },
    { keys: key("open"), text: t("review.keys.open") },
  ];
  return <KeyHints items={items} aria-label={t("review.keys")} />;
}
