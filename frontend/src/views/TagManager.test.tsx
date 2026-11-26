// The tag manager as it is drawn (board 32), over a fake API: opened in its
// own tab, the kinds and the search, renaming onto a taken name, other names,
// and the questions before a merge and a delete.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const type = (field: HTMLElement, text: string): boolean => fireEvent.input(field, { target: { value: text } });

/** The app started with three tags, the manager open in its tab and drawn. */
async function opened() {
  const app = await startedApp(async (api) => {
    await api.addNewTag([101, 102], "rim light");
    await api.addNewTag([103], "rim lite");
    await api.addNewTag([], "tmp");
  });
  const tabs = await import("../tabs");
  const { TagManager } = await import("./TagManager");
  tabs.openTags();
  render(<TagManager />);
  await screen.findByRole("table");
  return { ...app, tabs };
}

/** The table's row of a tag; a click on it chooses the tag. */
const row = (name: string): HTMLElement => {
  const cell = within(screen.getByRole("table")).getByText(name);
  const found = cell.closest<HTMLElement>("[role=row]");
  if (!found) throw new Error(`no row for ${name}`);
  return found;
};

const tableNames = (): string[] =>
  within(screen.getByRole("table"))
    .queryAllByRole("row")
    .slice(1)
    .map((r) => r.querySelector("[role=cell]")?.textContent ?? "");

describe("the tag manager", () => {
  it("opens as a tab of its own, lists a kind or the tags on no file, and finds a tag by another name", async () => {
    const { api, tabs } = await opened();
    expect(tabs.activeTab()?.kind).toBe("tags");
    await vi.waitFor(() => expect(tableNames()).toEqual(["rim light", "rim lite", "tmp"]));
    fireEvent.click(screen.getByRole("button", { name: /On no file/ }));
    expect(tableNames()).toEqual(["tmp"]);
    fireEvent.click(screen.getByRole("button", { name: /Character/ }));
    expect(tableNames()).toEqual([]);
    fireEvent.click(screen.getByRole("button", { name: /All tags/ }));
    await api.addTagAlias(1, "rimlight");
    const tm = await import("../tagmanager");
    await tm.load();
    type(screen.getByRole("textbox", { name: "Find a tag or another name" }), "RIMLIGHT");
    await vi.waitFor(() => expect(tableNames()).toEqual(["rim light"]));
  });

  it("offers the merge when a rename takes a name, and asks before merging", async () => {
    const { api } = await opened();
    fireEvent.click(row("rim lite"));
    const name = await screen.findByRole("textbox", { name: "Name" });
    type(name, "Rim Light");
    fireEvent.submit(name);
    await screen.findByText('A General tag "rim light" exists already.');
    fireEvent.click(screen.getByRole("button", { name: "Merge into it" }));
    const dialog = await screen.findByRole("dialog", { name: 'Merge "rim lite" into "rim light"?' });
    within(dialog).getByText(/Its 1 file gets "rim light"/);
    fireEvent.click(within(dialog).getByRole("button", { name: "Merge" }));
    await vi.waitFor(() => expect(api.mergeTags).toHaveBeenCalledWith(2, 1));
    await vi.waitFor(() => expect(tableNames()).toEqual(["rim light", "tmp"]));
    expect(screen.getByRole("button", { name: 'Remove "rim lite"' })).toBeTruthy();
  });

  it("adds another name, shows one that another tag has, and takes one off", async () => {
    const { api } = await opened();
    fireEvent.click(row("rim light"));
    const field = await screen.findByRole("textbox", { name: "Add a name" });
    type(field, "#Rim_Lighting");
    fireEvent.submit(field);
    await screen.findByRole("button", { name: 'Remove "rim lighting"' });
    await vi.waitFor(() => expect((field as HTMLInputElement).value).toBe(""));
    fireEvent.click(row("rim lite"));
    const other = await screen.findByRole("textbox", { name: "Add a name" });
    type(other, "rim lighting");
    fireEvent.submit(other);
    await screen.findByText('"rim lighting" is already another name of "rim light"');
    fireEvent.click(row("rim light"));
    fireEvent.click(await screen.findByRole("button", { name: 'Remove "rim lighting"' }));
    await vi.waitFor(() => expect(screen.queryByRole("button", { name: 'Remove "rim lighting"' })).toBeNull());
    expect(api.removeTagAlias).toHaveBeenCalledWith(1, "rim lighting");
  });

  it("asks before deleting a tag, with Cancel where the keyboard lands", async () => {
    const { api } = await opened();
    fireEvent.click(row("rim light"));
    fireEvent.click(await screen.findByRole("button", { name: "Delete the tag" }));
    const dialog = await screen.findByRole("dialog", { name: 'Delete the tag "rim light"?' });
    within(dialog).getByText(/taken off 2 files/);
    // The browser puts the keyboard on the dialog's first button.
    expect(within(dialog).getAllByRole("button")[0]?.textContent).toBe("Cancel");
    fireEvent.click(within(dialog).getByRole("button", { name: "Cancel" }));
    expect(api.deleteTag).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole("button", { name: "Delete the tag" }));
    fireEvent.click(within(await screen.findByRole("dialog")).getByRole("button", { name: "Delete the tag" }));
    await vi.waitFor(() => expect(tableNames()).toEqual(["rim lite", "tmp"]));
  });

  it("deletes every tag on no file once asked", async () => {
    const { api } = await opened();
    fireEvent.click(screen.getByRole("button", { name: /On no file/ }));
    fireEvent.click(screen.getByRole("button", { name: "Delete them all" }));
    const dialog = await screen.findByRole("dialog", { name: "Delete the 1 tag on no file?" });
    fireEvent.click(within(dialog).getByRole("button", { name: "Delete them all" }));
    await vi.waitFor(() => expect(api.deleteEmptyTags).toHaveBeenCalledTimes(1));
    await vi.waitFor(() => expect(tableNames()).toEqual([]));
  });

  it("opens on a tag from the tag's menu, and comes back after a restart", async () => {
    const { api } = await startedApp(async (a) => a.addNewTag([101], "dusk"));
    const tagging = await import("../tagging");
    const tabs = await import("../tabs");
    const tm = await import("../tagmanager");
    const { TagMenu } = await import("./TagMenu");
    await tagging.readVocabulary();
    tagging.openMenu(1, { x: 10, y: 10 });
    render(<TagMenu />);
    fireEvent.click(await screen.findByRole("menuitem", { name: "Manage this tag" }));
    expect(tabs.activeTab()?.kind).toBe("tags");
    expect(tm.chosen.value).toBe(1);
    await vi.waitFor(() => expect(api.managedTags).toHaveBeenCalled());
    expect(tabs.parse(tabs.record())?.tabs.map((t) => t.kind)).toEqual(["tags"]);
  });
});
