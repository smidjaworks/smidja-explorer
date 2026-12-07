// The viewer's Colours (design boards 79 and 88): a part of the panel after
// the tags and their suggestions, before the note, for images only. A
// Disclosure like every part, folded to its count of colours and kept with
// the panel's folds; under it the one Palette: the strip, then each colour's
// code and share in one wrapping line. A press on a colour searches the
// library by it in a new tab; its menu searches or copies the code, as
// Ctrl+C does. Like this palette is in the viewer's bar, after Find
// similar. While the palette job has not reached the picture the part says
// so in the Queue's words, and fills in by itself.

import type { JSX } from "preact";
import { useEffect, useState } from "preact/hooks";
import type { FilePalette, JobStatus } from "../api";
import { handle, run, type CommandId, type SwatchTarget } from "../commands";
import { holdOf, holdWhy, yourPause } from "../holds";
import { t } from "../i18n";
import { commandFor } from "../keymap";
import * as meta from "../metadata";
import { copyColour, searchColourFrom } from "../palettelike";
import * as palettes from "../palettes";
import { openQueue } from "../tabs";
import { Button, Disclosure, LoadFailed, Palette, Status, pointOf, type MenuEntry, type Point } from "../ui";
import { commandItem } from "./commandLines";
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

/** What a colour's menu runs: the commands of a colour (commands.ts). */
type ColourCommand = CommandId<"swatch">;

/** What a colour's commands do: the library searched by it in a new tab, from the picture it is of; its code copied. */
handle("swatch", {
  search: ({ file, hex }) => void searchColourFrom(file, hex),
  copy: { run: ({ hex }) => void copyColour(hex), label: ({ hex }) => t("palette.menu.copy", { hex }) },
});

/** A colour's menu: search by it, or copy its code. */
const colourItems = (on: SwatchTarget): MenuEntry<ColourCommand>[] => [
  commandItem("swatch", "search", {}, on),
  "-",
  commandItem("swatch", "copy", {}, on),
];

/** Ctrl+C on a focused code copies it. */
function onCodeKey(file: number, hex: string, e: KeyboardEvent): void {
  const command = commandFor("swatch", e);
  if (command === undefined) return;
  e.preventDefault();
  e.stopPropagation();
  run("swatch", command, { file, hex });
}

export interface PaletteShownProps {
  id: number;
  name: string;
  palette: FilePalette;
}

/** The palette: the strip, then each colour's code and share; none, the dashed strip and why. */
function PaletteShown({ id, name, palette }: PaletteShownProps): JSX.Element {
  const [menu, setMenu] = useState<{ hex: string; at: Point } | null>(null);
  if (palette.swatches.length === 0) {
    return <Palette colors={[]} aria-label={t("palette.none.label")} empty={t("palette.none")} />;
  }
  const colors = palette.swatches.map((sw) => ({
    hex: sw.hex,
    share: sw.share,
    shareText: palettes.shareText(sw.share),
    title: t("palette.band.search", { hex: sw.hex, share: palettes.shareText(sw.share) }),
  }));
  return (
    <>
      <Palette
        colors={colors}
        aria-label={t("palette.of", { name })}
        onPick={(hex) => run("swatch", "search", { file: id, hex })}
        onMenu={(hex, e) => setMenu({ hex, at: menuPoint(e) })}
        onCodeKey={(hex, e) => onCodeKey(id, hex, e)}
      />
      {menu ? (
        <MenuAt
          at={menu.at}
          label={menu.hex}
          items={colourItems({ file: id, hex: menu.hex })}
          onSelect={(c) => run("swatch", c, { file: id, hex: menu.hex })}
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

/** The folded part on one line: how many colours, or that they are not read yet. */
function summary(id: number): string {
  const now = palettes.shown.value;
  if (now?.file !== id || now.failed || !now.palette) return "";
  if (!now.palette.made) return t("palette.notRead");
  const count = now.palette.swatches.length;
  return count === 0 ? t("palette.none.label") : t("palette.count", { count });
}

/** The Colours of the picture shown, a part that folds, the same in every state so the panel does not jump. */
export function ViewerColours({ id, name }: ViewerColoursProps): JSX.Element {
  useEffect(() => palettes.read(id), [id]);
  useEffect(() => palettes.forget, []);
  return (
    <Disclosure
      title={t("palette.title")}
      open={meta.isOpen("colours")}
      onToggle={(open) => meta.setOpen("colours", open)}
      summary={summary(id)}
    >
      <ColoursBody id={id} name={name} />
    </Disclosure>
  );
}
