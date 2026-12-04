// Sequences in browse (board 117): Make a sequence in the browse grid's bar
// from two files picked (folders among them or not), after Add to a collection, and the switch of the
// suggested ones beside View while it is Grid or Cards.

import { render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

describe("Make a sequence in the browse grid's bar", () => {
  it("shows from two files picked (folders among them or not), after Add to a collection", async () => {
    const { s } = await startedApp();
    const { SelectionActions } = await import("./SelectionActions");
    const sel = await import("../selection");
    const { count } = await import("../actions");
    s.selection.value = sel.only(count() - 1); // the last entry, a file
    render(<SelectionActions />);
    const names = (): (string | null)[] => screen.getAllByRole("button").map((x) => x.textContent);
    expect(names()).not.toContain("Make a sequence");
    s.selection.value = sel.all(sel.none, count());
    await vi.waitFor(() => expect(names()).toContain("Make a sequence"));
    const shown = names();
    expect(shown.indexOf("Make a sequence")).toBe(shown.indexOf("Add to a collection") + 1);
  });
});

describe("Show suggested sequences", () => {
  it("sits in the toolbar in Grid and Cards, not in List or Details", async () => {
    const { s } = await startedApp();
    const { Toolbar } = await import("./Toolbar");
    render(<Toolbar />);
    const has = (): boolean => screen.queryByRole("switch", { name: "Show suggested sequences" }) !== null;
    for (const [view, shown] of [
      ["grid", true],
      ["cards", true],
      ["list", false],
      ["details", false],
    ] as const) {
      s.setView(view);
      await vi.waitFor(() => expect(has()).toBe(shown));
    }
  });
});
