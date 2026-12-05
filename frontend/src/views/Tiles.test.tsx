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
});
