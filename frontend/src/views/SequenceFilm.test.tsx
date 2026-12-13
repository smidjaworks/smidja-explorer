// Boards 124 and 125 as drawn, over a fake API in the app on Pictures:
// "This might be a sequence" in To sort out opens the Sequences tab, which
// lists every suggestion; Open as film shows one alone in the viewer, whose
// head confirms it, takes a step out or opens "Add a picture…", which adds
// the pictures picked.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { fileRow } from "../test/fakeApi";
import { startedApp } from "../test/app";
import { sequenceOf } from "../test/fakeSequences";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The app with the suggestions given, drawn; To sort out once it shows. */
async function drawn(names: readonly string[]) {
  const app = await startedApp();
  app.fake.sequences.sequences = names.map((n, i) => sequenceOf(i + 1, n, [101 + 2 * i, 102 + 2 * i], fileRow, true));
  app.fake.sequences.pickable = [120, 121];
  const seq = await import("../sequences");
  const seqlist = await import("../seqlist");
  const tabs = await import("../tabs");
  const v = await import("../viewer");
  seq.listen();
  seqlist.listen(tabs.sequencesShown);
  const { App } = await import("./App");
  render(<App />);
  const work = within(await screen.findByRole("region", { name: "To sort out" }));
  return { ...app, seq, v, work };
}

/** Opens the Sequences tab from the sidebar; its list once drawn. */
async function openTab(work: ReturnType<typeof within>) {
  fireEvent.click(await work.findByRole("button", { name: /This might be a sequence/ }));
  return within(await screen.findByRole("region", { name: "Suggested sequences" }));
}

/** Opens the Sequences tab and the film of the suggestion chosen; the film's head once drawn. */
async function openFilm(work: ReturnType<typeof within>, name: string) {
  await openTab(work);
  fireEvent.click(await screen.findByRole("button", { name: "Open as film" }));
  return screen.findByRole("group", { name: `The steps of ${name}` });
}

describe("This might be a sequence", () => {
  it("counts every suggestion and opens the Sequences tab, which lists them", async () => {
    const { work } = await drawn(["knight", "dragon"]);
    expect(await work.findByRole("button", { name: /This might be a sequence/ })).toBeTruthy();
    const list = await openTab(work);
    expect(await list.findByText("knight")).toBeTruthy();
    expect(list.getByText("dragon")).toBeTruthy();
    expect(await screen.findByRole("heading", { name: "This might be a sequence: knight" })).toBeTruthy();
  });

  it("confirms from the tab, and the next is shown", async () => {
    const { api, work } = await drawn(["knight", "dragon"]);
    await openTab(work);
    fireEvent.click(await screen.findByRole("button", { name: "Confirm sequence" }));
    await vi.waitFor(() => expect(api.confirmSequence).toHaveBeenCalledWith(1));
    expect(await screen.findByRole("heading", { name: "This might be a sequence: dragon" })).toBeTruthy();
  });

  it("takes a step out by the × on its tile", async () => {
    const { api, work } = await drawn(["knight", "dragon"]);
    await openTab(work);
    const steps = await screen.findAllByRole("button", { name: "Not a step of this" });
    const second = steps[1];
    if (!second) throw new Error("no second step");
    fireEvent.click(second);
    await vi.waitFor(() => expect(api.notStep).toHaveBeenCalledWith(1, 102));
  });

  it("lets the keyboard reach the steps: one tab stop on the step under the keys, which the arrows move with the focus", async () => {
    const { work } = await drawn(["knight"]);
    await openTab(work);
    const list = within(await screen.findByRole("listbox", { name: "The steps" }));
    const [first, second] = list.getAllByRole("option");
    if (!first || !second) throw new Error("no two steps");
    expect(first.getAttribute("aria-selected")).toBe("true");
    expect([first.tabIndex, second.tabIndex]).toEqual([0, -1]);
    first.focus();
    fireEvent.keyDown(first, { key: "ArrowRight" });
    await vi.waitFor(() => expect(document.activeElement).toBe(second));
    expect(second.getAttribute("aria-selected")).toBe("true");
  });

  it("writes a step's role under its name, and in Compact puts it in the tooltip (tile-lines, board 154)", async () => {
    const app = await drawn(["knight"]);
    const first = app.fake.sequences.sequences[0]?.steps[0];
    if (first) first.role = "sketch";
    const spacing = await import("../gridspacing");
    await openTab(app.work);
    const list = await screen.findByRole("listbox", { name: "The steps" });
    await vi.waitFor(() => expect(list.querySelector(".ap-tile__label")?.textContent).toBe("Sketch"));
    spacing.setSpacing("compact");
    await vi.waitFor(() => expect(list.querySelector(".ap-tile__label")).toBeNull());
    expect(list.querySelector("[title$=', Sketch']")).toBeTruthy();
  });

  it("answers with the keys: A confirms", async () => {
    const { api, work } = await drawn(["knight"]);
    await openTab(work);
    fireEvent.keyDown(window, { key: "a" });
    await vi.waitFor(() => expect(api.confirmSequence).toHaveBeenCalledWith(1));
  });
});

describe("the film's head", () => {
  it("confirms the sequence and then leaves the question", async () => {
    const { api, work } = await drawn(["knight"]);
    const film = await openFilm(work, "knight");
    expect(within(film).getByText("This might be a sequence: knight")).toBeTruthy();
    fireEvent.click(within(film).getByRole("button", { name: "Confirm sequence" }));
    await vi.waitFor(() => expect(api.confirmSequence).toHaveBeenCalledWith(1));
    await vi.waitFor(() => expect(within(film).getByText("Sequence: knight")).toBeTruthy());
    expect(within(film).queryByRole("button", { name: "Not a sequence" })).toBeNull();
  });

  it("adds the pictures picked in Add a picture…", async () => {
    const { api, v, work } = await drawn(["knight"]);
    const film = await openFilm(work, "knight");
    fireEvent.click(within(film).getByRole("button", { name: "Add a picture…" }));
    const dialog = await screen.findByRole("dialog", { name: "Add pictures to knight" });
    const add = within(dialog).getByRole("button", { name: "Add 0 pictures" });
    expect(add.hasAttribute("disabled")).toBe(true);
    const tiles = await within(dialog).findAllByRole("checkbox", { checked: false });
    const first = tiles[0];
    if (!first) throw new Error("no picture to pick");
    fireEvent.click(first);
    fireEvent.click(within(dialog).getByRole("button", { name: "Add 1 picture" }));
    await vi.waitFor(() => expect(api.addToSequence).toHaveBeenCalledWith(1, [120]));
    await vi.waitFor(() => expect(v.ids()).toEqual([101, 102, 120]));
  });

  it("closes on Escape back to the Sequences tab, which stays open", async () => {
    const { v, work } = await drawn(["knight"]);
    await openFilm(work, "knight");
    await vi.waitFor(() => {
      fireEvent.keyDown(window, { key: "Escape" }); // once the viewer listens to the keys
      expect(v.isOpen()).toBe(false);
    });
    expect(screen.getByRole("region", { name: "Suggested sequences" })).toBeTruthy();
  });

  it("takes the step shown out", async () => {
    const { api, v, work } = await drawn(["knight"]);
    const film = await openFilm(work, "knight");
    fireEvent.click(within(film).getByRole("button", { name: "Not a step of this" }));
    await vi.waitFor(() => expect(api.notStep).toHaveBeenCalledWith(1, 101));
    await vi.waitFor(() => expect(v.isOpen()).toBe(false)); // one step left: it went
  });
});
