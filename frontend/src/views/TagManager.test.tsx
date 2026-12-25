// The tag manager as it is drawn (board 32), over a fake API: opened in its
// own tab, the kinds and the search, renaming onto a taken name, other names,
// the questions before a merge and a delete, and the rows that take files
// from Explorer (board 104).

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";
import { rejection } from "../test/fakeApi";
import { modelOf, modelsStateOf } from "../test/fakeModels";
import { flush } from "../test/flush";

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
  await screen.findByRole("grid");
  return { ...app, tabs };
}

/** The table's row of a tag; a click on it chooses the tag. */
const row = (name: string): HTMLElement => {
  const cell = within(screen.getByRole("grid")).getByText(name);
  const found = cell.closest<HTMLElement>("[role=row]");
  if (!found) throw new Error(`no row for ${name}`);
  return found;
};

const tableNames = (): string[] =>
  within(screen.getByRole("grid"))
    .queryAllByRole("row")
    .slice(1)
    .map((r) => r.querySelector("[role=gridcell]")?.textContent ?? "");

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

  it("shows a tag of the list when the list comes back from a line that lists no tags, and lays it out in one column (board 248)", async () => {
    await opened();
    await vi.waitFor(() => expect(tableNames()).toEqual(["rim light", "rim lite", "tmp"]));
    fireEvent.click(row("rim light"));
    await screen.findByRole("region", { name: "rim light" });
    // One column: the form, its words, then the relations, the folded sections and the actions last.
    const tag = document.querySelector(".tagman__tag");
    expect(tag?.querySelector("input")).toBeTruthy();
    expect(tag?.querySelector("textarea")).toBeTruthy();
    expect(tag?.lastElementChild?.classList.contains("tagman__tag-actions")).toBe(true);
    fireEvent.click(screen.getByRole("button", { name: /Ignored names/ }));
    await screen.findAllByRole("region", { name: "Ignored names" });
    // On no file lists tmp alone: rim light, on two files, is no longer the tag shown beside it.
    fireEvent.click(screen.getByRole("button", { name: /On no file/ }));
    await vi.waitFor(() => expect(tableNames()).toEqual(["tmp"]));
    await screen.findByRole("region", { name: "tmp" });
    expect(screen.queryByRole("region", { name: "rim light" })).toBeNull();
  });

  it("is a Table: a header press sorts and is kept, the arrows choose, Enter goes to the panel and Escape back", async () => {
    const { api } = await opened();
    await vi.waitFor(() => expect(tableNames()).toEqual(["rim light", "rim lite", "tmp"]));
    const files = screen.getAllByRole("columnheader")[1];
    expect(files?.getAttribute("aria-sort")).toBe("descending");
    expect(files?.className).toContain("is-end");
    fireEvent.click(screen.getByRole("button", { name: "Tag" }));
    expect(tableNames()).toEqual(["rim light", "rim lite", "tmp"]);
    fireEvent.click(screen.getByRole("button", { name: "Tag" }));
    expect(tableNames()).toEqual(["tmp", "rim lite", "rim light"]);
    await vi.waitFor(() =>
      expect(api.saveList).toHaveBeenLastCalledWith("tags", {
        sort: "name",
        desc: true,
        filters: { kind: "", files: "", rule: "" },
      }),
    );
    expect(row("tmp").className).toContain("is-muted");
    fireEvent.click(row("rim lite"));
    expect(row("rim lite").getAttribute("aria-selected")).toBe("true");
    fireEvent.keyDown(row("rim lite"), { key: "ArrowDown" });
    expect(row("rim light").getAttribute("aria-selected")).toBe("true");
    expect(document.activeElement).toBe(row("rim light"));
    fireEvent.keyDown(row("rim light"), { key: "Enter" });
    const name = await screen.findByRole("textbox", { name: "Name" });
    await vi.waitFor(() => expect(document.activeElement).toBe(name));
    fireEvent.keyDown(name, { key: "Escape" });
    expect(document.activeElement).toBe(row("rim light"));
  });

  it("offers the merge when a rename takes a name, and merges at once (ADR 0046 §9)", async () => {
    const { api } = await opened();
    fireEvent.click(row("rim lite"));
    const name = await screen.findByRole("textbox", { name: "Name" });
    type(name, "Rim Light");
    fireEvent.submit(name);
    await screen.findByText('A General tag "rim light" exists already.');
    fireEvent.click(screen.getByRole("button", { name: "Merge into it" }));
    expect(screen.queryByRole("dialog")).toBeNull();
    await vi.waitFor(() => expect(api.mergeTags).toHaveBeenCalledWith(2, 1));
    await vi.waitFor(() => expect(tableNames()).toEqual(["rim light", "tmp"]));
    expect(screen.getByRole("button", { name: "More for rim lite" })).toBeTruthy();
  });

  it("puts the stored name back on Esc and when the name is left empty, renaming nothing", async () => {
    const { api } = await opened();
    fireEvent.click(row("rim lite"));
    const name = await screen.findByRole<HTMLInputElement>("textbox", { name: "Name" });
    type(name, "rim glow");
    fireEvent.keyDown(name, { key: "Escape" });
    expect(name.value).toBe("rim lite");
    expect(document.activeElement).not.toBe(row("rim lite"));
    type(name, "  ");
    fireEvent.submit(name);
    expect(name.value).toBe("rim lite");
    expect(api.renameTag).not.toHaveBeenCalled();
  });

  it("adds another name, shows one that another tag has, and takes one off", async () => {
    const { api } = await opened();
    fireEvent.click(row("rim light"));
    const field = await screen.findByRole("textbox", { name: "Add a name" });
    type(field, "#Rim_Lighting");
    fireEvent.submit(field);
    await screen.findByRole("button", { name: "More for rim lighting" });
    await vi.waitFor(() => expect((field as HTMLInputElement).value).toBe(""));
    fireEvent.click(row("rim lite"));
    const other = await screen.findByRole("textbox", { name: "Add a name" });
    type(other, "rim lighting");
    fireEvent.submit(other);
    await screen.findByText('"rim lighting" is already another name of "rim light"');
    fireEvent.click(row("rim light"));
    fireEvent.click(await screen.findByRole("button", { name: "More for rim lighting" }));
    fireEvent.click(await screen.findByRole("menuitem", { name: "Remove" }));
    await vi.waitFor(() => expect(screen.queryByRole("button", { name: "More for rim lighting" })).toBeNull());
    expect(api.removeTagAlias).toHaveBeenCalledWith(1, "rim lighting");
  });

  it("deletes a tag at once, without asking, its button saying from how many files", async () => {
    const { api } = await opened();
    fireEvent.click(row("rim light"));
    fireEvent.click(await screen.findByRole("button", { name: /^Delete the tag from \d+ files?$/ }));
    expect(screen.queryByRole("dialog")).toBeNull();
    await vi.waitFor(() => expect(api.deleteTag).toHaveBeenCalledTimes(1));
    await vi.waitFor(() => expect(tableNames()).toEqual(["rim lite", "tmp"]));
  });

  it("deletes every tag on no file at once", async () => {
    const { api } = await opened();
    fireEvent.click(screen.getByRole("button", { name: /On no file/ }));
    fireEvent.click(screen.getByRole("button", { name: "Delete them all" }));
    await vi.waitFor(() => expect(api.deleteEmptyTags).toHaveBeenCalledTimes(1));
    await vi.waitFor(() => expect(tableNames()).toEqual([]));
  });

  it("deletes only the tags listed while a find narrows them", async () => {
    const { api } = await opened();
    const old = await api.addNewTag([], "old");
    await (await import("../tagmanager")).load();
    fireEvent.click(screen.getByRole("button", { name: /On no file/ }));
    await vi.waitFor(() => expect(tableNames().sort()).toEqual(["old", "tmp"]));
    const find = screen.getByRole("textbox", { name: "Find a tag or another name" });
    type(find, "old");
    await vi.waitFor(() => expect(tableNames()).toEqual(["old"]));
    fireEvent.click(screen.getByRole("button", { name: "Delete them all" }));
    await vi.waitFor(() => expect(api.deleteEmptyTags).toHaveBeenCalledWith([old.id]));
    type(find, "");
    await vi.waitFor(() => expect(tableNames()).toEqual(["tmp"]));
  });

  it("opens on a tag from the tag's menu, and comes back after a restart", async () => {
    const { api } = await startedApp(async (a) => a.addNewTag([101], "dusk"));
    const tagging = await import("../tagging");
    const tabs = await import("../tabs");
    const tm = await import("../tagmanager");
    const { TagMenu } = await import("./TagMenu");
    await tagging.readVocabulary();
    tagging.openMenu({ tag: 1 }, { x: 10, y: 10 });
    render(<TagMenu />);
    fireEvent.click(await screen.findByRole("menuitem", { name: "Manage this tag" }));
    expect(tabs.activeTab()?.kind).toBe("tags");
    expect(tm.chosen.value).toBe(1);
    await vi.waitFor(() => expect(api.managedTags).toHaveBeenCalled());
    expect(tabs.parse(tabs.record())?.tabs.map((t) => t.kind)).toEqual(["tags"]);
  });

  it("makes a new tag from the dialog, its kind from a prefix, and opens it with the cursor in Add a name", async () => {
    const { api } = await opened();
    fireEvent.click(screen.getByRole("button", { name: /Character/ }));
    fireEvent.click(screen.getByRole("button", { name: "New tag" }));
    const dialog = within(await screen.findByRole("dialog", { name: "New tag" }));
    expect(dialog.getByRole("button", { name: "Character" })).toBeTruthy();
    type(dialog.getByRole("textbox", { name: "Name" }), "artist:mori_k");
    await vi.waitFor(() => expect(dialog.getByRole("button", { name: "Artist" })).toBeTruthy());
    fireEvent.click(dialog.getByRole("button", { name: "Make the tag" }));
    await vi.waitFor(() => expect(api.createTag).toHaveBeenCalledWith("artist", "artist:mori_k"));
    await vi.waitFor(() => expect(tableNames()).toEqual(["mori_k"]));
    expect(screen.queryByRole("dialog", { name: "New tag" })).toBeNull();
    await vi.waitFor(() => expect(document.activeElement).toBe(screen.getByRole("textbox", { name: "Add a name" })));
  });

  it("turns Make the tag into Open when the kind has the name or it is another tag's other name", async () => {
    const { api } = await opened();
    await api.addTagAlias(1, "rimlight");
    const tm = await import("../tagmanager");
    await tm.load();
    window.dispatchEvent(new KeyboardEvent("keydown", { key: "n", ctrlKey: true }));
    const dialog = within(await screen.findByRole("dialog", { name: "New tag" }));
    const name = dialog.getByRole("textbox", { name: "Name" });
    type(name, "Rim Light");
    expect(await dialog.findByText("A general tag has this name already.")).toBeTruthy();
    type(name, "rimlight");
    expect(await dialog.findByText('"rimlight" is another name of "rim light" (general).')).toBeTruthy();
    type(name, "person:rim light");
    expect(await dialog.findByText("Also the name of a general tag. Both are kept, one per kind.")).toBeTruthy();
    type(name, "rimlight");
    fireEvent.click(await dialog.findByRole("button", { name: 'Open "rim light"' }));
    expect(api.createTag).not.toHaveBeenCalled();
    await vi.waitFor(() => expect(tm.chosen.value).toBe(1));
    expect(screen.queryByRole("dialog", { name: "New tag" })).toBeNull();
  });

  it("offers the rename that keeps the old name in Merge into…, when no tag of the kind has the name", async () => {
    const { api } = await opened();
    await (await import("../tagging")).readVocabulary();
    fireEvent.click(row("tmp"));
    fireEvent.click(await screen.findByRole("button", { name: "Merge into another tag" }));
    const field = await screen.findByRole("textbox", { name: "The tag to merge into" });
    type(field, "rim light");
    await screen.findByRole("menuitem", { name: /^rim light/ });
    expect(screen.queryByRole("menuitem", { name: /Rename to/ })).toBeNull();
    type(field, "artist:temp");
    fireEvent.click(
      await screen.findByRole("menuitem", { name: 'Rename to "artist:temp" and keep "tmp" as another name' }),
    );
    await vi.waitFor(() => expect(api.renameTagKeeping).toHaveBeenCalledWith(3, "artist:temp"));
    await vi.waitFor(() => expect(tableNames()).toContain("artist:temp"));
  });
});

