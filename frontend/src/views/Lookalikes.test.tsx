// The look-alike groups as they are drawn (design board 11), over a fake
// API: the sidebar's row that opens their tab, the heading with Tighter and
// Looser, the order, a group chosen with its files and the tags on some,
// Tag all with several tags as chips, Not alike with its toast, the menu's
// Take out, why each file is here (board 64: the facts, the captions, the
// order of the files, the popover from the menu and on I), how look-alikes
// differ from duplicates, and the state without the model.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { rejection } from "../test/fakeApi";
import { startedApp } from "../test/app";
import { dupRow } from "../test/fakeDuplicates";
import type { FakeGroup } from "../test/fakeLookalikes";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

/** A group of n files from id, the first its medoid; the second file carries the tag given. */
function group(id: number, n: number, alike: number, tag = 0): FakeGroup {
  const rows = Array.from({ length: n }, (_, i) => ({
    ...dupRow(id + i, `look${id + i}.png`),
    tags: i === 1 && tag !== 0 ? [tag] : [],
  }));
  return { id, alike, rows };
}

/** The app with these groups, the sidebar, the tab and the toast drawn. */
async function started(groups: FakeGroup[], before?: (fake: Awaited<ReturnType<typeof startedApp>>["fake"]) => void) {
  const app = await startedApp();
  app.fake.lookalikes.groups = groups;
  before?.(app.fake);
  await vi.waitFor(() => expect(app.boot.info.value).not.toBeNull());
  const tabs = await import("../tabs");
  const lk = await import("../lookalikes");
  const undo = await import("../undo");
  tabs.start(app.boot.info.value);
  undo.listen();
  lk.listen();
  const { Sidebar } = await import("./Sidebar");
  const { Lookalikes } = await import("./Lookalikes");
  const { Notice } = await import("./Notice");
  render(
    <>
      <Sidebar />
      <Lookalikes />
      <Notice />
    </>,
  );
  return { ...app, tabs, lk };
}

/** Opens the tab from the sidebar and waits for the groups. */
async function open(): Promise<void> {
  fireEvent.click(await screen.findByRole("button", { name: /Look-alikes/ }));
  await screen.findByRole("heading", { name: "Look-alike groups" });
}

