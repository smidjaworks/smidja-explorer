// Board 124 as drawn, over a fake API in the app on Pictures: "This might
// be a sequence" in To sort out, with a menu of the suggestions when
// there are two; a click opens the suggestion alone in the viewer as a film,
// whose head confirms it, says it is not one, takes a step out or opens
// "Add a picture…", which adds the pictures picked.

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
  const v = await import("../viewer");
  seq.listen();
  seq.changed([], true);
  const { App } = await import("./App");
  render(<App />);
  const work = within(await screen.findByRole("region", { name: "To sort out" }));
  return { ...app, seq, v, work };
}

describe("This might be a sequence", () => {
  it("is one row for one suggestion, which opens it as a film", async () => {
    const { v, work } = await drawn(["knight"]);
    fireEvent.click(await work.findByRole("button", { name: /This might be a sequence/ }));
    await vi.waitFor(() => expect(v.filming()).toBe(true));
    expect(v.ids()).toEqual([101, 102]);
    expect(work.queryByRole("button", { name: /^knight/ })).toBeNull();
  });

  it("has a menu of each when there are two", async () => {
    const { v, work } = await drawn(["knight", "dragon"]);
    fireEvent.click(await work.findByRole("button", { name: "Open one of the suggestions" }));
    fireEvent.click(await screen.findByRole("menuitem", { name: /dragon/ }));
    await vi.waitFor(() => expect(v.ids()).toEqual([103, 104]));
  });
});

describe("the film's head", () => {
  it("confirms the sequence and then leaves the question", async () => {
    const { api, work } = await drawn(["knight"]);
    fireEvent.click(await work.findByRole("button", { name: /This might be a sequence/ }));
    const film = await screen.findByRole("group", { name: "The steps of knight" });
    expect(within(film).getByText("This might be a sequence: knight")).toBeTruthy();
    fireEvent.click(within(film).getByRole("button", { name: "Confirm sequence" }));
    await vi.waitFor(() => expect(api.confirmSequence).toHaveBeenCalledWith(1));
    await vi.waitFor(() => expect(within(film).getByText("Sequence: knight")).toBeTruthy());
    expect(within(film).queryByRole("button", { name: "Not a sequence" })).toBeNull();
    await vi.waitFor(() => expect(screen.queryByRole("button", { name: /This might be a sequence/ })).toBeNull());
  });

  it("adds the pictures picked in Add a picture…", async () => {
    const { api, v, work } = await drawn(["knight"]);
    fireEvent.click(await work.findByRole("button", { name: /This might be a sequence/ }));
    const film = await screen.findByRole("group", { name: "The steps of knight" });
    fireEvent.click(within(film).getByRole("button", { name: "Add a picture…" }));
    const dialog = await screen.findByRole("dialog", { name: "Add pictures to knight" });
    const add = within(dialog).getByRole("button", { name: "Add 0 pictures" });
    expect(add.hasAttribute("disabled")).toBe(true);
    const tiles = await within(dialog).findAllByRole("button", { pressed: false });
    const first = tiles[0];
    if (!first) throw new Error("no picture to pick");
    fireEvent.click(first);
    fireEvent.click(within(dialog).getByRole("button", { name: "Add 1 picture" }));
    await vi.waitFor(() => expect(api.addToSequence).toHaveBeenCalledWith(1, [120]));
    await vi.waitFor(() => expect(v.ids()).toEqual([101, 102, 120]));
  });

  it("takes the step shown out", async () => {
    const { api, v, work } = await drawn(["knight"]);
    fireEvent.click(await work.findByRole("button", { name: /This might be a sequence/ }));
    const film = await screen.findByRole("group", { name: "The steps of knight" });
    fireEvent.click(within(film).getByRole("button", { name: "Not a step of this" }));
    await vi.waitFor(() => expect(api.notStep).toHaveBeenCalledWith(1, 101));
    await vi.waitFor(() => expect(v.isOpen()).toBe(false)); // one step left: it went
  });
});
