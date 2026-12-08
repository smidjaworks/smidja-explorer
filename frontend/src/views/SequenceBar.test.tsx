// Sequences in browse (board 117): Make a sequence in the browse grid's bar
// from two files picked (folders among them or not), after Add to a collection, and the switch of the
// suggested ones beside View while it is Grid or Cards.

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";
import { layoutEachTest } from "../test/layout";
import { menuLine, openMenu } from "../test/toolbar";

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
    const sequence = (): number => names().findIndex((n) => n?.startsWith("Make a sequence") ?? false);
    expect(sequence()).toBe(-1);
    s.selection.value = sel.all(sel.none, count());
    await vi.waitFor(() => expect(sequence()).toBeGreaterThan(-1));
    expect(sequence()).toBe(names().indexOf("Add to a collection") + 1);
  });
});

describe("Show suggested sequences", () => {
  it("is on in View options in Grid and Cards, muted in List and Details", async () => {
    await startedApp();
    const viewmode = await import("../viewmode");
    const { Toolbar } = await import("./Toolbar");
    render(<Toolbar />);
    const has = async (): Promise<boolean> => {
      const menu = await openMenu("View options");
      const usable = !menuLine(menu, "Show suggested sequences").hasAttribute("disabled");
      fireEvent.keyDown(menu, { key: "Escape" });
      return usable;
    };
    for (const [view, shown] of [
      ["grid", true],
      ["cards", true],
      ["list", false],
      ["details", false],
    ] as const) {
      viewmode.setView(view);
      await vi.waitFor(async () => expect(await has()).toBe(shown));
    }
  });
});
