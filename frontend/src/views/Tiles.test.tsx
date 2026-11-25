// The tiles of the grid fill in when their rows arrive, though each tile
// reads a signal of its own (the tile size) and so is not drawn again with
// the grid around it.

import { render } from "@testing-library/preact";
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
});
