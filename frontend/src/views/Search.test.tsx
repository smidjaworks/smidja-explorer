// Search as it is drawn (board 37), over a fake API, in Pictures made a
// library folder: chips and the list in the field, the scope strip, "Best
// match" in the sort, the marked caption of a tile and the empty state.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, onTestFinished, vi } from "vitest";
import { controlsOf } from "../test/fakeApi";
import { startedApp } from "../test/app";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

/** Pictures as a library folder with "rim light" on file 101, the toolbar, the strip and the folder drawn. */
async function drawn() {
  const all = await startedApp(async (api) => {
    controlsOf(api).libraryFolder(4);
    await api.addNewTag([101], "rim light");
  });
  await (await import("../tagging")).readVocabulary();
  const searching = await import("../searching");
  onTestFinished(searching.listen());
  const { Toolbar } = await import("./Toolbar");
  const { ScopeStrip } = await import("./SearchStrip");
  const { Folder } = await import("./Folder");
  render(
    <>
      <Toolbar />
      <ScopeStrip />
      <Folder />
    </>,
  );
  const field = await screen.findByRole("textbox", { name: "Search" });
  return { ...all, field, searching };
}

describe("the search field", () => {
  it("offers tags while a tag is typed and makes a chip of the one picked", async () => {
    const { s, field } = await drawn();
    fireEvent.input(field, { target: { value: "tag:rim" } });
    const list = await screen.findByRole("menu", { name: "Tags for the search" });
    expect(within(list).getByRole("menuitem", { name: /Search the text for "tag:rim"/ })).toBeTruthy();
    fireEvent.click(within(list).getByRole("menuitem", { name: /tag:rim light/ }));
    expect(await screen.findByRole("button", { name: "Take rim light out of the search" })).toBeTruthy();
    await vi.waitFor(() => expect(s.searched.value.text).toBe('tag:"rim light"'));
  });

  it("names a tag no one has under the field", async () => {
    const { field } = await drawn();
    fireEvent.input(field, { target: { value: "tag:rim_lite" } });
    expect(await screen.findByText('No tag is named "rim lite".')).toBeTruthy();
  });
});

describe("the strip, the order and the results", () => {
  it("shows the scope while searching, and Best match while words are searched", async () => {
    const { s, field } = await drawn();
    const filtering = await import("../filtering");
    expect(screen.queryByRole("group", { name: "Where to search" })).toBeNull();
    fireEvent.input(field, { target: { value: "file" } });
    const strip = await screen.findByRole("radiogroup", { name: "Where to search" });
    expect(screen.queryByRole("group", { name: "Which files" })).toBeNull(); // the expanded view's choice gives way
    expect(within(strip).getByRole("radio", { name: "With subfolders" }).getAttribute("aria-checked")).toBe("true");
    expect(await screen.findByText("64 files match in Pictures and the folders below it")).toBeTruthy();
    expect(screen.queryByRole("button", { name: /Search the whole library/ })).toBeNull(); // it would find no more
    fireEvent.click(within(strip).getByRole("radio", { name: "This folder" }));
    await vi.waitFor(() => expect(s.ids.value).toEqual([103, 102, 101]));
    expect(await screen.findByRole("button", { name: "Search the whole library: 64" })).toBeTruthy();
    fireEvent.click(await screen.findByRole("radio", { name: "Best match" }));
    expect(filtering.filter.value.bestMatch).toBe(true);
  });

  it("marks where a tile matched", async () => {
    const { fake, field } = await drawn();
    fake.search.matches.set(103, {
      id: 103,
      field: "name",
      excerpt: "file_103",
      cutStart: false,
      cutEnd: false,
      marks: [{ start: 0, end: 4 }],
    });
    fireEvent.input(field, { target: { value: "file" } });
    const strip = await screen.findByRole("radiogroup", { name: "Where to search" });
    fireEvent.click(within(strip).getByRole("radio", { name: "This folder" }));
    const mark = await screen.findByText("file", { selector: "mark" });
    expect(mark.parentElement?.textContent).toBe("Name: file_103");
  });

  it("says nothing matches where it looked, with the way to the whole library", async () => {
    const { s, field } = await drawn();
    fireEvent.input(field, { target: { value: "nothing" } });
    expect(await screen.findByText("Nothing matches in Pictures and its subfolders")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Search the whole library" }));
    await vi.waitFor(() => expect(s.searched.value.search.scope).toBe("library"));
    expect(await screen.findByText("Nothing matches in the library")).toBeTruthy();
  });
});

describe("while the index is filled", () => {
  it("says above the results how much text search covers, and shows the pill until it is full", async () => {
    const { fake, field } = await drawn();
    const { WindowStrip } = await import("./WindowStrip");
    render(<WindowStrip />);
    fake.searchIndex(148212, 31960);
    expect(await screen.findByText("Indexing for search 31,960 of 148,212")).toBeTruthy();
    expect(screen.queryByText(/Text search covers/)).toBeNull(); // only while searching
    fireEvent.input(field, { target: { value: "file" } });
    expect(
      await screen.findByText(
        "Text search covers 31,960 of 148,212 files so far. Names and tags are searched in all of them.",
      ),
    ).toBeTruthy();
    fake.searchIndex(148212, 148212);
    await vi.waitFor(() => expect(screen.queryByText(/Text search covers/)).toBeNull());
    expect(screen.queryByText(/Indexing for search/)).toBeNull();
  });
});
