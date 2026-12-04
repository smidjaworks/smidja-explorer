// The viewer's Sequence and its strip (board 117), drawn in the viewer over
// a fake API on file 252 of Art, a step of the suggested sequence knight
// (250, 252, 255): the part with Suggested, Confirm and Not a sequence, the
// steps with their roles and the one shown current, the step's menu, and
// the strip over the folder's whose click shows a step.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { fileRow } from "../test/fakeApi";
import { freshApi } from "../test/app";
import { sequenceOf } from "../test/fakeSequences";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The viewer drawn on file 252, a step of knight. */
async function opened() {
  const { api, fake } = await freshApi();
  const knight = sequenceOf(1, "knight", [250, 252, 255], fileRow, true);
  const last = knight.steps[2];
  if (last) last.role = "final";
  fake.sequences.sequences = [knight];
  const s = await import("../state");
  const v = await import("../viewer");
  const seq = await import("../sequences");
  const { Viewer } = await import("./Viewer");
  seq.listen();
  await s.openDir(5);
  v.open(252);
  render(<Viewer />);
  const part = await screen.findByRole("region", { name: /Sequence/ });
  return { api, v, part };
}

describe("the viewer's sequence", () => {
  it("lists the steps in order with their roles, the one shown current, and answers it", async () => {
    const { api, part } = await opened();
    expect(within(part).getByText("Suggested")).toBeTruthy();
    const steps = within(part).getByRole("list", { name: "The steps" });
    expect(
      within(steps)
        .getAllByRole("listitem")
        .map((li) => li.textContent),
    ).toEqual([
      expect.stringContaining("file_250.png"),
      expect.stringContaining("file_252.png"),
      expect.stringMatching(/file_255\.png.*Final/),
    ]);
    fireEvent.click(within(part).getByRole("button", { name: "Confirm" }));
    await vi.waitFor(() => expect(api.confirmSequence).toHaveBeenCalledWith(1));
    await vi.waitFor(() => expect(within(part).queryByText("Suggested")).toBeNull());
  });

  it("gives a step a role from its menu", async () => {
    const { api, part } = await opened();
    const steps = within(part).getByRole("list", { name: "The steps" });
    const first = within(steps).getByText("file_250.png");
    fireEvent.contextMenu(first);
    fireEvent.click(await screen.findByRole("menuitem", { name: "Role" }));
    fireEvent.click(await screen.findByRole("menuitemradio", { name: "Sketch" }));
    await vi.waitFor(() => expect(api.setStepRole).toHaveBeenCalledWith(1, 250, "sketch"));
  });

  it("draws the steps over the folder's strip; a click shows one", async () => {
    const { v } = await opened();
    const strip = screen.getByRole("group", { name: "The steps of knight" });
    const tiles = within(strip).getAllByRole("button");
    expect(tiles).toHaveLength(3);
    expect(tiles[1]?.getAttribute("aria-current")).toBe("true");
    fireEvent.click(tiles[2]!);
    expect(v.file()).toBe(255);
  });
});
