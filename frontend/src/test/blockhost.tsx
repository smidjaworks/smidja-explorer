// A host for the blocks' tests: records what the blocks ask of the place,
// and draws a view. Used by the tests only.

import { render, type RenderResult } from "@testing-library/preact";
import type { JSX } from "preact";
import { expect, vi, type Mock } from "vitest";
import type { BlockHost, FileInfo, Place, Press, TagInputProps } from "../ui/blocks/host";
import type { Block } from "../ui/blocks/types";
import { ViewBlocks } from "../ui/blocks/ViewBlocks";

/** A host whose doings are mocks. */
export interface TestHost extends BlockHost {
  press: Mock<(press: Press) => void>;
  copy: Mock<(text: string) => void>;
  openLink: Mock<(url: string) => void>;
  openFile: Mock<(ref: number) => void>;
  openTag: Mock<(name: string) => void>;
  searchColour: Mock<(hex: string) => void>;
}

/** The files the test library has: 101 to 103, named and with a thumbnail. */
const FILES: Readonly<Record<number, FileInfo>> = {
  101: { name: "knight_01.jpg", src: "thumb/101" },
  102: { name: "knight_02.jpg", src: "thumb/102" },
  103: { name: "sketch.png" },
};

/** A test host in a place, with what the test changes. */
export function testHost(
  place: Place = "viewer",
  more: Partial<Omit<BlockHost, "press" | "copy" | "openLink" | "openFile" | "openTag" | "searchColour">> = {},
): TestHost {
  return {
    place,
    press: vi.fn<(press: Press) => void>(),
    busy: new Set<string>(),
    copy: vi.fn<(text: string) => void>(),
    openLink: vi.fn<(url: string) => void>(),
    file: (ref: number) => FILES[ref],
    openFile: vi.fn<(ref: number) => void>(),
    knownTags: new Set(["cat"]),
    openTag: vi.fn<(name: string) => void>(),
    searchColour: vi.fn<(hex: string) => void>(),
    ...more,
  };
}

/** Draws blocks. */
export function drawBlocks(blocks: readonly Block[], host: BlockHost = testHost()): RenderResult {
  return render(<ViewBlocks blocks={blocks} host={host} />);
}

/**
 * What blocks draw with: every class on their elements, and every inline style
 * that types a colour. Blocks never read the theme (the system's tokens do), so
 * one drawing tells it for both themes.
 */
export function drawnLook(blocks: readonly Block[]): { classes: string[]; colours: string[] } {
  const { container, unmount } = drawBlocks(blocks);
  const all = [...container.querySelectorAll<HTMLElement>("*")];
  const classes = [...new Set(all.flatMap((el) => [...el.classList]))].sort();
  const colours = all.map((el) => el.getAttribute("style") ?? "").filter((style) => /color|background/.test(style));
  unmount();
  return { classes, colours };
}

/** A block, the class of the system it must draw with (a pattern: one of a family), and the colour data gave it, if any. */
export interface LookCase {
  name: string;
  block: Block;
  want: string | RegExp;
  colour?: string;
}

/** Checks a block's look: the system's class, and no colour typed in a style but the one from data. */
export function expectSystemLook({ block, want, colour }: LookCase): void {
  const look = drawnLook([block]);
  if (typeof want === "string") expect(look.classes).toContain(want);
  else expect(look.classes.some((c) => want.test(c))).toBe(true);
  if (colour === undefined) expect(look.colours).toEqual([]);
  else {
    expect(look.colours.length).toBeGreaterThan(0);
    expect(look.colours.every((style) => style.toLowerCase().includes(colour))).toBe(true);
  }
}

/** A tag input for the tests: a text box that adds what is typed on Enter, the chips before it. */
export function testTagInput({ label, names, onAdd, chips }: TagInputProps): JSX.Element {
  return (
    <div data-names={names.join(",")}>
      {chips}
      <input
        aria-label={label}
        onKeyDown={(e) => {
          if (e.key === "Enter") onAdd(e.currentTarget.value, true);
        }}
      />
    </div>
  );
}
