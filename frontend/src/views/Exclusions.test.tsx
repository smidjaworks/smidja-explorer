// What is excluded from the library, in the folder settings as board 19
// draws it, over a fake API.

import { fireEvent, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { openSettingsAt, startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const ART = "C:\\Users\\me\\Pictures\\Art";

/** The settings open on the folders, with Art as a library folder. */
async function opened() {
  const { api, fake } = await startedApp();
  await api.addLibraryDir(ART);
  fake.ignore([`${ART}\\raw`]);
  await openSettingsAt();
  await screen.findByText(`${ART}\\raw`);
  return { api, fake };
}

describe("Settings, exclusions", () => {
  it("lists a folder with a .ignore file, and shows the file", async () => {
    const { api } = await opened();
    expect(screen.getByText("Has a .ignore file")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: `Show the file: ${ART}\\raw` }));
    await vi.waitFor(() => expect(api.showIgnoreFile).toHaveBeenCalledWith(`${ART}\\raw`));
  });

  it("excludes a chosen folder and includes it again", async () => {
    const { fake, api } = await opened();
    fake.pick(`${ART}\\private`);
    fireEvent.click(screen.getByRole("button", { name: "Exclude a folder" }));
    await screen.findByText(`${ART}\\private`);
    expect(screen.getByText("Chosen here")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: `Include again: ${ART}\\private` }));
    await vi.waitFor(() => expect(screen.queryByText(`${ART}\\private`)).toBeNull());
    expect(api.includeDir).toHaveBeenCalledWith(`${ART}\\private`);
  });

  it("is a table by path at first, sorted again by a press on Folder or Why", async () => {
    const { fake } = await opened();
    fake.pick(`${ART}\\private`);
    fireEvent.click(screen.getByRole("button", { name: "Exclude a folder" }));
    await screen.findByText(`${ART}\\private`);
    const table = within(screen.getByRole("table", { name: "Excluded folders" }));
    const paths = (): (string | null)[] =>
      table
        .getAllByRole("row")
        .slice(1)
        .map((r) => r.firstElementChild?.textContent ?? null);
    expect(paths()).toEqual([`${ART}\\private`, `${ART}\\raw`]);
    fireEvent.click(table.getByRole("button", { name: "Folder" }));
    expect(paths()).toEqual([`${ART}\\raw`, `${ART}\\private`]);
    fireEvent.click(table.getByRole("button", { name: "Why" }));
    expect(table.getByRole("columnheader", { name: "Why" }).getAttribute("aria-sort")).toBe("ascending");
    expect(paths()).toEqual([`${ART}\\private`, `${ART}\\raw`]);
  });

  it("says why a folder outside the library cannot be excluded", async () => {
    const { fake } = await opened();
    fake.pick("D:\\Elsewhere");
    fireEvent.click(screen.getByRole("button", { name: "Exclude a folder" }));
    await screen.findByText("D:\\Elsewhere is not inside a library folder, so there is nothing to exclude it from.");
    expect(screen.getByText("This cannot be excluded")).toBeTruthy();
  });

  it("adds a name with Enter, refuses one with a path, and removes one by its cross", async () => {
    const { api } = await opened();
    const field = screen.getByRole("textbox", { name: "Add a name or pattern" });
    fireEvent.input(field, { target: { value: " _wip* " } });
    fireEvent.submit(field);
    await screen.findByText("_wip*");
    expect(api.setExcludePatterns).toHaveBeenLastCalledWith(["_wip*"]);

    fireEvent.input(field, { target: { value: "a/b" } });
    fireEvent.submit(field);
    await screen.findByText(/holds a \\ or a \//);

    fireEvent.click(screen.getByRole("button", { name: "Stop excluding _wip*" }));
    await vi.waitFor(() => expect(screen.queryByText("_wip*")).toBeNull());
    expect(api.setExcludePatterns).toHaveBeenLastCalledWith([]);
  });
});

describe("Settings, Escape", () => {
  it("refuses a name that matches every file, and says why under the field", async () => {
    const { api } = await opened();
    const field = screen.getByRole("textbox", { name: "Add a name or pattern" });
    for (const name of ["*", "*.*", "**"]) {
      fireEvent.input(field, { target: { value: name } });
      fireEvent.submit(field);
      expect(await screen.findByText(/matches every file/)).toBeTruthy();
    }
    expect(api.setExcludePatterns).not.toHaveBeenCalled();
    fireEvent.input(field, { target: { value: "*.tmp" } });
    expect(screen.queryByText(/matches every file/)).toBeNull();
  });

  it("is the field's while it holds text, and closes the screen from an empty one", async () => {
    await opened();
    const set = await import("../settings");
    const field = screen.getByRole("textbox", { name: "Add a name or pattern" });
    fireEvent.input(field, { target: { value: "*.tmp" } });
    fireEvent.keyDown(field, { key: "Escape" });
    expect(set.open.value).toBe(true);
    fireEvent.input(field, { target: { value: "" } });
    fireEvent.keyDown(field, { key: "Escape" });
    await vi.waitFor(() => expect(set.open.value).toBe(false));
  });
});