describe("the tag NSFW, which comes with the app (board 232)", () => {
  it("has its name, kind, merge and delete greyed with the reason, and takes other names", async () => {
    await opened();
    const tm = await import("../tagmanager");
    tm.tags.value = (tm.tags.value ?? []).map((tag) => (tag.name === "tmp" ? { ...tag, builtin: "nsfw" } : tag));
    fireEvent.click(await vi.waitFor(() => row("tmp")));
    const remove = await screen.findByRole("button", { name: "Delete the tag" });
    const merge = screen.getByRole("button", { name: /^Merge into/ });
    for (const button of [remove, merge]) expect(button.getAttribute("aria-disabled")).toBe("true");
    expect(screen.getByRole("textbox", { name: "Name" }).hasAttribute("disabled")).toBe(true);
    expect(screen.getAllByText("The app uses this tag.").length).toBeGreaterThan(0);
    fireEvent.click(remove);
    expect(tableNames()).toContain("tmp");
  });
});

describe("the tag manager's counts (ADR 0051)", () => {
  it("reads the uses and suggested counts again when counts.changed names them, not on tags.changed of files", async () => {
    const { api, fake } = await opened();
    (await import("../app")).listenToChanges();
    api.managedTags.mockClear();
    fake.tagsChanged([101]);
    await flush();
    expect(api.managedTags).not.toHaveBeenCalled();
    fake.countsChanged({ suggested: true });
    await vi.waitFor(() => expect(api.managedTags).toHaveBeenCalledTimes(1));
  });
});

