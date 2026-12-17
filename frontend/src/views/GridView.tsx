// The grid view (design board 2): folder tiles under "Folders", then a tile
// per file under "Files", or under the header of its date group (board 30).
// Every file tile has the favourites heart in its corner (board 41), and
// an image's tile Find similar left of it (board 71); in a
// collection a missing file keeps its place, muted with "Missing" (board 40).

import * as groups from "../filegroups";
import type { JSX } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import { renameNext } from "../actions";
import type { DirNode, FileRow, GroupMark, SourceFit } from "../api";
import { animationProps } from "../animations";
import * as coll from "../collections";
import * as medium from "../medium";
import { formatList, formatNumber, formatPercent, t, textFor } from "../i18n";
import { failedPictures, iconUrl, pictureFailed, pictureUrl } from "../picture";
import { hasNoPreview } from "../standin";
import { rowPalette, stripOf } from "../palettes";
import { bothSources, captionLine, matchOf } from "../searching";
import * as person from "../personsearch";
import { shownSize } from "../sizes";
import { row } from "../rows";
import { location, searched } from "../state";
import * as seq from "../sequences";
import * as viewer from "../viewer";
import * as show from "../tagdisplay";
import * as tagging from "../tagging";
import { size, tileWidth, wantsLargeAt } from "../tilesize";
import { gridGap, nameLine, underName } from "../gridspacing";
import {
  Button,
  Chip,
  gridOf,
  FaceBox,
  FolderTile,
  GridTile,
  under,
  Marked,
  Palette,
  SourceChip,
  screenRatio,
  type GridSection,
  Heading,
} from "../ui";
import { asTurn } from "../transform";
import { frameFailed, isVideo } from "../videos";
import { animatedTile, plainTitle, standInTile, tileType, videoTile } from "./kind";
import { tileTurn, turnBadge } from "./look";
import { tileAction } from "./TileFind";
import { NameField } from "./NameField";
import { nsfwBadge } from "./nsfwLines";
import { roleText } from "./ViewerSequence";
import { groupSections } from "./DateHeader";
import { FILES, FOLDERS, type CellProps, type Files, type Item, type Measure } from "./sections";
import { watchSize } from "../ui/watchSize";

/** A tile's row: its picture, the tile's own gap, one line of name, and the space under it: the grid's spacing tokens (board 154). */
const rowOf = (picture: number): number => picture + nameLine() + underName();
/** The line under the name that says where a search matched (board 37): one more line of the name's leading. */
const lineHeight = (): number => gridOf("name-leading");
const STRIP = 4 + 8; // the space above, and the palette's strip while a colour is searched (board 78)

/**
 * A tile's row in the grid: one line more while words are searched, for where each file matched, or a sentence, for
 * the sources that found it (board 86); the palette's strip while a colour is; a line for its size while a size is
 * (board 114). Tags take none: they lie on the picture (board 154). Every term follows a setting or the search, never
 * the rows read: a row read on a scroll would make every row of its section taller.
 */
const rowFor = (picture: number): number => {
  const { line, strip, size: sized } = extraLines();
  const words = lineHeight();
  return rowOf(picture) + (line ? words : 0) + (strip ? STRIP : 0) + (sized ? words : 0);
};

/** Where a file matched the words searched; nothing while not known or not searched, nor for a sentence, whose sources show as chips (board 86). */
function matchLine(id: number): JSX.Element | null {
  const match = searched.value.search.words ? matchOf(id) : undefined;
  if (!match) return null;
  const line = captionLine(match);
  return <Marked text={line.text} marks={line.marks} />;
}

/** A file's palette under its tile while a colour is searched (board 78), the one Palette at sm, the band of the colour found marked; nothing while not known. */
function stripLine(id: number, name: string): JSX.Element | null {
  const p = rowPalette(id);
  if (!p) return null;
  return (
    <span class="tile-strip">
      <Palette size="sm" colors={stripOf(p.swatches)} selected={p.matched} aria-label={t("palette.of", { name })} />
    </span>
  );
}

/** A source's estimate on a tile, in words for the tooltip: "By the description: 71%". */
const fitTitle = (f: SourceFit): string =>
  t("search.by.title", { source: t(`search.by.${f.source}`), score: formatPercent(f.estimate) });

/** Each source that found a file by the sentence searched, its icon and its own estimate (board 86); nothing otherwise. */
function fitsLine(id: number): JSX.Element | null {
  const by = bothSources(searched.value.search) ? searched.value.fitBy.get(id) : undefined;
  if (!by || by.length === 0) return null;
  return (
    <span class="tile-fits">
      {by.map((f) => (
        <SourceChip key={f.source} source={f.source} score={formatPercent(f.estimate)} title={fitTitle(f)} />
      ))}
    </span>
  );
}

