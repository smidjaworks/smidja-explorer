// The colour palettes of the fake API (ADR 0057; boards 78, 79, 80): each
// file's palette as a test sets it, the files like one, and how many
// images have theirs.

import { vi } from "vitest";
import type { FilePalette, PaletteCoverage, PaletteFound, PaletteSwatch, SimilarScope } from "../api";

/** What the fake answers, set by a test. */
export interface PaletteData {
  /** Each file's palette; a file not in it has none yet. */
  palettes: Map<number, PaletteSwatch[]>;
  /** What "like this palette" finds, by the query; nothing until a test says. */
  like: (q: { file: number; scope: SimilarScope; dir: number }) => PaletteFound;
  /** How many images have their palette. */
  coverage: PaletteCoverage;
  /** What a palette read fails with; null answers. */
  fails: Error | null;
}

const empty = (): PaletteData => ({
  palettes: new Map(),
  like: () => ({ made: true, files: [], closeness: [], palettes: [] }),
  coverage: { images: 0, read: 0 },
  fails: null,
});

/** The first colour searched by in a text, as Go marks it; "" for none. */
function firstColour(text: string): string {
  const m = /(?:^|\s)colou?r:#?([0-9a-f]{6})/i.exec(text);
  return m?.[1] ? `#${m[1].toLowerCase()}` : "";
}

/** The palettes of the fake: Palette, Palettes, PaletteLike and Coverage. */
export function fakePalette() {
  const data: PaletteData = empty();
  const of = (file: number, text = ""): FilePalette => {
    const swatches = data.palettes.get(file);
    const want = firstColour(text);
    const matched = swatches?.some((s) => s.hex === want) ? want : "";
    return { file, made: swatches !== undefined, swatches: swatches ?? [], matched };
  };
  const spies = {
    palette: vi.fn(async (file: number): Promise<FilePalette> => {
      await Promise.resolve();
      if (data.fails) throw data.fails;
      return of(file);
    }),
    palettes: vi.fn(async (files: readonly number[], text: string): Promise<FilePalette[]> => {
      await Promise.resolve();
      return files.map((f) => of(f, text));
    }),
    paletteLike: vi.fn(async (file: number, scope: SimilarScope, dir: number): Promise<PaletteFound> => {
      await Promise.resolve();
      if (data.fails) throw data.fails;
      if (!data.palettes.has(file)) return { made: false, files: [], closeness: [], palettes: [] };
      return data.like({ file, scope, dir });
    }),
    paletteCoverage: vi.fn(async (): Promise<PaletteCoverage> => {
      await Promise.resolve();
      return data.coverage;
    }),
  };
  return { spies, data, reset: () => Object.assign(data, empty()) };
}
