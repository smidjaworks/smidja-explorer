import { render } from "@testing-library/preact";
import { describe, expect, it } from "vitest";
import { GridTile } from "./GridTile";
import { ListRow } from "./ListRow";
import { Marked, markParts, markRanges } from "./Marked";

/** The marked pieces of a rendered Marked, in order. */
const marked = (container: Element): string[] =>
  [...container.querySelectorAll("mark")].map((m) => m.textContent ?? "");

describe("markRanges", () => {
  it("keeps separate ranges, in order", () => {
    expect(
      markRanges(
        [
          { start: 14, end: 19 },
          { start: 7, end: 13 },
        ],
        27,
      ),
    ).toEqual([
      { start: 7, end: 13 },
      { start: 14, end: 19 },
    ]);
  });

  it("joins ranges that overlap, touch or lie inside another", () => {
    const marks = [
      { start: 2, end: 6 },
      { start: 4, end: 8 },
      { start: 8, end: 9 },
      { start: 3, end: 5 },
    ];
    expect(markRanges(marks, 20)).toEqual([{ start: 2, end: 9 }]);
  });

  it("cuts ranges to the text and drops those outside it", () => {
    const marks = [
      { start: -4, end: 2 },
      { start: 5, end: 99 },
      { start: 30, end: 40 },
      { start: -9, end: -1 },
    ];
    expect(markRanges(marks, 8)).toEqual([
      { start: 0, end: 2 },
      { start: 5, end: 8 },
    ]);
  });

  it("drops empty, backward and not-a-number ranges", () => {
    const marks = [
      { start: 3, end: 3 },
      { start: 5, end: 2 },
      { start: Number.NaN, end: 4 },
    ];
    expect(markRanges(marks, 8)).toEqual([]);
  });

  it("does not change the ranges it is given", () => {
    const marks = [
      { start: 0, end: 3 },
      { start: 2, end: 5 },
    ];
    markRanges(marks, 8);
    expect(marks).toEqual([
      { start: 0, end: 3 },
      { start: 2, end: 5 },
    ]);
  });
});

describe("markParts", () => {
  it("gives the whole text back, the marked pieces flagged", () => {
    const parts = markParts("Title: Golden armor at dusk", [
      { start: 7, end: 13 },
      { start: 14, end: 19 },
    ]);
    expect(parts).toEqual([
      { text: "Title: ", marked: false },
      { text: "Golden", marked: true },
      { text: " ", marked: false },
      { text: "armor", marked: true },
      { text: " at dusk", marked: false },
    ]);
    expect(parts.map((p) => p.text).join("")).toBe("Title: Golden armor at dusk");
  });

  it("gives an empty text no pieces, and a text without marks one", () => {
    expect(markParts("", [{ start: 0, end: 4 }])).toEqual([]);
    expect(markParts("plain", [])).toEqual([{ text: "plain", marked: false }]);
  });
});

describe("Marked", () => {
  it("marks the ranges and keeps the rest as text", () => {
    const { container } = render(
      <Marked
        text="Title: Golden armor at dusk"
        marks={[
          { start: 7, end: 13 },
          { start: 14, end: 19 },
        ]}
      />,
    );
    expect(container.textContent).toBe("Title: Golden armor at dusk");
    expect(marked(container)).toEqual(["Golden", "armor"]);
    expect(container.querySelector("mark")?.className).toBe("ap-mark");
  });

  it("shows markup in the text as text, never as elements", () => {
    const text = '<img src=x onerror="alert(1)"><b>bold</b>';
    const { container } = render(<Marked text={text} marks={[{ start: 0, end: 4 }]} />);
    expect(container.textContent).toBe(text);
    expect(container.querySelector("img")).toBeNull();
    expect(container.querySelector("b")).toBeNull();
    expect(marked(container)).toEqual(["<img"]);
  });

  it("draws an empty text and a text with nothing to mark", () => {
    const { container: empty } = render(<Marked text="" marks={[{ start: 0, end: 3 }]} />);
    expect(empty.textContent).toBe("");
    expect(marked(empty)).toEqual([]);
    const { container: plain } = render(<Marked text="dusk" marks={[]} />);
    expect(plain.textContent).toBe("dusk");
    expect(marked(plain)).toEqual([]);
  });

  it("goes where a tile's caption and a list cell take text", () => {
    const words = <Marked text="Tag: armor" marks={[{ start: 5, end: 10 }]} />;
    const { container: tile } = render(<GridTile label={words} />);
    expect(tile.querySelector(".ap-tile__label mark")?.textContent).toBe("armor");
    const { container: row } = render(<ListRow cells={["a.png", { text: words }]} />);
    expect(row.querySelector('[role="cell"] mark')?.textContent).toBe("armor");
  });
});