/** A file's size in pixels as shown, width first, under its tile while a size is searched (board 114); nothing while not known. */
function sizeLine(r: FileRow): JSX.Element | null {
  if (!searched.value.search.size.asked) return null;
  const shown = shownSize(r);
  if (!shown) return null;
  return <span class="tile-size">{t("size.tile", { width: shown.width, height: shown.height })}</span>;
}

/** How a file was found by the person searched (board 159): Tagged, By face with its score, or Tagged and by face; nothing while not known or no person is searched by face. */
function personLine(id: number): JSX.Element | null {
  const match = person.personMatchOf(id);
  return match ? <>{person.captionText(match)}</> : null;
}

/** The lines under a tile's name: where the words matched, which sources found it by a sentence or how the person searched was found, the palette while a colour is searched, and the size while a size is (left out on a card, whose facts give it). */
export function caption(r: FileRow, withSize = true): { label?: JSX.Element } {
  const words = matchLine(r.id) ?? fitsLine(r.id) ?? personLine(r.id);
  const strip = stripLine(r.id, r.name);
  const pixels = withSize ? sizeLine(r) : null;
  if (!words && !strip && !pixels) return {};
  return {
    label: (
      <>
        {words}
        {strip}
        {pixels}
      </>
    ),
  };
}
const FOLDER_CELL = 200 + 8; // the narrowest a folder tile may be, with the gap beside it
const FOLDER_ROW = 56 + 8; // a folder tile and the space under it
const HEADING = 22 + 8; // one line of title type and the space under it
const BETWEEN = 16; // the space above the second section

/** The width the icon of a file without a picture is drawn at: 40% of the tile, 16 to 96 pixels (GridTile). */
const iconWidth = (tile: number): number => Math.min(96, Math.max(16, tile * 0.4));

export interface SectionHeadProps {
  title: string;
  count: number;
}

export interface FileTileProps {
  id: number;
  selected: boolean;
  editing: boolean;
  cut: boolean;
  /** Its library folder cannot be reached: a gone tile, without words, for the banner says it once. */
  gone: boolean;
  /** No name and no caption under the picture: a card draws them (board 115). */
  bare?: boolean;
  /** The cursor is on it: an animated file plays without the pointer (board 150). */
  cursor?: boolean;
}

/** The title of a section with how many it holds. */
function SectionHead({ title, count }: SectionHeadProps): JSX.Element {
  return (
    <div class="section-head">
      <Heading title={title} count={formatNumber(count)} />
    </div>
  );
}

/** How the grid measures the tiles of the files at the size chosen. */
const tileMeasure = (): Measure => {
  const picture = size.value;
  const gap = gridGap();
  return { cellWidth: tileWidth(picture) + gap, fixed: true, gap, rowHeight: rowFor(picture) };
};

/** The lines a tile has under its name: where a search matched, the palette's strip, the tags' chips; what a card adds under its facts too (board 115). */
export function extraLines(): { line: boolean; strip: boolean; size: boolean; chips: boolean } {
  const { search } = searched.value;
  const { words, colours, sentence, size } = search;
  return {
    line: words || sentence.sources.length > 1 || person.facePerson(search) !== undefined,
    strip: colours,
    size: size.asked,
    chips: show.tilesHaveChips(show.display()),
  };
}

/** Folders and files as sections of tiles: the folders under their heading, the files under theirs or under their date groups' headers; measured as tiles unless told otherwise (Cards, board 115). */
export function gridSections(
  dirs: readonly DirNode[],
  files: Files,
  tiles: Measure | ((ids: readonly number[]) => Measure) = tileMeasure,
): GridSection<Item>[] {
  const folders: GridSection<Item> = {
    key: FOLDERS,
    items: dirs,
    cellWidth: FOLDER_CELL,
    rowHeight: FOLDER_ROW,
    heading: <SectionHead title={t("folder.folders")} count={dirs.length} />,
    headingHeight: HEADING,
  };
  if (files.groups) return [folders, ...groupSections(files.groups, tiles)];
  return [
    folders,
    {
      key: FILES,
      items: files.ids,
      ...(typeof tiles === "function" ? tiles(files.ids) : tiles),
      heading: <SectionHead title={t("folder.files")} count={files.ids.length} />,
      headingHeight: dirs.length > 0 ? HEADING + BETWEEN : HEADING,
    },
  ];
}

export interface TileTagsProps {
  tags: readonly show.TileTag[];
  /** On a tile's picture, one line beside its badge; else under a card's words, two lines. */
  onPicture?: boolean;
}

