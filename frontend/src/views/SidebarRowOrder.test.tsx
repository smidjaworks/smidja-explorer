// The rows inside the sidebar's sections in the owner's order (board 123),
// over a fake API: the sites by count until a row is moved in the sidebar,
// then in Your order; Settings › Sidebar's Inside the sections with the
// choice, one row and Default order; the kinds in order in Settings › Tags.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { openSettingsAt, startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The names of a list's rows, in order. */
const rowNames = (list: HTMLElement): string[] =>
  [...list.querySelectorAll(".ap-reorder__press .ap-row__label")].map((el) => el.textContent ?? "");

/** The app over a new fake disk with Pictures (4) a library folder and three sites. */
async function withSites() {
  const app = await startedApp(async () => {
    const controls = (await import("../test/fakeApi")).controlsOf(await import("../api"));
    controls.libraryFolder(4);
    controls.sources.sites = [
      { site: "x", name: "Twitter/X", files: 120 },
      { site: "pixiv", name: "Pixiv", files: 800 },
      { site: "danbooru", name: "Danbooru", files: 300 },
      { site: "-", name: "", files: 61032 },
    ];
  });
  await (await import("../sources")).load();
  return app;
}

/** Settings › Sidebar's block of the rows inside the sections. */
async function insideTheSections(): Promise<HTMLElement> {
  await openSettingsAt("Sidebar");
  const block = (await screen.findByText("Inside the sections")).closest<HTMLElement>(".settings__block");
  if (!block) throw new Error("no block");
  return block;
}

/** Opens one section's Disclosure in a block. */
function openSection(block: HTMLElement, name: string): HTMLElement {
  fireEvent.click(within(block).getByRole("button", { name: new RegExp(`^${name}`) }));
  const region = within(block).getByRole("region", { name });
  return region;
}

