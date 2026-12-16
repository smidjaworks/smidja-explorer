// The tiles of the grid fill in when their rows arrive, though each tile
// reads a signal of its own (the tile size) and so is not drawn again with
// the grid around it.

import { fireEvent, render } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

describe("Grid tiles", () => {
  it("show the files once their rows arrive", async () => {
    await startedApp();
    const { Folder } = await import("./Folder");
    const view = render(<Folder />);
    await vi.waitFor(() => expect(view.container.querySelectorAll(".ap-tile")).toHaveLength(3));
    await vi.waitFor(() => expect(view.container.querySelectorAll(".ap-tile--loading")).toHaveLength(0));
  });

  it("show the system's icon and the type for a file without a picture, and the type alone when the icon fails", async () => {
    const { s } = await startedApp();
    await s.openDir(7); // Downloads: the text file 301
    const { Folder } = await import("./Folder");
    const view = render(<Folder />);
    await vi.waitFor(() => expect(view.container.querySelector(".ap-tile__icon")).not.toBeNull());
    const icon = view.container.querySelector(".ap-tile__icon");
    expect(icon?.getAttribute("src")).toMatch(/^\/icon\/txt\?s=\d+$/);
    expect(view.container.querySelector(".ap-tile--kind")?.textContent).toContain("TXT");
    if (icon) fireEvent.error(icon);
    await vi.waitFor(() => expect(view.container.querySelector(".ap-tile__icon")).toBeNull());
    expect(view.container.querySelector(".ap-tile--kind")?.textContent).toContain("TXT");
  });

  it("draw a file turned in the viewer turned, on its side for a quarter turn, with a mark", async () => {
    const { api, s } = await startedApp();
    const rows = await import("../rows");
    const { Folder } = await import("./Folder");
    const view = render(<Folder />);
    await vi.waitFor(() => expect(view.container.querySelectorAll(".ap-tile--loading")).toHaveLength(0));
    const [first, second] = s.ids.value;
    if (first === undefined || second === undefined) throw new Error("no files");
    await api.setTurn(first, 1);
    await api.setTurn(second, 2);
    rows.reread([first, second]);
    await vi.waitFor(() => expect(view.container.querySelectorAll(".ap-tile--turn")).toHaveLength(2));
    const side = view.container.querySelector<HTMLElement>(".ap-tile--side");
    expect(side?.style.getPropertyValue("--tile-turn")).toBe("90deg");
    expect(side?.querySelector(".ap-tile__badge")?.textContent).toBe("90°");
    expect(view.container.querySelectorAll(".ap-tile--side")).toHaveLength(1);
  });

  it("show the format on the badge of a file drawn from its embedded preview, and say so in the tooltip (board 81)", async () => {
    const { fake, s } = await startedApp();
    const rows = await import("../rows");
    const { Folder } = await import("./Folder");
    const view = render(<Folder />);
    await vi.waitFor(() => expect(view.container.querySelectorAll(".ap-tile--loading")).toHaveLength(0));
    const [first] = s.ids.value;
    if (first === undefined) throw new Error("no files");
    fake.standIns.set(first, { source: "embedded-jpeg", width: 1620, height: 1080, adapter: "" });
    rows.reread([first]);
    const name = rows.row(first)?.name ?? "";
    await vi.waitFor(() => expect(view.container.querySelectorAll(".ap-tile__badge")).toHaveLength(1));
    const tile = view.container.querySelector(".ap-tile__badge")?.closest(".ap-tile");
    expect(view.container.querySelector(".ap-tile__badge")?.textContent).toBe("PNG");
    expect(tile?.getAttribute("title")).toBe(`${name}, from the file's embedded preview`);
  });
  it("show a video's length as the badge, and why one has no picture in its tooltip (board 253)", async () => {
    const { fake, s } = await startedApp();
    const [first, second, third] = s.ids.value;
    if (first === undefined || second === undefined || third === undefined) throw new Error("no files");
    fake.videos.set(first, { ms: 84_000, undrawn: "" }).set(second, { ms: 0, undrawn: "no_tool" });
    fake.videos.set(third, { ms: 0, undrawn: "" });
    (await import("../rows")).reread([first, second, third]);
    const { Folder } = await import("./Folder");
    const view = render(<Folder />);
    const titles = (): (string | null)[] =>
      [...view.container.querySelectorAll(".ap-tile")].map((tile) => tile.getAttribute("title"));
    await vi.waitFor(() =>
      expect(titles()).toEqual([
        `film_${first}.mp4, 1:24`,
        `film_${second}.mp4, no picture: video support is not set up, see Settings, Thumbnails`,
        `film_${third}.mp4`,
      ]),
    );
    expect([...view.container.querySelectorAll(".ap-tile__badge")].map((b) => b.textContent)).toEqual(["1:24"]);
    const src = (id: number): string => `img[src^="/thumb/${id}?v=v1"]`;
    expect(view.container.querySelector(src(first))).not.toBeNull();
    fireEvent.error(view.container.querySelector(src(third))!); // not made yet
    await vi.waitFor(() => expect(titles()[2]).toBe(`film_${third}.mp4, no picture yet`));
  });
  describe("of animated files (board 150)", () => {
    /** The open folder drawn, its first two files animated. */
    async function animated() {
      const { api, fake, s } = await startedApp();
      const { Folder } = await import("./Folder");
      const view = render(<Folder />);
      await vi.waitFor(() => expect(view.container.querySelectorAll(".ap-tile--loading")).toHaveLength(0));
      const [first, second] = s.ids.value;
      if (first === undefined || second === undefined) throw new Error("no files");
      fake.animated.set(first, 700).set(second, 1200);
      (await import("../rows")).reread([first, second]);
      await vi.waitFor(() => expect(view.container.querySelectorAll(".ap-tile__badge")).toHaveLength(2));
      const playing = (): string[] =>
        [...view.container.querySelectorAll("img.ap-tile__anim")].map((img) => img.getAttribute("src") ?? "");
      const tile = (n: number): Element => {
        const found = view.container.querySelectorAll(".ap-tile__badge")[n]?.closest(".ap-tile");
        if (!found) throw new Error(`no animated tile ${n}`);
        return found;
      };
      return { api, s, view, first, second, playing, tile };
    }

    it("have their type as a badge and stay still until pointed at", async () => {
      const { view, playing } = await animated();
      expect([...view.container.querySelectorAll(".ap-tile__badge")].map((b) => b.textContent)).toEqual(["PNG", "PNG"]);
      expect(playing()).toEqual([]);
    });

    it("play under the pointer after a moment, one at a time, and stop when it leaves", async () => {
      const { first, second, playing, tile } = await animated();
      fireEvent.mouseEnter(tile(0));
      await vi.waitFor(() => expect(playing()).toEqual([`/anim/${first}?v=`]));
      fireEvent.mouseLeave(tile(0));
      fireEvent.mouseEnter(tile(1));
      expect(playing()).toEqual([]);
      await vi.waitFor(() => expect(playing()).toEqual([`/anim/${second}?v=`]));
      fireEvent.mouseLeave(tile(1));
      expect(playing()).toEqual([]);
    });

    it("play at the cursor while the pointer is on no animated tile", async () => {
      const { s, first, second, playing, tile } = await animated();
      s.selection.value = { ranges: [], anchor: s.dirs().length, cursor: s.dirs().length };
      await vi.waitFor(() => expect(playing()).toEqual([`/anim/${first}?v=`]));
      fireEvent.mouseEnter(tile(1));
      await vi.waitFor(() => expect(playing()).toEqual([`/anim/${second}?v=`]));
      fireEvent.mouseLeave(tile(1));
      await vi.waitFor(() => expect(playing()).toEqual([`/anim/${first}?v=`]));
    });

    it("keep the badge and never play with the setting off", async () => {
      const { api, s, view, playing, tile } = await animated();
      const set = await import("../animations");
      await set.setPlaySetting(false);
      expect(api.saveSettings).toHaveBeenCalledWith(expect.objectContaining({ playAnimations: false }));
      s.selection.value = { ranges: [], anchor: s.dirs().length, cursor: s.dirs().length };
      fireEvent.mouseEnter(tile(1));
      await new Promise((done) => setTimeout(done, 400));
      expect(playing()).toEqual([]);
      expect(view.container.querySelectorAll(".ap-tile__badge")).toHaveLength(2);
    });

    it("keep the still when the animation cannot be made, and do not ask again", async () => {
      const { view, playing, tile } = await animated();
      fireEvent.mouseEnter(tile(0));
      await vi.waitFor(() => expect(playing()).toHaveLength(1));
      const img = view.container.querySelector("img.ap-tile__anim");
      if (img) fireEvent.error(img);
      await vi.waitFor(() => expect(playing()).toEqual([]));
      expect(tile(0).querySelector(".ap-tile__img > img")).not.toBeNull();
      fireEvent.mouseLeave(tile(0));
      fireEvent.mouseEnter(tile(0));
      await new Promise((done) => setTimeout(done, 400));
      expect(playing()).toEqual([]);
    });
  });
});