/** The chips of the tags hidden below the last line. */
function cutChips(box: HTMLElement): number {
  const limit = box.clientHeight;
  return [...box.children].filter((c) => c instanceof HTMLElement && c.offsetTop + c.offsetHeight > limit).length;
}

/** A file's tags on its tile's picture or under its card's words (boards 59, 154): filled when confirmed, dashed when suggested; those past the last line named in the tooltip. */
export function TileTags({ tags, onPicture = false }: TileTagsProps): JSX.Element {
  const box = useRef<HTMLDivElement>(null);
  const [cut, setCut] = useState(0);
  // Measured when the chips change or the box is resized, not on every draw of a tile (a scroll draws them all).
  const chips = tags.map((x) => `${x.id}-${x.suggested}`).join(" ");
  useLayoutEffect(() => {
    const el = box.current;
    if (!el) return undefined;
    const measure = (): void => setCut(cutChips(el));
    return watchSize(el, measure);
  }, [chips]);
  const rest = tags.slice(tags.length - cut).map((x) => x.name);
  const title = cut > 0 ? t("tile.tags.more", { count: cut, names: formatList(rest) }) : undefined;
  return (
    <div class={onPicture ? "ap-tile__tags" : "tile-tags"} ref={box} title={title}>
      {tags.map((x) => (
        <Chip key={`${x.id}-${x.suggested}`} variant={x.suggested ? "suggested" : "tag"} truncate title={x.name}>
          {x.name}
        </Chip>
      ))}
    </div>
  );
}

/** The tags a file shows under its tile or card, as Settings › Tags says; null while the tiles show none. */
export function tileTagsOf(r: FileRow): show.TileTag[] | null {
  const d = show.display();
  return show.tilesHaveChips(d) ? show.tileTags(r, tagging.tagById, d) : null;
}

/** The tags of a file's tile, for its picture's foot; nothing without one to show, so the tile draws no empty box. */
function tagsOnTile(r: FileRow): { tags?: JSX.Element } {
  const tags = tileTagsOf(r);
  return tags && tags.length > 0 ? { tags: <TileTags tags={tags} onPicture /> } : {};
}

/** One entry of the grid: a folder tile or a file tile, with the name field over it while it is renamed. */
export function GridCell({
  item,
  selected,
  editing,
  cut = false,
  gone = false,
  cursor = false,
}: CellProps): JSX.Element {
  const tile =
    typeof item === "number" ? (
      <FileTile id={item} selected={selected} editing={editing} cut={cut} gone={gone} cursor={cursor} />
    ) : (
      <FolderTile
        name={editing ? "" : item.name}
        title={folderTitle(item)}
        selected={selected}
        cut={cut}
        {...folderCount(item)}
      />
    );
  if (!editing) return tile;
  return (
    <div class="renaming">
      {tile}
      <div
        class={typeof item === "number" ? "name-spot name-spot--tile" : "name-spot name-spot--folder"}
        style={`--tile: ${size.value}px`}
      >
        <NameField onTab={renameNext} />
      </div>
    </div>
  );
}

/** What a folder tile says it holds: the files directly in it, once its folder has been listed; nothing before. NSFW first on a marked folder and on one inside it (board 232). */
function folderCount(dir: DirNode): { count?: string } {
  const files = dir.counted ? t("folder.tile.files", { count: dir.files }) : undefined;
  if (dir.nsfwBy === null) return files === undefined ? {} : { count: files };
  return { count: files === undefined ? t("nsfw.files") : t("nsfw.tile", { files }) };
}

/** A folder tile's tooltip: its path; on a marked one, or one inside it, whose mark it is. */
const folderTitle = (dir: DirNode): string =>
  dir.nsfwBy === null ? dir.path : t("nsfw.tile.title", { folder: dir.nsfwBy.name });

/** The heart in a tile's corner: hidden unless the file is a favourite, outlined under the pointer or the focus; Find similar left of it (board 71). */
export interface Heart {
  corner: JSX.Element;
  cornerShown: boolean;
  action?: JSX.Element;
  /** The file's tags, at the left of the same foot (board 154). */
  tags?: JSX.Element;
}

/** The heart and Find similar of a file's tile; the open folder is the scope's. */
function controlsOf(r: FileRow): Heart {
  const dir = location.value?.dir;
  return { ...heartOf(r.id), ...tileAction(r, dir ? { dir: dir.id, name: dir.name } : undefined) };
}

