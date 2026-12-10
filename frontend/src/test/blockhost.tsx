// A host for the blocks' tests: records what the blocks ask of the place,
// and draws a view in a theme. Used by the tests only.

import { render, type RenderResult } from "@testing-library/preact";
import type { JSX } from "preact";
import { vi, type Mock } from "vitest";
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

/** Draws blocks inside a root of the given theme. */
export function drawBlocks(
  blocks: readonly Block[],
  host: BlockHost = testHost(),
  theme: "paper" | "graphite" = "paper",
): RenderResult {
  document.documentElement.dataset["theme"] = theme;
  return render(<ViewBlocks blocks={blocks} host={host} />);
}

/**
 * The classes a block draws with in each theme: the system's own (ap-, xb-),
 * the same in both, and no colour typed in a style.
 */
export function themeClasses(blocks: readonly Block[]): { paper: string[]; graphite: string[]; inlineColour: boolean } {
  const seen = (theme: "paper" | "graphite"): { classes: string[]; colour: boolean } => {
    const { container, unmount } = drawBlocks(blocks, testHost(), theme);
    const all = [...container.querySelectorAll<HTMLElement>("*")];
    const classes = [...new Set(all.flatMap((el) => [...el.classList]))].sort();
    const colour = all.some((el) => /color|background/.test(el.getAttribute("style") ?? ""));
    unmount();
    return { classes, colour };
  };
  const paper = seen("paper");
  const graphite = seen("graphite");
  delete document.documentElement.dataset["theme"];
  return { paper: paper.classes, graphite: graphite.classes, inlineColour: paper.colour || graphite.colour };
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
