// The explorer profile's blocks (components §6): the library's files as
// tiles, tag names as chips, colours as swatches.

import type { JSX } from "preact";
import { formatPercent, t } from "../../i18n";
import { cx } from "../cx";
import { GridTile } from "../GridTile";
import { PaletteStrip } from "../PaletteStrip";
import { Swatch } from "../Swatch";
import type { BlockEnv, BlockProps } from "./env";
import type { FileInfo } from "./host";
import { sendAction } from "./parts/ActionButton";
import { TagChips } from "./parts/TagChips";
import type { FilesBlock, SwatchesBlock, TagsBlock } from "./types";

/** Files of the library as tiles: small without names (always in the viewer's panel), medium with them. */
export function FilesBlockView({ block, env }: BlockProps<FilesBlock>): JSX.Element {
  const medium = block.size === "medium" && env.place !== "viewer";
  const many = block.select === "many";
  const opens = block.open !== false || !many;
  const shown = block.refs.flatMap((ref) => {
    const file = env.file(ref);
    return file ? [{ ref, file }] : [];
  });
  const hidden = (block.hidden ?? 0) + block.refs.length - shown.length;
  return (
    <div class="xb-view">
      <div class={cx("xb-tiles", medium ? "xb-tiles--medium" : "xb-tiles--small")}>
        {shown.map(({ ref, file }) => (
          <FileTile key={ref} refId={ref} file={file} env={env} medium={medium} many={many} opens={opens} />
        ))}
      </div>
      {hidden > 0 ? <span class="xb-note">{t("ext.files.hidden", { count: hidden })}</span> : null}
    </div>
  );
}

export interface FileTileProps {
  refId: number;
  file: FileInfo;
  env: BlockEnv;
  medium: boolean;
  many: boolean;
  opens: boolean;
}

/**
 * One file's tile: a double click, Enter or Space (a button) opens the
 * viewer. With select many the tile is a group holding its tick, not a
 * button around it: Enter and Space on the tile itself open and tick, on the
 * tick only tick. A tile that opens nothing is a group.
 */
function FileTile({ refId, file, env, medium, many, opens }: FileTileProps): JSX.Element {
  const picked = env.pickedFiles.includes(refId);
  const open = (): void => env.openFile(refId);
  const tick = (): void =>
    env.pickFiles(picked ? env.pickedFiles.filter((r) => r !== refId) : [...env.pickedFiles, refId]);
  const onKey = (event: KeyboardEvent): void => {
    // A key on the tick is the tick's own: Space ticks it through its click.
    if (event.target !== event.currentTarget) return;
    if (event.key === "Enter" && opens) open();
    if (event.key !== " " || (!many && !opens)) return;
    event.preventDefault();
    // A group ticks with Space; a tile that is a button opens with it, as a button does.
    if (many) tick();
    else open();
  };
  return (
    <div
      class="xb-tile ap-ring"
      role={many || !opens ? "group" : "button"}
      tabIndex={0}
      aria-label={file.name}
      onKeyDown={onKey}
    >
      <GridTile
        state={picked ? "selected" : "default"}
        title={file.name}
        alt={file.name}
        {...(file.src ? { src: file.src } : {})}
        {...(medium ? { name: file.name } : {})}
        {...(opens ? { onDblClick: open } : {})}
        {...(many ? { tick: { checked: picked, label: t("ext.files.pick", { name: file.name }), onTick: tick } } : {})}
      />
    </div>
  );
}

/** Tag names as chips: the library's as its tags, the others plain; with action, each a press sending {"tag"}. */
export function TagsBlockView({ block, env }: BlockProps<TagsBlock>): JSX.Element {
  return (
    <TagChips
      names={block.names}
      env={env}
      {...(block.confidence ? { confidence: block.confidence } : {})}
      {...(block.action ? { action: block.action } : {})}
    />
  );
}

/** Colours as swatches, and as one bar of their shares with strip; a press sends {"colour"} or searches by it. */
export function SwatchesBlockView({ block, env }: BlockProps<SwatchesBlock>): JSX.Element {
  const action = block.action;
  const pick = (hex: string): void => {
    if (action) sendAction(env, action, { colour: hex }, hex);
    else env.searchColour(hex);
  };
  const even = 1 / block.colours.length;
  return (
    <div class="xb-view">
      {block.strip === true ? (
        <PaletteStrip colors={block.colours.map((c) => ({ hex: c.hex, share: c.share ?? even }))} onPick={pick} />
      ) : null}
      <div class="xb-row">
        {block.colours.map((c, i) => (
          <Swatch
            key={`${c.hex}#${i}`}
            color={c.hex}
            size={block.size ?? "md"}
            label={c.hex}
            {...(c.share === undefined ? {} : { share: formatPercent(c.share) })}
            title={c.label ?? (action ? c.hex : t("ext.swatch.search", { hex: c.hex }))}
            onClick={() => pick(c.hex)}
          />
        ))}
      </div>
    </div>
  );
}