/** The heart of a file's tile: a click takes the file into favourites or out, without selecting or opening it. */
export function heartOf(id: number): Heart {
  const on = coll.favourites.value.has(id);
  return {
    cornerShown: on,
    corner: (
      <Button
        variant="plain"
        size="xs"
        icon={on ? "heart-filled" : "heart"}
        iconOnly
        pressed={on}
        aria-label={t("favourite.label")}
        title={t(on ? "favourite.remove" : "favourite.add")}
        onClick={() => void coll.toggleFavourite([id])}
      />
    ),
  };
}

export interface PictureTileProps {
  row: FileRow;
  /** What lies on the picture's foot: the heart, Find similar and the tags. */
  heart: Heart;
  /** Where the file matched the words searched. */
  label: JSX.Element | undefined;
  src: string;
  state: TileState;
  /** Where a gone file went, at the top left of its tile. */
  reason: string | undefined;
  height: number;
  /** The name under the tile; not while it is renamed. */
  named: boolean;
  /** The cursor is on it: an animated file plays without the pointer. */
  cursor: boolean;
}

/** How a file's tile is drawn. */
type TileState = "default" | "selected" | "cut" | "gone";

/** What a file's tile shows of where it went: Missing, Not found, or nothing when it is not gone. */
interface GoneLook {
  state: TileState;
  reason?: string;
}

/**
 * Selected and cut first; then gone (board 8, board 40): a file whose library
 * folder cannot be reached says nothing, for the banner says it once; a file
 * missing from a collection, or not found when its thumbnail was made, says so.
 */
function lookOf(r: FileRow, { selected, cut, gone }: Pick<FileTileProps, "selected" | "cut" | "gone">): GoneLook {
  if (selected) return { state: "selected" };
  if (cut) return { state: "cut" };
  if (gone) return { state: "gone" };
  if (r.missing) return { state: "gone", reason: t("tile.missing") };
  if (r.thumbFailed === "not_found") return { state: "gone", reason: failedText(r.thumbFailed) };
  return { state: "default" };
}

/** The medium badge of a file's tile (board 58), as Settings › Tags sets the medium kind's tiles; nothing for none. */
function badgeProps(r: FileRow): { medium?: string; mediumState?: "confirmed" | "suggested"; mediumTitle?: string } {
  const badge = medium.badgeOf(r, tagging.tagById, show.display(), medium.groups.value);
  return badge ? { medium: badge.label, mediumState: badge.state, mediumTitle: badge.title } : {};
}

/** A file's step of a sequence as its tile's badge, "2 / 5", the sequence and the role in its tooltip (board 117); a suggested one only while the switch is on. */
function sequenceBadge(r: FileRow): { badge?: string; title?: string } {
  const mark = seq.tileMark(r.sequence, seq.suggestedShown());
  if (!mark) return {};
  const values = { name: mark.name, step: mark.step, steps: mark.steps };
  const role = seq.roleOf(mark.role);
  return {
    badge: t("sequence.badge", { step: mark.step, steps: mark.steps }),
    title:
      role === ""
        ? t("sequence.badge.title", values)
        : t("sequence.badge.titleRole", { ...values, role: roleText(role) }),
  };
}

/** A confirmed sequence folded into its tile (board 128): the stack and its count, which opens the film on this step; nothing otherwise. */
function sequenceStack(r: FileRow): { stack?: JSX.Element } {
  const mark = seq.foldedMark(r.sequence, seq.foldShown());
  if (!mark) return {};
  const { id, name, steps } = mark;
  const label = t("sequences.fold.open", { count: steps, name });
  return {
    stack: (
      <Button
        variant="plain"
        size="xs"
        icon="film"
        aria-label={label}
        title={label}
        onClick={() => void viewer.openFilm(id, r.id)}
      >
        {formatNumber(steps)}
      </Button>
    ),
  };
}

interface GroupCountProps {
  row: FileRow;
  mark: GroupMark;
}

/** A file group folded into its tile (board 257): the count, which opens its files under it. */
function GroupCount({ row: r, mark }: GroupCountProps): JSX.Element {
  const box = useRef<HTMLSpanElement>(null);
  const label = t("group.open", { count: mark.files });
  return (
    <span ref={box}>
      <Button
        variant="plain"
        size="xs"
        icon="layers"
        aria-label={label}
        title={label}
        onClick={() => groups.open(r.id, under(box.current))}
      >
        {formatNumber(mark.files)}
      </Button>
    </span>
  );
}

/** What is folded into a tile, a sequence, a file group or both, as the tile's stack; nothing otherwise. */
function stackOf(r: FileRow): { stack?: JSX.Element } {
  const { stack } = sequenceStack(r);
  const mark = groups.foldedMark(r);
  if (!mark) return stack ? { stack } : {};
  return {
    stack: (
      <>
        {stack}
        <GroupCount row={r} mark={mark} />
      </>
    ),
  };
}

