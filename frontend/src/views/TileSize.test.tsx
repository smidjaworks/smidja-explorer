// The size of the tiles (board 66) over a fake API: the slider after View in
// Grid only, saying the size; Ctrl+ and Ctrl- step it and the slider
// follows; the browser's grid and the grid of found files both draw the one
// size, and the large thumbnail at the big sizes.

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

async function started() {
  const { api, s } = await startedApp();
  const tiles = await import("../tilesize");
  const { Folder } = await import("./Folder");
  const { Toolbar } = await import("./Toolbar");
  const view = render(
    <>
      <Toolbar />
      <Folder />
    </>,
  );
  await vi.waitFor(() => expect(view.container.querySelectorAll(".ap-tile--loading")).toHaveLength(0));
  return { api, s, tiles, view };
}

const slider = (): HTMLInputElement => {
  const input = screen.getByRole("slider", { name: "Tile size" });
  if (!(input instanceof HTMLInputElement)) throw new Error("not an input");
  return input;
};

/** The height the tiles' pictures are drawn at. */
const pictureHeights = (box: ParentNode): string[] =>
  [...box.querySelectorAll<HTMLElement>(".ap-tile__img")].map((x) => x.style.height);

describe("The size slider", () => {
  it("runs over the six sizes and says the size, 168 pixels at first", async () => {
    await started();
    const input = slider();
    expect(input.min).toBe("0");
    expect(input.max).toBe("5");
    expect(input.value).toBe("1");
    expect(input.getAttribute("aria-valuetext")).toBe("168 pixels");
    expect(input.title).toBe("168 pixels. Bigger and smaller: Ctrl +, Ctrl -");
  });

  it("sets the one size of the grid and keeps it", async () => {
    const { api, view } = await started();
    const input = slider();
    input.value = "5";
    fireEvent.input(input);
    await vi.waitFor(() => expect(slider().getAttribute("aria-valuetext")).toBe("640 pixels"));
    expect(api.saveTileSize).toHaveBeenCalledWith(640);
    const heights = pictureHeights(view.container);
    expect(heights.length).toBeGreaterThan(0);
    expect(heights.every((h) => h === "640px")).toBe(true);
  });

  it("follows Ctrl+ and Ctrl- pressed in a tab with a grid of pictures", async () => {
    const { tiles } = await started();
    const tab = (e: KeyboardEvent): void => void tiles.stepByKey(e); // as Review, Duplicates, Look-alikes and Find similar take them
    window.addEventListener("keydown", tab);
    fireEvent.keyDown(window, { key: "=", ctrlKey: true });
    await vi.waitFor(() => expect(slider().value).toBe("2"));
    fireEvent.keyDown(window, { key: "-", ctrlKey: true });
    fireEvent.keyDown(window, { key: "-", ctrlKey: true });
    await vi.waitFor(() => expect(slider().getAttribute("aria-valuetext")).toBe("120 pixels"));
    window.removeEventListener("keydown", tab);
  });

  it("leaves the bar in List and Details and comes back with Grid", async () => {
    await started();
    const viewmode = await import("../viewmode");
    viewmode.setView("list");
    await vi.waitFor(() => expect(screen.queryByRole("slider", { name: "Tile size" })).toBeNull());
    viewmode.setView("details");
    await vi.waitFor(() => expect(screen.queryByRole("slider", { name: "Tile size" })).toBeNull());
    viewmode.setView("grid");
    await screen.findByRole("slider", { name: "Tile size" });
  });
});

describe("The grid of found files", () => {
  it("draws the one size and the large thumbnail at the big sizes", async () => {
    const { api, tiles } = await started();
    const rows = (await api.rows([101, 102])).map((r) => ({ ...r, thumbV: "v1" })); // with thumbnails
    const sel = await import("../selection");
    const { FoundTiles } = await import("./FoundTiles");
    const noop = (): void => undefined;
    const found = render(
      <FoundTiles
        rows={rows}
        selection={sel.none}
        listKey="found"
        aria-label="Found"
        onClick={noop}
        onMove={noop}
        onOpen={noop}
        onMenu={noop}
      />,
    );
    const grid = found.container;
    await vi.waitFor(() => expect(pictureHeights(grid)).toEqual(["168px", "168px"]));
    expect(grid.querySelector(".ap-tile__img img")?.getAttribute("src") ?? "").not.toMatch(/&s=l$/);
    tiles.setSize(480);
    await vi.waitFor(() => expect(pictureHeights(grid)).toEqual(["480px", "480px"]));
    expect(grid.querySelector(".ap-tile__img img")?.getAttribute("src") ?? "").toMatch(/&s=l$/);
  });
});
