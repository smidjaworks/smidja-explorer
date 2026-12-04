// The results of find similar, the palette and the look-alikes take Cards
// too (board 115, D7): one View choice above them, Grid or Cards, kept for
// every result screen; a picked card is ringed whole, its caption under its
// words.

import { fireEvent, render, screen } from "@testing-library/preact";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { foundView } from "../foundview";
import * as sel from "../selection";
import { dupRow } from "../test/fakeDuplicates";
import { layoutEachTest } from "../test/layout";
import { FoundTiles } from "./FoundTiles";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

const rows = [dupRow(1, "dusk_knight.jpg"), dupRow(2, "golden_armour_03.png"), dupRow(3, "IMG_2231.jpg")];

function draw(selection: sel.Selection = sel.none): ReturnType<typeof render> {
  return render(
    <FoundTiles
      rows={rows}
      badges={["91%", "88%", "80%"]}
      captions={rows.map((r) => ({ label: `Alike: ${r.name}`, title: r.name }))}
      selection={selection}
      listKey="test"
      aria-label="Similar files"
      onClick={() => undefined}
      onMove={() => undefined}
      onOpen={() => undefined}
      onMenu={() => undefined}
    />,
  );
}

beforeEach(() => {
  foundView.value = "grid";
});

describe("result cards", () => {
  it("offer Grid and Cards above the results; Cards draws each file as a card with its facts and caption", async () => {
    const view = draw(sel.only(1));
    await vi.waitFor(() => expect(view.container.querySelectorAll(".ap-tile")).toHaveLength(3));
    expect(view.container.querySelector(".file-card")).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Cards" }));
    expect(foundView.value).toBe("cards");
    await vi.waitFor(() => expect(view.container.querySelectorAll(".file-card")).toHaveLength(3));
    const card = view.container.querySelector('.ap-card[aria-label="golden_armour_03.png"]');
    expect(card?.querySelector(".file-card__facts")?.textContent).toBe("800 × 600 · PNG · 1,000 bytes");
    expect(card?.querySelector(".file-card__date")?.textContent).toMatch(/^Added /);
    expect(card?.querySelector(".file-card__caption")?.textContent).toBe("Alike: golden_armour_03.png");
    expect(card?.querySelector(".ap-tile__badge")?.textContent).toBe("88%");
    expect(card?.closest(".file-card")?.className).toContain("is-picked");
    expect(view.container.querySelectorAll(".ap-tile--selected")).toHaveLength(0);
  });
});