describe("the tag manager's Taggers (boards 38 and 48)", () => {
  it("lists each tagging role with its model or Not installed, says the missing photo tagger once, and opens Models", async () => {
    await startedApp(async () => {
      const controls = (await import("../test/fakeApi")).controlsOf(await import("../api"));
      const pixai = modelOf({ id: "pixai-v0.9", name: "PixAI tagger v0.9", state: "ready", active: ["tagger:image"] });
      controls.models.state = modelsStateOf([pixai]);
    });
    await (await import("../models")).load();
    const tabs = await import("../tabs");
    const { TagManager } = await import("./TagManager");
    tabs.openTags();
    render(<TagManager />);
    const nav = await screen.findByRole("navigation", { name: "Kind" });
    expect(within(nav).getByRole("heading", { name: "Taggers" })).toBeTruthy();
    const main = within(nav).getByRole("button", { name: /^PixAI tagger v0\.9/ });
    expect(main.textContent).toContain("In use");
    const photo = within(nav).getByRole("button", { name: /^Photo tagger/ });
    expect(photo.textContent).toContain("Not installed");
    expect(photo.title).toBe(
      "Photos are tagged by the main tagger alone, which knows drawings far better. Opens Models",
    );
    fireEvent.click(photo);
    const set = await import("../settings");
    await vi.waitFor(() => expect(tabs.activeTab()?.kind === "settings" && set.section.value === "models").toBe(true));
  });
});

