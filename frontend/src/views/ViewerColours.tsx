// The viewer's Colours (design board 79): a part of the panel after the
// tags and their suggestions, before the note, for images only. A level 3
// heading that folds, kept with the panel's folds, with Like this palette
// at its end; under it the palette as a strip and up to five swatches with
// their code and share. A press on a colour searches the library by it in a
// new tab; its menu searches or copies the code, as Ctrl+C does. While the
// palette job has not reached the picture the part says so in the Queue's
// words, and fills in by itself.

import type { JSX } from "preact";
import { useEffect, useState } from "preact/hooks";
import type { FilePalette, JobStatus } from "../api";
import { holdOf, holdWhy, yourPause } from "../holds";
import { t } from "../i18n";
import * as meta from "../metadata";
import { copyColour, searchColourFrom } from "../palettelike";
import * as palettes from "../palettes";
import { openQueue } from "../tabs";
import * as v from "../viewer";
import { Button, Heading, LoadFailed, PaletteStrip, Status, Swatch, pointOf, type MenuEntry, type Point } from "../ui";
import { MenuAt } from "./MenuAt";

export interface ViewerColoursProps {
  /** The file shown, an image. */
  id: number;
  name: string;
}

/** Where a colour's menu opens: at the pointer, or under the swatch for the menu key and Shift+F10. */
function menuPoint(e: MouseEvent): Point {
  if (e.clientX !== 0 || e.clientY !== 0) return pointOf(e);
  const el = e.currentTarget;
  if (!(el instanceof Element)) return pointOf(e);
  const box = el.getBoundingClientRect();
  return { x: box.left, y: box.bottom };
}

/** A colour's menu: search by it, or copy its code. */
type ColourCommand = "search" | "copy";

const colourItems = (hex: string): MenuEntry<ColourCommand>[] => [
  { value: "search", label: t("palette.menu.search"), hint: t("key.open") },
  "-",
  { value: "copy", label: t("palette.menu.copy", { hex }), hint: t("key.copy") },
];

/** Ctrl+C on a focused swatch copies its code. */
function onSwatchKey(e: KeyboardEvent, hex: string): void {
  if (e.ctrlKey && !e.shiftKey && !e.altKey && e.key.toLowerCase() === "c") {
    e.preventDefault();
    e.stopPropagation();
    void copyColour(hex);
  }
}

export interface PaletteShownProps {
  id: number;
  name: string;
  palette: FilePalette;
}

/** The palette: the strip, then each colour with its code and share; none, the dashed strip and why. */
function PaletteShown({ id, name, palette }: PaletteShownProps): JSX.Element {
  const [menu, setMenu] = useState<{ hex: string; at: Point } | null>(null);
  if (palette.swatches.length === 0) {
    return (
      <>
        <PaletteStrip colors={[]} aria-label={t("palette.none.label")} />
        <span class="viewer__colours-note">{t("palette.none")}</span>
      </>
    );
  }
  const search = (hex: string): void => void searchColourFrom(id, hex);
  const bands = palette.swatches.map((sw) => ({
    hex: sw.hex,
    share: sw.share,
    title: t("palette.band.search", { hex: sw.hex, share: palettes.shareText(sw.share) }),
  }));
  return (
    <>
      <PaletteStrip colors={bands} aria-label={t("palette.of", { name })} onPick={search} />
      <div class="viewer__colours-list">
        {palette.swatches.map((sw) => (
          <span key={sw.hex} class="viewer__colour">
            <Swatch
              color={sw.hex}
              size="sm"
              label={sw.hex}
              share={palettes.shareText(sw.share)}
              title={t("palette.swatch.title", { hex: sw.hex })}
              onClick={() => search(sw.hex)}
              onContextMenu={(e) => {
                e.preventDefault();
                setMenu({ hex: sw.hex, at: menuPoint(e) });
              }}
              onKeyDown={(e) => onSwatchKey(e, sw.hex)}
            />
          </span>
        ))}
      </div>
      {menu ? (
        <MenuAt
          at={menu.at}
          label={menu.hex}
          items={colourItems(menu.hex)}
          onSelect={(c) => (c === "search" ? search(menu.hex) : void copyColour(menu.hex))}
          onClose={() => setMenu(null)}
        />
      ) : null}
    </>
  );
}

export interface NotReadProps {
  /** The palette job's line in the Queue; undefined until read. */
  line: JobStatus | undefined;
}

/** "Not read yet", in the Queue's words: by you paused, held and why, or waiting its turn with the images left. */
function NotRead({ line }: NotReadProps): JSX.Element {
  const held = line?.state === "held" || line?.state === "paused" ? holdOf(line.reason) : null;
  if (held) {
    const paused = yourPause(line?.reason);
    return (
      <>
        <Status tone="warn" {...(paused ? { icon: "pause" as const } : {})}>
          {paused ? t("palette.notRead.paused") : t("palette.notRead.held", { why: holdWhy(held.hold, held.program) })}
        </Status>
        <div>
          <Button size="sm" onClick={openQueue}>
            {t("palette.openQueue")}
          </Button>
        </div>
      </>
    );
  }
  const left = line && line.total > line.done ? line.total - line.done : 0;
  return (
    <>
      <Status tone="idle">{t("palette.notRead")}</Status>
      <span class="viewer__colours-note">
        {left > 0 ? t("palette.notRead.left", { count: left }) : t("palette.notRead.body")}
      </span>
    </>
  );
}

/** What is under the heading: nothing while read, the palette, not read yet, or could not load. */
function ColoursBody({ id, name }: ViewerColoursProps): JSX.Element | null {
  const now = palettes.shown.value;
  if (now?.file !== id) return null;
  if (now.failed || !now.palette) {
    return <LoadFailed title={t("palette.failed")} action={t("tabstate.tryAgain")} onAction={palettes.readAgain} />;
  }
  if (!now.palette.made) return <NotRead line={palettes.paletteLine()} />;
  return <PaletteShown id={id} name={name} palette={now.palette} />;
}

export interface LikeButtonProps {
  /** The file shown. */
  id: number;
}

/** Like this palette at the end of the heading; disabled until the colours are read. */
function LikeButton({ id }: LikeButtonProps): JSX.Element {
  const now = palettes.shown.value;
  const ready = now?.file === id && now.palette?.made === true && now.palette.swatches.length > 0;
  return (
    <Button
      size="xs"
      variant="plain"
      icon="palette"
      disabled={!ready}
      title={ready ? t("palette.like.title") : t("palette.like.off")}
      onClick={v.likePalette}
    >
      {t("action.likePalette")}
    </Button>
  );
}

/** The Colours of the picture shown, folding, its heading the same in every state so the panel does not jump. */
export function ViewerColours({ id, name }: ViewerColoursProps): JSX.Element {
  useEffect(() => palettes.read(id), [id]);
  useEffect(() => palettes.forget, []);
  const open = !meta.panel.value.coloursFolded;
  return (
    <section class="viewer__colours" aria-label={t("palette.title")}>
      <Heading
        level={3}
        flush
        title={t("palette.title")}
        open={open}
        onToggle={meta.setColoursOpen}
        toggleLabel={t("palette.fold")}
        end={<LikeButton id={id} />}
      />
      {open ? <ColoursBody id={id} name={name} /> : null}
    </section>
  );
}