describe("the rows of the sidebar's sections (board 123)", () => {
  it("draws the sites by count, Not known last, and a move in the sidebar makes Your order", async () => {
    const { api } = await withSites();
    const { Sidebar } = await import("./Sidebar");
    render(<Sidebar />);
    const list = await screen.findByRole("list", { name: "Sites" });
    expect(rowNames(list)).toEqual(["Pixiv", "Danbooru", "Twitter/X"]);
    fireEvent.keyDown(within(list).getByRole("button", { name: /Pixiv/ }), {
      key: "ArrowDown",
      ctrlKey: true,
      shiftKey: true,
    });
    await vi.waitFor(() =>
      expect(api.saveItemOrder).toHaveBeenLastCalledWith("sites", { sort: "own", keys: ["danbooru", "pixiv", "x"] }),
    );
    expect(rowNames(await screen.findByRole("list", { name: "Sites" }))).toEqual(["Danbooru", "Pixiv", "Twitter/X"]);
    expect(screen.getByRole("button", { name: /Not known/ })).toBeTruthy();
  });

  it("chooses a site's order in Settings › Sidebar, Your order once there is one, and Default order", async () => {
    const { api } = await withSites();
    const sites = openSection(await insideTheSections(), "Sites");
    const choice = within(sites).getByRole("radiogroup", { name: "The order of Sites" });
    expect(
      within(choice)
        .getAllByRole("radio")
        .map((b) => b.textContent),
    ).toEqual(["By count", "By name"]);
    fireEvent.click(within(choice).getByRole("radio", { name: "By name" }));
    await vi.waitFor(() => expect(api.saveItemOrder).toHaveBeenLastCalledWith("sites", { sort: "name", keys: [] }));
    expect(rowNames(within(sites).getByRole("list", { name: "The rows of Sites" }))).toEqual([
      "Danbooru",
      "Pixiv",
      "Twitter/X",
    ]);
    fireEvent.keyDown(within(sites).getByRole("button", { name: /Twitter/ }), {
      key: "ArrowUp",
      ctrlKey: true,
      shiftKey: true,
    });
    await vi.waitFor(() => expect(within(sites).getByRole("radio", { name: "Your order" })).toBeTruthy());
    fireEvent.click(within(sites).getByRole("button", { name: "Default order" }));
    await vi.waitFor(() => expect(api.saveItemOrder).toHaveBeenLastCalledWith("sites", { sort: "", keys: [] }));
  });

  it("says when a section has no row or only one, and that the batches are not ordered", async () => {
    const { api } = await withSites();
    await api.pinDir(4, 0);
    await (await import("../pins")).load();
    const block = await insideTheSections();
    const library = openSection(block, "Library folders");
    expect(within(library).getByText("No library folders yet.")).toBeTruthy();
    const pinned = openSection(block, "Pinned");
    expect(within(pinned).getByText("Only one: nothing to order yet.")).toBeTruthy();
    expect(within(pinned).queryByText("Drag, or Ctrl+Shift+Up and Down, to order")).toBeNull();
    const batches = openSection(block, "Batches");
    expect(within(batches).getByText(/always newest first/)).toBeTruthy();
  });

  it("orders To sort out's rows, which Back to the defaults puts back", async () => {
    const { api } = await startedApp();
    const block = await insideTheSections();
    const work = openSection(block, "To sort out");
    const list = within(work).getByRole("list", { name: "The rows of To sort out" });
    expect(rowNames(list)).toEqual([
      "To review",
      "Duplicates",
      "Look-alikes",
      "This might be a sequence",
      "Missing files",
    ]);
    fireEvent.keyDown(within(list).getByRole("button", { name: /Missing files/ }), {
      key: "ArrowUp",
      ctrlKey: true,
      shiftKey: true,
    });
    await vi.waitFor(() =>
      expect(api.saveItemOrder).toHaveBeenLastCalledWith("work", {
        sort: "own",
        keys: ["review", "dupes", "lookalikes", "missing", "sequences"],
      }),
    );
    fireEvent.click(screen.getByRole("button", { name: "Back to the defaults" }));
    await vi.waitFor(() => expect(api.saveSidebarOrder).toHaveBeenCalled());
    await vi.waitFor(() => expect(api.saveItemOrder).toHaveBeenLastCalledWith("work", { sort: "", keys: [] }));
  });

  it("orders In the pictures' two rows, People first by default (board 153)", async () => {
    const { api } = await startedApp();
    const block = await insideTheSections();
    const pictures = openSection(block, "In the pictures");
    const list = within(pictures).getByRole("list", { name: "The rows of In the pictures" });
    expect(rowNames(list)).toEqual(["People", "Descriptions"]);
    fireEvent.keyDown(within(list).getByRole("button", { name: /Descriptions/ }), {
      key: "ArrowUp",
      ctrlKey: true,
      shiftKey: true,
    });
    await vi.waitFor(() =>
      expect(api.saveItemOrder).toHaveBeenLastCalledWith("pictures", { sort: "own", keys: ["descriptions", "people"] }),
    );
  });
});

describe("the kinds in order (Settings › Tags, board 123)", () => {
  it("moves a kind, which the table of kinds follows, and goes back to the default order", async () => {
    const { api } = await startedApp();
    await openSettingsAt("Tags");
    const list = await screen.findByRole("list", { name: "The kinds in order" });
    expect(rowNames(list).slice(0, 2)).toEqual(["Character", "Series"]);
    fireEvent.keyDown(within(list).getByRole("button", { name: /Character/ }), {
      key: "ArrowDown",
      ctrlKey: true,
      shiftKey: true,
    });
    await vi.waitFor(() => expect(api.saveItemOrder.mock.lastCall?.[0]).toBe("kinds"));
    expect(api.saveItemOrder.mock.lastCall?.[1].keys?.slice(0, 2)).toEqual(["series", "character"]);
    const table = screen.getByRole("table", { name: /kind/i });
    expect(within(table).getAllByRole("row")[1]?.textContent).toContain("Series");
    fireEvent.click(screen.getByRole("button", { name: "Default order" }));
    await vi.waitFor(() => expect(api.saveItemOrder).toHaveBeenLastCalledWith("kinds", { sort: "", keys: [] }));
  });
});
