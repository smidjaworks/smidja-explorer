// Compare drawn over a fake API (design board 220), with Art open: opened
// from the files picked by C, the panes and the facts, the keys, a file
// taken out down to one, and Escape back with the picked kept.

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { freshApi } from "../test/app";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** Art open with its first `count` files picked, and Compare drawn. */
async function picked(count: number) {
  const { api, fake } = await freshApi();
  const s = await import("../state");
  const sel = await import("../selection");
  const cmp = await import("../compare");
  const commands = await import("../commands");
  await import("../actions");
  const { Compare } = await import("./Compare");
  const { notice } = await import("../notice");
  await s.openDir(5);
  const first = s.dirs().length;
  s.selection.value = sel.span(first, first + count - 1);
  render(<Compare />);
  return { api, fake, s, cmp, commands, notice };
}

const press = (key: string): boolean => fireEvent.keyDown(window, { key });

describe("Compare", () => {
  layoutEachTest();

  it("opens on 2 to 4 picked by C, with a pane each and the facts that differ first", async () => {
    const { cmp, commands } = await picked(3);
    expect(commands.enabled("browser", "compare")).toBe(true);
    commands.run("browser", "compare");
    expect(await screen.findByText("Compare 3 files")).toBeTruthy();
    expect(document.querySelectorAll(".compare__pane")).toHaveLength(3);
    expect(document.querySelector(".compare__panes--3")).not.toBeNull();
    expect(document.querySelector(".compare__pane.is-active .compare__number")?.textContent).toBe("1");
    const table = screen.getByRole("table", { name: "Facts of the files compared" });
    expect(table.textContent).toContain("Pixels");
    expect(cmp.together.value).toBe(true);
  });

  it("is greyed with its reason outside 2 to 4", async () => {
    const { cmp, commands } = await picked(5);
    expect(commands.enabled("browser", "compare")).toBe(false);
    expect(cmp.offReason(5)).toBe("Compare takes 2 to 4 files: 5 are picked");
    expect(cmp.offReason(1)).toBe("Compare takes 2 to 4 files: 1 is picked");
  });

  it("answers its keys: the pane after, together, only what differs, grey, and Escape back with the picked kept", async () => {
    const { cmp, commands, s } = await picked(2);
    commands.run("browser", "compare");
    await screen.findByText("Compare 2 files");
    const before = s.selection.value;
    await vi.waitFor(() => {
      press("ArrowRight"); // once Compare listens to the keys
      expect(cmp.active.value).toBe(1);
    });
    press("l");
    expect(cmp.together.value).toBe(false);
    press("d");
    expect(cmp.onlyDiffer.value).toBe(true);
    press("g");
    expect(cmp.grey.value).toBe(true);
    press("Escape");
    expect(cmp.isOpen()).toBe(false);
    expect(s.selection.value).toEqual(before);
  });

  it("takes a file out; down to one it closes on it picked, and Undo brings the comparison back", async () => {
    const { cmp, commands, notice } = await picked(3);
    commands.run("browser", "compare");
    await screen.findByText("Compare 3 files");
    const [a, b, c] = cmp.files.value;
    if (a === undefined || b === undefined || c === undefined) throw new Error("not three");
    cmp.takeOut(a);
    expect(cmp.files.value).toEqual([b, c]);
    cmp.takeOut(b);
    expect(cmp.isOpen()).toBe(false);
    expect(notice.value?.kind).toBe("compareClosed");
    cmp.openAgain();
    expect(cmp.files.value).toEqual([b, c]);
  });

  it("keeps the active file active when another is taken out, and the one after it when it is", async () => {
    const { cmp, commands } = await picked(4);
    commands.run("browser", "compare");
    await screen.findByText("Compare 4 files");
    const [a, b, c, d] = cmp.files.value;
    if (a === undefined || b === undefined || c === undefined || d === undefined) throw new Error("not four");
    cmp.choose(2);
    cmp.takeOut(a);
    expect(cmp.activeFile()).toBe(c);
    cmp.takeOut(c);
    expect(cmp.activeFile()).toBe(d);
  });

  /** Two pictures compared, both measured in a stage of 400 × 300. */
  async function measured() {
    const app = await picked(2);
    app.commands.run("browser", "compare");
    await screen.findByText("Compare 2 files");
    const [a, b] = app.cmp.files.value;
    if (a === undefined || b === undefined) throw new Error("not two");
    for (const id of [a, b]) {
      app.cmp.zoomAt(id).measuredStage({ width: 400, height: 300 });
      app.cmp.measured(id, { width: 1600, height: 1200 });
    }
    return { ...app, a, b, zoom: (id: number) => app.cmp.zoomAt(id) };
  }

  it("zooms the others with the active pane while they go together, and alone after", async () => {
    const { cmp, a, b, zoom } = await measured();
    const size = { width: 1600, height: 1200 };
    cmp.setMode("full");
    expect(zoom(a).mode.value).toBe("full");
    expect(zoom(b).scale(size)).toBeCloseTo(zoom(a).scale(size));
    cmp.setTogether(false);
    cmp.zoomStep(1);
    expect(zoom(a).scale(size)).toBeGreaterThan(zoom(b).scale(size));
    cmp.setTogether(true);
    expect(zoom(b).scale(size)).toBeCloseTo(zoom(a).scale(size));
  });

  it("makes the pane pressed the active one, and the others follow its drag", async () => {
    const { cmp, a, b, zoom } = await measured();
    const size = { width: 1600, height: 1200 };
    cmp.setMode("full");
    const pane = cmp.paneTarget(b);
    pane.pressed?.();
    expect(cmp.activeFile()).toBe(b);
    pane.zoom.panBy(size, { x: 40, y: -20 });
    expect(zoom(b).panNow(size)).toEqual({ x: 40, y: -20 });
    expect(zoom(a).panNow(size)).toEqual({ x: 40, y: -20 });
  });

  it("drops a file hidden meanwhile, and closes with fewer than two left", async () => {
    const { cmp, commands, api } = await picked(3);
    commands.run("browser", "compare");
    await screen.findByText("Compare 3 files");
    const [, b, c] = cmp.files.value;
    const rows = (ids: (number | undefined)[]) => api.rows(ids.filter((id) => id !== undefined));
    const { tell } = await import("../live");
    const left = await rows([b, c]);
    vi.mocked(api.rows).mockResolvedValueOnce(left);
    tell("onNsfw");
    await vi.waitFor(() => expect(cmp.files.value).toEqual([b, c]));
    vi.mocked(api.rows).mockResolvedValueOnce(await rows([c]));
    tell("onNsfw");
    await vi.waitFor(() => expect(cmp.isOpen()).toBe(false));
  });
});
