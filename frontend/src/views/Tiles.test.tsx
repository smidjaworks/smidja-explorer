// The tiles of the grid fill in when their rows arrive, though each tile
// reads a signal of its own (the tile size) and so is not drawn again with
// the grid around it.

import { fireEvent, render } from "@testing-library/preact";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";
import { fakeLayout, type FakeLayout } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

let layout: FakeLayout;
beforeEach(() => {
  layout = fakeLayout({ width: 1200, height: 800 });
});
afterEach(() => layout.restore());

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
});