describe("a read of the tags that failed", () => {
  it("shows in the manager with Try again, which reads again (board 75)", async () => {
    const app = await startedApp();
    const tags = vi.mocked(app.api.managedTags);
    const real = tags.getMockImplementation();
    tags.mockRejectedValue(rejection("internal", ""));
    const tabs = await import("../tabs");
    const { TagManager } = await import("./TagManager");
    tabs.openTags();
    render(<TagManager />);
    expect((await screen.findByRole("alert")).textContent).toContain("The tags could not be read.");
    if (real) tags.mockImplementation(real);
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    await vi.waitFor(() => expect(screen.queryByRole("alert")).toBeNull());
  });
});

describe("files from Explorer dropped on a tag's row (board 104)", () => {
  it("makes every row a place for them while the library has some, named by its tag for Go", async () => {
    await opened();
    const tagdrop = await import("../tagdrop");
    await vi.waitFor(() => expect(tableNames()).toEqual(["rim light", "rim lite", "tmp"]));
    expect(row("rim light").hasAttribute("data-file-drop-target")).toBe(false);
    tagdrop.fromExplorer([101]);
    await vi.waitFor(() => expect(row("rim light").getAttribute("data-drop-tag")).toBe("1"));
    expect(row("rim light").hasAttribute("data-drop-medium")).toBe(false);
    expect(row("tmp").getAttribute("data-drop-tag")).toBe("3");
    tagdrop.fromExplorer(null);
    await vi.waitFor(() => expect(row("rim light").hasAttribute("data-file-drop-target")).toBe(false));
  });
});

describe("the chosen tag's files from the broad breakpoint (board 248)", () => {
  /** The window as wide as the media query asks, or narrower. */
  const windowAt = (broad: boolean): void => {
    vi.stubGlobal("matchMedia", (query: string) => ({
      matches: broad && query === "(min-width: 2400px)",
      addEventListener: () => undefined,
      removeEventListener: () => undefined,
    }));
  };

  it("shows the tag's files beside a compact list in a broad window, and Show all opens the files view filtered by it", async () => {
    windowAt(true);
    const { api } = await opened();
    await vi.waitFor(() => expect(tableNames()).toEqual(["rim light", "rim lite", "tmp"]));
    fireEvent.click(row("rim light"));
    const files = within(await screen.findByRole("region", { name: "Its files" }));
    await vi.waitFor(() => expect(api.tagFiles).toHaveBeenCalledWith(1, false));
    expect(files.getByRole("radio", { name: "On the tag 2" }).getAttribute("aria-checked")).toBe("true");
    expect(within(screen.getByRole("grid")).getByRole("columnheader", { name: /Kind/ })).toBeTruthy();
    fireEvent.click(files.getByRole("radio", { name: "Suggested 0" }));
    await vi.waitFor(() => expect(api.tagFiles).toHaveBeenCalledWith(1, true));
    expect(await files.findByText("It is suggested on no file")).toBeTruthy();
    fireEvent.click(files.getByRole("button", { name: "Show all" }));
    const filtering = await import("../filtering");
    await vi.waitFor(() => expect(filtering.filter.value.tags).toContain(1));
    vi.unstubAllGlobals();
  });

  it("has no third region in a narrower window", async () => {
    windowAt(false);
    await opened();
    await vi.waitFor(() => expect(tableNames()).toEqual(["rim light", "rim lite", "tmp"]));
    fireEvent.click(row("rim light"));
    await screen.findByRole("region", { name: "rim light" });
    expect(screen.queryByRole("region", { name: "Its files" })).toBeNull();
    vi.unstubAllGlobals();
  });
});
