// Search by a picture's size (board 114), as drawn over the fake API: the
// button disabled outside the library, the popover whose controls each
// write one term into the line at once and read it back, and "Clear the
// sizes".

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

/** The app in Pictures, a library folder or not, with the button drawn. */
async function sizeButton(library: boolean) {
  const app = await startedApp(async (api) => {
    const { controlsOf } = await import("../test/fakeApi");
    if (library) controlsOf(api).libraryFolder(4);
  });
  const { SizeSearchButton } = await import("./SizeSearch");
  render(<SizeSearchButton />);
  return app;
}

/** Opens the popover and returns it. */
async function opened(): Promise<HTMLElement> {
  fireEvent.click(screen.getByRole("button", { name: "Search by picture size" }));
  const note = await screen.findByText(
    "Sizes as you see the picture, turned. A file whose size is not known yet is left out.",
  );
  const pop = note.parentElement;
  if (!pop) throw new Error("the note is in the popover");
  return pop;
}

describe("search by picture size", () => {
  it("is disabled outside the library, saying why", async () => {
    await sizeButton(false);
    const button = screen.getByRole("button", { name: "Search by picture size" });
    expect(button.getAttribute("aria-disabled")).toBe("true");
    expect(button.title).toBe("Search by picture size works in library folders.");
  });

  it("writes the orientation at once, and Any takes it out", async () => {
    await sizeButton(true);
    const filtering = await import("../filtering");
    const pop = await opened();
    const orientation = within(pop).getByRole("radiogroup", { name: "Orientation" });
    fireEvent.click(within(orientation).getByRole("radio", { name: "Landscape" }));
    expect(filtering.filter.value.terms).toEqual([{ key: "orientation", value: "landscape", negated: false }]);
    expect(screen.getByRole("button", { name: "Search by picture size" }).getAttribute("aria-pressed")).toBe("true");
    fireEvent.click(within(orientation).getByRole("radio", { name: "Any" }));
    expect(filtering.filter.value.terms).toEqual([]);
  });

  it("writes a size of pixels from its two fields on Enter, and reads a typed one back", async () => {
    await sizeButton(true);
    const filtering = await import("../filtering");
    const pop = await opened();
    const least = within(pop).getByRole("textbox", { name: "Width at least" });
    fireEvent.input(least, { target: { value: "1000" } });
    fireEvent.input(within(pop).getByRole("textbox", { name: "Width at most" }), { target: { value: "2000" } });
    fireEvent.keyDown(least, { key: "Enter" });
    expect(filtering.filter.value.terms).toEqual([{ key: "width", value: "1000..2000", negated: false }]);
    filtering.changeFilter({ ...filtering.filter.value, terms: [{ key: "long", value: ">2000", negated: false }] });
    expect(await within(pop).findByDisplayValue("2001")).toBe(
      within(pop).getByRole("textbox", { name: "Longer side at least" }),
    );
  });

  it("clears every size term, the excluded ones too, and leaves the others", async () => {
    await sizeButton(true);
    const filtering = await import("../filtering");
    filtering.changeFilter({
      ...filtering.filter.value,
      terms: [
        { key: "ratio", value: "16:9", negated: false },
        { key: "width", value: "<1000", negated: true },
        { key: "color", value: "#2f6fb5", negated: false },
      ],
    });
    const pop = await opened();
    fireEvent.click(within(pop).getByRole("button", { name: "Clear the sizes" }));
    expect(filtering.filter.value.terms).toEqual([{ key: "color", value: "#2f6fb5", negated: false }]);
  });
});