describe("the tab", () => {
  it("opens from the sidebar with the count, Tighter and Looser and the bar", async () => {
    await started([group(10, 4, 0.9), group(20, 3, 0.88)]);
    await open();
    expect(screen.getByText("2 groups · 7 files")).toBeTruthy();
    expect(screen.getByText("Grouped when 85% alike or more")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Tighter" }));
    await screen.findByText("Grouped when 88% alike or more");
    await screen.findByText("Tighter: alike from 88%. 2 groups, 7 files");
  });

  it("waits while the groups are made again, and stops at the bounds with the reason", async () => {
    const { fake, api } = await started([group(10, 4, 0.9)]);
    fake.lookalikes.tau = 0.98;
    await open();
    const tighter = (): HTMLElement => screen.getByRole("button", { name: "Tighter" });
    fireEvent.click(tighter());
    fireEvent.click(tighter());
    await screen.findByText("Grouped when 99% alike or more");
    expect(api.lookalikesTighter).toHaveBeenCalledTimes(1);
    await vi.waitFor(() =>
      expect(tighter().getAttribute("title")).toBe("Already the tightest: files are grouped when 99% alike or more."),
    );
    expect(tighter().getAttribute("aria-disabled")).toBe("true");
    fireEvent.click(tighter());
    expect(api.lookalikesTighter).toHaveBeenCalledTimes(1);
    expect(screen.getByRole("button", { name: "Looser" }).getAttribute("aria-disabled")).toBeNull();
  });

  it("lists the groups largest first, or most alike first, and shows the one chosen", async () => {
    await started([group(10, 3, 0.95), group(20, 5, 0.86)]);
    await open();
    const list = screen.getByRole("listbox", { name: "The groups" });
    expect(
      within(list)
        .getAllByRole("option")
        .map((r) => r.getAttribute("aria-label")),
    ).toEqual(["Show the group of look20.png", "Show the group of look10.png"]);
    await screen.findByRole("heading", { name: "5 files alike" });
    const groupOrder = screen.getByRole("radiogroup", { name: "Order of the groups" });
    fireEvent.click(within(groupOrder).getByRole("radio", { name: "Most alike first" }));
    await screen.findByRole("heading", { name: "3 files alike" });
    expect(screen.getByText("named by look10.png")).toBeTruthy();
    expect(screen.getByText("95% to the named file, on average")).toBeTruthy();
    fireEvent.click(screen.getByRole("option", { name: "Show the group of look20.png" }));
    await screen.findByRole("heading", { name: "5 files alike" });
  });
});

describe("the group", () => {
  it("takes several tags as chips, a new name by New tag, and tags all the files with them in one call", async () => {
    const { api } = await started([group(10, 3, 0.9)]);
    const known = await api.addNewTag([101], "rim light");
    await (await import("../tagging")).readVocabulary();
    await open();
    const field = await screen.findByLabelText<HTMLInputElement>(/^Tags for all 3/);
    const tagAll = (): HTMLButtonElement => screen.getByRole<HTMLButtonElement>("button", { name: "Tag all" });
    expect(tagAll().disabled).toBe(true);
    fireEvent.input(field, { target: { value: "rim" } });
    fireEvent.click(await screen.findByRole("menuitem", { name: /rim light/ }));
    fireEvent.input(field, { target: { value: "aemeath" } });
    fireEvent.click(await screen.findByRole("menuitem", { name: /New tag/ }));
    expect(screen.getByRole("button", { name: "Remove rim light from the field" })).toBeTruthy();
    const newChip = screen.getByRole("button", { name: "Remove aemeath from the field" }).closest(".ap-chip");
    expect(newChip?.textContent).toContain("New");
    expect(newChip?.getAttribute("title")).toBe("Not a tag yet: Tag all makes it");
    expect(field.value).toBe("");
    fireEvent.keyDown(field, { key: "Backspace" });
    expect(screen.queryByRole("button", { name: "Remove aemeath from the field" })).toBeNull();
    fireEvent.input(field, { target: { value: "aemeath" } });
    fireEvent.click(await screen.findByRole("menuitem", { name: /New tag/ }));
    fireEvent.click(tagAll());
    await vi.waitFor(() => expect(api.addTags).toHaveBeenCalledTimes(1));
    expect(api.createTag).toHaveBeenCalledWith("general", "aemeath");
    const made = (await api.tags()).find((x) => x.name === "aemeath");
    expect(api.addTags).toHaveBeenCalledWith([10, 11, 12], [known.id, made?.id]);
    await vi.waitFor(() => expect(screen.queryByRole("button", { name: /from the field/ })).toBeNull());
  });

  it("shows the tags on some; a press on one puts it in Tag all", async () => {
    const { api, fake, tabs } = await started([]);
    const tag = await api.addNewTag([101], "rim light");
    await (await import("../tagging")).readVocabulary();
    fake.lookalikes.groups = [group(10, 3, 0.9, tag.id)];
    tabs.openLookalikes();
    await screen.findByText("Already on some:");
    fireEvent.click(screen.getByRole("button", { name: /rim light/ }));
    expect(screen.getByRole("button", { name: "Remove rim light from the field" })).toBeTruthy();
  });

  it("says Not alike with a toast that offers Undo", async () => {
    await started([group(10, 4, 0.9), group(20, 3, 0.9)]);
    await open();
    fireEvent.click(await screen.findByRole("button", { name: "These aren't alike" }));
    await screen.findByText("Marked 4 files not alike");
    expect(screen.getByRole("button", { name: "Undo" })).toBeTruthy();
    await screen.findByRole("heading", { name: "3 files alike" });
  });

  it("starts a file's menu with the three lines of every picture, then its own (board 71)", async () => {
    const { tabs } = await started([group(10, 4, 0.9)]);
    await open();
    const grid = await screen.findByLabelText("The files of the group");
    expect(within(grid).getAllByRole("button", { name: "Find similar" })).toHaveLength(4);
    fireEvent.contextMenu(within(grid).getByText("look12.png"));
    const menu = await screen.findByRole("menu");
    const lines = within(menu).getAllByRole("menuitem");
    expect(lines.slice(0, 5).map((m) => m.textContent)).toEqual([
      "OpenEnter",
      "Find similarShift S",
      "Like this palette",
      "Show in Explorer",
      "Why it is hereI",
    ]);
    fireEvent.keyDown(lines[0] ?? menu, { key: "Escape" });
    await vi.waitFor(() => {
      fireEvent.keyDown(window, { key: "S", shiftKey: true }); // once the tab listens to the keys
      expect(tabs.similarShown()).toBeDefined();
    });
  });

  it("takes one file out from its menu, never the file the group is named by", async () => {
    const { api } = await started([group(10, 4, 0.9)]);
    await open();
    const grid = await screen.findByLabelText("The files of the group");
    fireEvent.contextMenu(within(grid).getByText("look10.png"));
    const named = await screen.findByRole("menuitem", { name: /Take out of this group/ });
    expect(named.getAttribute("aria-disabled") ?? String(named.hasAttribute("disabled"))).toMatch(/true/);
    fireEvent.keyDown(named, { key: "Escape" });
    fireEvent.contextMenu(within(grid).getByText("look12.png"));
    fireEvent.click(await screen.findByRole("menuitem", { name: /Take out of this group/ }));
    await vi.waitFor(() => expect(api.takeOutOfGroup).toHaveBeenCalledWith(10, [12]));
    await screen.findByText("Took 1 file out of the group");
  });

  it("takes the files picked out together from the bar, greyed while the named file is among them (board 112, D4)", async () => {
    const { api } = await started([group(10, 5, 0.9)]);
    await open();
    const grid = await screen.findByLabelText("The files of the group");
    expect(screen.queryByRole("button", { name: "Select all" })).toBeNull();
    fireEvent.click(within(grid).getByText("look10.png"));
    fireEvent.click(within(grid).getByText("look12.png"), { ctrlKey: true });
    const bar = screen.getByRole("toolbar", { name: "Selection" });
    expect(within(bar).getByText("2 of 5 selected")).toBeTruthy();
    const out = within(bar).getByRole("button", { name: "Take these 2 out of the group" });
    expect(out.getAttribute("aria-disabled")).toBe("true");
    expect(out.getAttribute("title")).toBe(
      "The file the group is named by stays in it. Leave it out of the selection.",
    );
    fireEvent.click(within(grid).getByText("look10.png"), { ctrlKey: true });
    fireEvent.click(within(grid).getByText("look13.png"), { ctrlKey: true });
    fireEvent.click(within(bar).getByRole("button", { name: "Take these 2 out of the group" }));
    await vi.waitFor(() => expect(api.takeOutOfGroup).toHaveBeenCalledWith(10, [12, 13]));
    expect(api.takeOutOfGroup).toHaveBeenCalledTimes(1);
    await screen.findByText("Took 2 files out of the group");
  });

  it("shows copies of one picture as one tile with N copies, and opens them in Duplicates (round C)", async () => {
    const { tabs, api } = await started([{ ...group(10, 4, 0.9), copies: { 12: [13] } }]);
    await open();
    const grid = await screen.findByLabelText("The files of the group");
    expect(within(grid).queryByText("look13.png")).toBeNull();
    expect(within(grid).getByText("2 copies")).toBeTruthy();
    expect(within(grid).getByTitle(/2 copies of the same picture: look12\.png, look13\.png$/)).toBeTruthy();
    expect(screen.getByText("1 copy under one tile")).toBeTruthy();
    fireEvent.contextMenu(within(grid).getByText("look11.png"));
    expect(screen.queryByRole("menuitem", { name: "Show the copies" })).toBeNull();
    fireEvent.keyDown(await screen.findByRole("menuitem", { name: /Take out of this group/ }), { key: "Escape" });
    fireEvent.contextMenu(within(grid).getByText("look12.png"));
    fireEvent.click(await screen.findByRole("menuitem", { name: "Show the copies" }));
    await vi.waitFor(() => expect(tabs.activeTab()?.kind).toBe("duplicates"));
    await vi.waitFor(() =>
      expect(api.duplicateGroups).toHaveBeenCalledWith(
        expect.objectContaining({ find: "look12.png" }),
        expect.any(Number),
        expect.any(Number),
      ),
    );
  });

  it("tells look-alikes from duplicates when asked", async () => {
    await started([group(10, 3, 0.9)]);
    await open();
    fireEvent.click(screen.getByRole("button", { name: /Look-alikes against duplicates/ }));
    expect(await screen.findAllByText("The image similarity model")).toHaveLength(2);
    expect(screen.getByText("Keep one, send the others to the recycle bin")).toBeTruthy();
    const table = screen.getByRole("table", { name: "Look-alikes against duplicates" });
    expect(
      within(table)
        .getAllByRole("columnheader")
        .map((h) => h.textContent),
    ).toEqual(["", "Duplicates", "Look-alikes"]);
    expect(within(table).getAllByRole("row")).toHaveLength(5);
  });
});

describe("why each file is here (board 64)", () => {
  /** A group of 4 named by look10.png: 11 joined through others under the bar, 12 and 13 close. */
  function why(): FakeGroup {
    const g = group(10, 4, 0.9);
    g.why = {
      11: { similarity: 0.79, mutual: false, reason: "mutual" },
      12: { similarity: 0.97, mutual: true, reason: "mutual" },
      13: { similarity: 0.88, mutual: true, reason: "mutual" },
    };
    return g;
  }

  it("says the model, how alike from the lowest to the highest, and the bar", async () => {
    await started([why()]);
    await open();
    const facts = await screen.findByRole("group", { name: "Why these files are together" });
    expect(within(facts).getByText("M")).toBeTruthy();
    expect(within(facts).getByText("90% to the named file, on average")).toBeTruthy();
    await within(facts).findByText("From 79% to 97%");
    expect(within(facts).getByText("85% alike or more")).toBeTruthy();
    expect(within(facts).getByText("Tighter and Looser set it")).toBeTruthy();
  });

  it("marks a split group in the list and under its heading", async () => {
    const g = why();
    g.tau = 0.91;
    await started([g]);
    await open();
    expect(await screen.findByText("4 files · 90% · from a larger group")).toBeTruthy();
    expect(screen.getByText("Taken from a larger group")).toBeTruthy();
    expect(screen.getByText("91% alike or more")).toBeTruthy();
  });

  it("captions each file with its likeness and reason, most or least alike first", async () => {
    await started([why()]);
    await open();
    const grid = await screen.findByLabelText("The files of the group");
    const captions = (): string[] => [...grid.querySelectorAll(".ap-tile__label")].map((e) => e.textContent ?? "");
    await vi.waitFor(() =>
      expect(captions()).toEqual(["Names the group", "97% · Close to it", "88% · Close to it", "79% · Through others"]),
    );
    const tile = within(grid).getByText("look12.png").closest(".ap-tile");
    expect(tile?.getAttribute("title")).toBe(
      "97% alike to the named file. Close to the named file: each is among the files most like the other, 85% alike or more",
    );
    expect(screen.getByRole("heading", { name: /The files/ })).toBeTruthy();
    fireEvent.click(screen.getByRole("radio", { name: "Least alike first" }));
    await vi.waitFor(() => expect(captions()[0]).toBe("79% · Through others"));
    expect(captions()[3]).toBe("Names the group");
  });

  it("says why a file is here from its menu, and on I for the file under the cursor", async () => {
    const { lk } = await started([why()]);
    await open();
    const grid = await screen.findByLabelText("The files of the group");
    fireEvent.contextMenu(within(grid).getByText("look11.png"));
    fireEvent.click(await screen.findByRole("menuitem", { name: /Why it is here/ }));
    const pop = await screen.findByRole("dialog", { name: "Why it is in this group" });
    expect(within(pop).getByText("79%, under the group's 85%")).toBeTruthy();
    const sentence = "Close through others: it is like other files of the group more than look10.png itself.";
    expect(within(pop).getByText(sentence)).toBeTruthy();
    expect(within(pop).getByText("M, grouped when 85% alike or more")).toBeTruthy();
    fireEvent.click(within(pop).getByRole("button", { name: "Take out of this group" }));
    await vi.waitFor(() => expect(screen.queryByRole("dialog", { name: "Why it is in this group" })).toBeNull());
    await screen.findByText("Took 1 file out of the group");
    lk.moveTo(0);
    fireEvent.keyDown(window, { key: "i" });
    const named = await screen.findByRole("dialog", { name: "Why it is in this group" });
    expect(within(named).getByText("Names the group: it is the file most like the others.")).toBeTruthy();
    const out = within(named).getByRole<HTMLButtonElement>("button", { name: "Take out of this group" });
    expect(out.disabled).toBe(true);
  });
});

describe("without the model", () => {
  it("has no row in the sidebar, and the tab says where groups come from", async () => {
    const { tabs } = await started([], (fake) => {
      fake.lookalikes.groupsFail = rejection("unavailable", "no_embedder");
    });
    expect(screen.queryByRole("button", { name: /Look-alikes/ })).toBeNull();
    tabs.openLookalikes();
    await screen.findByText("Look-alike groups need the image similarity model");
    expect(screen.getByText(/groups appear once your images are read/)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Open Models" }));
    const set = await import("../settings");
    expect(tabs.activeTab()?.kind === "settings" && set.section.value === "models").toBe(true);
  });

  it("shows a read that failed in danger with Try again, which reads again", async () => {
    const { tabs, fake } = await started([group(100, 4, 0.9)], (f) => {
      f.lookalikes.groupsFail = rejection("internal", "disk_gone");
    });
    tabs.openLookalikes();
    const alert = await screen.findByRole("alert");
    expect(alert.textContent).toContain("The look-alike groups could not be loaded.");
    fake.lookalikes.groupsFail = null;
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    await vi.waitFor(() => expect(screen.queryByRole("alert")).toBeNull());
  });
});

describe("the look-only viewer over a group (board 57)", () => {
  it("opens on Enter on the file under the cursor and comes back with the file ended on selected", async () => {
    const { lk } = await started([group(100, 4, 0.9)]);
    const { Viewer } = await import("./Viewer");
    render(<Viewer />);
    const v = await import("../viewer");
    await open();
    await vi.waitFor(() => expect(lk.files.value).toHaveLength(4));
    lk.moveTo(1);
    fireEvent.keyDown(window, { key: "Enter" });
    await screen.findByText("Look only");
    expect(v.ids()).toEqual([100, 101, 102, 103]);
    expect(v.file()).toBe(101);
    expect(screen.getByRole("button", { name: "Look-alikes" })).toBeTruthy();
    await vi.waitFor(() => {
      fireEvent.keyDown(window, { key: "ArrowRight" }); // once the viewer listens to the keys
      expect(v.file()).toBe(102);
    });
    fireEvent.keyDown(window, { key: "Escape" });
    expect(v.isOpen()).toBe(false);
    expect(lk.selectedFiles().map((r) => r.id)).toEqual([102]);
    expect(screen.getByRole("heading", { name: "Look-alike groups" })).toBeTruthy();
  });
});
