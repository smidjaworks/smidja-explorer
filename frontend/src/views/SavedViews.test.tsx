// The saved views in the sidebar (board 40): a click opens one, a view whose
// folder is gone looks again instead, and the menu offers what each can do.

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { SavedView } from "../api";
import { startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The sidebar's views drawn: Armour and Poses, which look in the whole library. */
async function drawn() {
  const app = await startedApp();
  app.fake.libraryFolder(4); // a view of the whole library is listed in a library folder
  app.s.refresh();
  await vi.waitFor(() => expect(app.s.location.value?.dir.library).toBe(true));
  const views = await import("../savedviews");
  const { SavedViews, viewItems } = await import("./SavedViews");
  for (const name of ["Armour", "Poses"]) {
    const query = { text: name.toLowerCase(), scope: "library", kinds: [], order: [], view: "grid", size: "240" };
    await app.api.saveView({ name, query, dir: 0 });
  }
  await views.load();
  render(<SavedViews />);
  return { ...app, views, viewItems };
}

type Drawn = Awaited<ReturnType<typeof drawn>>;

function nth(views: Drawn["views"], at: number): SavedView {
  const view = views.list.value[at];
  if (!view) throw new Error(`no view ${at}`);
  return view;
}

/** The folder of the first view goes, as its drive was taken out. */
function goesAway(views: Drawn["views"]): void {
  views.list.value = views.list.value.map((v, i) => (i === 0 ? { ...v, away: "folder" } : v));
}

/** The commands of a view's menu that can be run, without the lines between. */
const offered = (d: Drawn, view: SavedView): string[] =>
  d.viewItems(view).flatMap((e) => (e === "-" || !("value" in e) || e.disabled ? [] : [String(e.value)]));

describe("SavedViews", () => {
  it("opens the view that is clicked, with its line and where it looks in the tooltip", async () => {
    const { views } = await drawn();
    const filtering = await import("../filtering");
    expect(screen.getByTitle("armour · whole library")).toBeTruthy();
    fireEvent.click(screen.getByText("Poses"));
    await vi.waitFor(() => expect(filtering.filter.value.savedView).toBe(nth(views, 1).id));
    expect(filtering.filter.value.text).toBe("poses");
  });

  it("does not open a view whose folder is gone: a click counts again", async () => {
    const { api, views } = await drawn();
    const filtering = await import("../filtering");
    goesAway(views);
    await screen.findByText("Not found");
    const counted = api.filesIn.mock.calls.length;
    fireEvent.click(screen.getByText("Armour"));
    await vi.waitFor(() => expect(api.filesIn.mock.calls.length).toBeGreaterThan(counted));
    expect(filtering.filter.value.savedView).not.toBe(nth(views, 0).id);
  });

  it("offers the ends of the list only the way there is, and a view that is away its own two", async () => {
    const d = await drawn();
    expect(offered(d, nth(d.views, 0))).toEqual(["open", "newTab", "rename", "down", "delete"]);
    expect(offered(d, nth(d.views, 1))).toEqual(["open", "newTab", "rename", "up", "delete"]);
    goesAway(d.views);
    expect(offered(d, nth(d.views, 0))).toEqual(["lookAgain", "wholeLibrary", "rename", "delete"]);
  });

  it("renames in place by F2, and keeps the name typed", async () => {
    const { api, views } = await drawn();
    const id = nth(views, 0).id;
    fireEvent.keyDown(screen.getByText("Armour"), { key: "F2" });
    const field = await screen.findByRole("textbox", { name: "Name of the view" });
    fireEvent.input(field, { target: { value: "Plate armour" } });
    fireEvent.keyDown(field, { key: "Enter" });
    await vi.waitFor(() =>
      expect(api.updateView).toHaveBeenCalledWith(id, expect.objectContaining({ name: "Plate armour" })),
    );
    expect(await screen.findByText("Plate armour")).toBeTruthy();
  });

  it("moves and deletes by the menu's commands", async () => {
    const { api, views } = await drawn();
    const { run } = await import("../commands");
    const [first, second] = [nth(views, 0), nth(views, 1)];
    run("savedView", "down", first);
    await vi.waitFor(() => expect(api.moveView).toHaveBeenCalledWith(first.id, 1));
    run("savedView", "delete", second);
    await vi.waitFor(() => expect(views.list.value.map((v) => v.name)).toEqual(["Armour"]));
  });
});
