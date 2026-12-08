// Drags inside the page as the owner makes them, by the pointer (pagedrag.ts,
// ADR 0022), over the app's own sources and targets, none of which knows the
// drag is not the browser's: a tile onto a folder of the tree (a move, Ctrl a
// copy), onto a tag in the sidebar, a row of Settings put in another place,
// and Escape, which cancels the drag and leaves the viewer open. Pictures
// (folder 4) is open: Art and Empty, then the files 103, 102, 101.

import { render, screen, within } from "@testing-library/preact";
import { afterEach, describe, expect, it, vi } from "vitest";
import { openSettingsAt, startedApp } from "../test/app";
import { layoutEachTest } from "../test/layout";
import { key, moveTo, release, startDrag, stubDrag } from "../test/pointerdrag";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

afterEach(async () => {
  (await import("../pagedrag")).reset();
  vi.unstubAllGlobals();
});

/** The whole app drawn over a fake disk with the tag dusk on 102 and 103, drags inside the page listened to. */
async function drawn() {
  const app = await startedApp(async (fake) => {
    await fake.addNewTag([102, 103], "dusk");
  });
  const tagging = await import("../tagging");
  await tagging.readVocabulary();
  tagging.start();
  const pagedrag = await import("../pagedrag");
  pagedrag.install();
  const drag = await import("../dragging");
  const { App } = await import("./App");
  render(<App />);
  const pointing = stubDrag();
  return { ...app, drag, pagedrag, tagging, ...pointing };
}

/** The tile of a file, by its name. */
async function tileOf(name: string): Promise<HTMLElement> {
  const label = await screen.findByText(name, { selector: ".entry *" });
  const tile = label.closest<HTMLElement>(".entry");
  if (!tile) throw new Error(`no tile for ${name}`);
  return tile;
}

/** The row of a folder in the tree, by its name. */
async function treeFolder(name: string): Promise<HTMLElement> {
  const tree = document.querySelector<HTMLElement>(".tree");
  if (!tree) throw new Error("no tree");
  return within(tree).findByRole("treeitem", { name: new RegExp(`^${name}`) });
}

describe("a tile dragged onto a folder of the tree", () => {
  it("moves the file there, the label by the pointer saying so", async () => {
    const app = await drawn();
    const art = await treeFolder("Downloads");
    await startDrag(await tileOf("file_102.png"));
    app.under(art);
    await moveTo(60, 300);
    expect(app.drag.hint.value).toMatchObject({ op: "move", count: 1, dest: "Downloads" });
    expect(document.documentElement.dataset["pageDrag"]).toBe("move");
    await release(60, 300);
    await vi.waitFor(() => expect(app.api.moveTo).toHaveBeenCalledWith([102], [], 7));
    expect(app.drag.hint.value).toBeNull();
  });

  it("copies it with Ctrl, pressed during the drag", async () => {
    const app = await drawn();
    const art = await treeFolder("Downloads");
    await startDrag(await tileOf("file_102.png"));
    app.under(art);
    await moveTo(60, 300);
    key("keydown", "Control", { ctrlKey: true });
    expect(app.drag.hint.value).toMatchObject({ op: "copy" });
    await release(60, 300, { ctrlKey: true });
    await vi.waitFor(() => expect(app.api.copyTo).toHaveBeenCalledWith([102], [], 7));
    expect(app.api.moveTo).not.toHaveBeenCalled();
  });
});

describe("a tile dragged onto a tag of the sidebar", () => {
  it("gives the file the tag", async () => {
    const app = await drawn();
    const side = within(await screen.findByRole("region", { name: "Tags in this view" }));
    const dusk = await side.findByRole("button", { name: /^dusk/ });
    await startDrag(await tileOf("file_101.png"));
    app.under(dusk);
    await moveTo(60, 500);
    expect(app.drag.hint.value?.tag).toMatchObject({ name: "dusk", count: 1 });
    await release(60, 500);
    const id = app.tagging.vocabulary.value.find((x) => x.name === "dusk")?.id;
    await vi.waitFor(() => expect(app.api.addTag).toHaveBeenCalledWith([101], id));
  });
});

describe("Escape during a drag", () => {
  it("cancels it, nothing dropped, and the viewer stays open", async () => {
    const app = await drawn();
    const viewer = await import("../viewer");
    const art = await treeFolder("Downloads");
    const tile = await tileOf("file_102.png");
    viewer.open(102);
    await vi.waitFor(() => expect(viewer.isOpen()).toBe(true));
    await startDrag(tile);
    app.under(art);
    await moveTo(60, 300);
    key("keydown", "Escape");
    expect(viewer.isOpen()).toBe(true);
    expect(app.pagedrag.dragging()).toBe(false);
    expect(app.drag.hint.value).toBeNull();
    await release(60, 300);
    expect(app.api.moveTo).not.toHaveBeenCalled();
    key("keydown", "Escape"); // with no drag, Escape is the viewer's again
    await vi.waitFor(() => expect(viewer.isOpen()).toBe(false));
  });
});

describe("a row of Settings › Sidebar", () => {
  /** The rows of the sections' order in Settings › Sidebar, as their names. */
  const rowsOf = (list: Element): HTMLElement[] =>
    Array.from(list.querySelectorAll<HTMLElement>("li[draggable='true']"));

  it("goes where it is dropped, the drop line showing where", async () => {
    await startedApp();
    const pagedrag = await import("../pagedrag");
    pagedrag.install();
    const { under } = stubDrag();
    await openSettingsAt("Sidebar");
    const list = await vi.waitFor(() => {
      const found = Array.from(document.querySelectorAll(".settings__block .ap-reorder__list")).find(
        (l) => rowsOf(l).length >= 3,
      );
      if (!found) throw new Error("no list of three rows");
      return found;
    });
    const rows = rowsOf(list);
    const [first, , third] = rows;
    if (!first || !third) throw new Error("fewer than three rows");
    const before = rows.map((r) => r.textContent);
    third.getBoundingClientRect = () => new DOMRect(0, 100, 200, 20);
    await startDrag(first);
    under(third);
    await moveTo(50, 115); // the lower half of the third row: after it
    expect(list.querySelector(".ap-drop-line")).not.toBeNull();
    await release(50, 115);
    await vi.waitFor(() =>
      expect(rowsOf(list).map((r) => r.textContent)).toEqual([before[1], before[2], before[0], ...before.slice(3)]),
    );
  });
});