/** How well a file found by a sentence fits it, as its tile's badge in place of the turn's (board 73); nothing otherwise. */
function fitBadge(id: number): { badge?: string } {
  const fit = searched.value.fit.get(id);
  return fit === undefined ? {} : { badge: formatPercent(fit) };
}

/** The tile's width over its height: four thirds (tilesize.tileWidth). */
const TILE_RATIO = 4 / 3;

/** The face that matched the person searched, dashed as a suggestion is and without a name, on a picture found by face (board 159); nothing otherwise. */
function matchedFace(r: FileRow): JSX.Element | null {
  const match = person.personMatchOf(r.id);
  if (!match?.face) return null;
  const shown = shownSize(r);
  const b = person.boxOnTile(match.box, r.turn, shown ? shown.width / shown.height : 0, TILE_RATIO);
  return <FaceBox x={b.x} y={b.y} width={b.w} height={b.h} look="suggested" aria-label={t("person.box")} />;
}

/** A file's thumbnail as a tile, drawn turned with a mark when the owner turned the file in the viewer (board 35); its medium badge top right. */
function PictureTile({
  row: r,
  heart,
  label,
  src,
  state,
  reason,
  height,
  named,
  cursor,
}: PictureTileProps): JSX.Element {
  const turn = asTurn(r.turn);
  // One badge: the last of these that has one says it, and NSFW follows it (board 232)
  const said: { badge?: string; title?: string } = {
    ...animatedTile(r),
    ...videoTile(r),
    ...standInTile(r),
    ...turnBadge(turn),
    ...sequenceBadge(r),
    ...fitBadge(r.id),
  };
  return (
    <GridTile
      src={src}
      state={state}
      {...(reason === undefined ? {} : { reason })}
      height={height}
      title={r.name}
      onPictureError={() => (isVideo(r) ? frameFailed(r, src) : pictureFailed(src))}
      {...heart}
      {...animationProps(r, cursor)}
      {...said}
      {...nsfwBadge(r, said.badge)}
      {...stackOf(r)}
      {...badgeProps(r)}
      {...(named ? { name: r.name } : {})}
      {...(label ? { label } : {})}
      {...tileTurn(turn)}
    >
      {matchedFace(r)}
    </GridTile>
  );
}

/** Why a thumbnail failed for good, in a few words, from the job's code. */
const failedText = (code: string): string => textFor(`tile.failed.${code}`) ?? t("tile.failed.other");

/**
 * A file as a tile: its thumbnail, or its type when it has no picture or the
 * picture failed. One that is gone keeps its picture greyed, with where it
 * went (lookOf); one whose thumbnail failed for good is marked with why
 * (board 8), unless it is selected or cut, but one without an embedded
 * preview is the plain tile of its type (board 81). No name while it is
 * renamed.
 */
export function FileTile({
  id,
  selected,
  editing,
  cut,
  gone,
  bare = false,
  cursor = false,
}: FileTileProps): JSX.Element {
  const r = row(id);
  const height = size.value;
  if (!r) return <GridTile state="loading" height={height} />;
  const { state, reason } = lookOf(r, { selected, cut, gone });
  const named: { name?: string; label?: JSX.Element } = editing || bare ? {} : { name: r.name, ...caption(r) };
  const heart = { ...controlsOf(r), ...(bare ? {} : tagsOnTile(r)) };
  if (r.thumbFailed && !hasNoPreview(r) && state === "default") {
    return (
      <GridTile
        state="error"
        reason={failedText(r.thumbFailed)}
        height={height}
        title={r.name}
        {...stackOf(r)}
        {...named}
        {...heart}
      />
    );
  }
  const why = reason === undefined ? {} : { reason };
  const src = hasNoPreview(r) ? undefined : pictureUrl(r, failedPictures.value, wantsLargeAt(height));
  if (src !== undefined) {
    const tile = {
      row: r,
      heart,
      label: named.label,
      src,
      state,
      reason,
      height,
      named: !editing && !bare,
      cursor,
    };
    return <PictureTile {...tile} />;
  }
  const icon = iconUrl(r, iconWidth(height) * screenRatio.value, failedPictures.value);
  const iconed = icon === undefined ? {} : { icon, onIconError: (): void => pictureFailed(icon) };
  return (
    <GridTile
      kind={tileType(r)}
      state={state}
      height={height}
      title={plainTitle(r)}
      {...nsfwBadge(r, undefined)}
      {...stackOf(r)}
      {...why}
      {...iconed}
      {...named}
      {...heart}
    />
  );
}
