// The UI's calls to Go: the colour palettes (ADR 0057; boards 78, 79, 80).
// Only the files of this folder talk to Go (ADR 0019).

import type {
  FilePalette as FilePaletteDTO,
  FileRow,
  PaletteCoverage,
  PaletteSwatch,
} from "../../bindings/reflib/internal/api/models";
import * as PaletteService from "../../bindings/reflib/internal/app/feature/palettes/paletteservice";
import type { Stoppable } from "./core";
import type { SimilarScope } from "./similar";

export type { PaletteCoverage, PaletteSwatch };

/** A file's palette, the largest share first; made is false while it has none yet. matched is the band a colour search marks, "" for none. */
export interface FilePalette {
  file: number;
  made: boolean;
  swatches: PaletteSwatch[];
  matched: string;
}

/** How alike a file found is to the palette asked about (board 80): very close, close, somewhat alike. */
export type Closeness = "very_close" | "close" | "somewhat";
const CLOSENESS: readonly Closeness[] = ["very_close", "close", "somewhat"];
const closenessOf = (code: string): Closeness => CLOSENESS.find((c) => c === code) ?? "somewhat";

/** The files with a palette like a file's, most alike first: each one's closeness and palette, in their order; made is false while the file asked about has none. */
export interface PaletteFound {
  made: boolean;
  files: FileRow[];
  closeness: Closeness[];
  palettes: FilePalette[];
}

/** A palette with its lists never null. */
const paletteOf = (p: FilePaletteDTO): FilePalette => ({ ...p, swatches: p.swatches ?? [] });

/** The palette of a file, for the viewer's Colours (board 79). */
export const palette = (file: number): Promise<FilePalette> => PaletteService.Palette(file).then(paletteOf);

/** The palettes of the rows on screen, in their order; with the text of a colour search, each one's band marked. */
export async function palettes(files: readonly number[], text: string): Promise<FilePalette[]> {
  const got = (await PaletteService.Palettes([...files], text)) ?? [];
  return got.map(paletteOf);
}

/** The best 200 files whose palette is like the file's, in the scope (board 80); dir is the folder of the scope. */
export const paletteLike = (file: number, scope: SimilarScope, dir: number): Stoppable<PaletteFound> =>
  PaletteService.PaletteLike({ file, scope, dir, limit: 0 }).then((res) => ({
    made: res.made,
    files: res.files ?? [],
    closeness: (res.closeness ?? []).map(closenessOf),
    palettes: (res.palettes ?? []).map(paletteOf),
  }));

/** How many images get a palette and how many have theirs. */
export const paletteCoverage = (): Promise<PaletteCoverage> => PaletteService.Coverage();
