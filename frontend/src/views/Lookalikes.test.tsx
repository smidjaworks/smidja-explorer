// The look-alike groups as they are drawn (design board 11), over a fake
// API: the sidebar's row that opens their tab, the heading with Tighter and
// Looser, the order, a group chosen with its files and the tags on some,
// Tag all, Not alike with its toast, the menu's Take out, how look-alikes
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
  await vi.waitFor(() => expect(app.s.info.value).not.toBeNull());
  const tabs = await import("../tabs");
  const lk = await import("../lookalikes");
  const undo = await import("../undo");
  tabs.start(app.s.info.value);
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
    expect(screen.getByText("alike from 85%")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Tighter" }));
    await screen.findByText("alike from 88%");
    await screen.findByText("Tighter: alike from 88%. 2 groups, 7 files");
  });

  it("lists the groups largest first, or most alike first, and shows the one chosen", async () => {
    await started([group(10, 3, 0.95), group(20, 5, 0.86)]);
    await open();
    const list = screen.getByRole("list", { name: "The groups" });
    expect(
      within(list)
        .getAllByRole("listitem")
        .map((r) => r.getAttribute("aria-label")),
    ).toEqual(["Show the group of look20.png", "Show the group of look10.png"]);
    await screen.findByRole("heading", { name: "5 files alike" });
    fireEvent.click(screen.getByRole("button", { name: "Most alike first" }));
    await screen.findByRole("heading", { name: "3 files alike" });
    expect(screen.getByText("Alike 95% on average")).toBeTruthy();
    fireEvent.click(screen.getByRole("listitem", { name: "Show the group of look20.png" }));
    await screen.findByRole("heading", { name: "5 files alike" });
  });
});

describe("the group", () => {
  it("tags all the files by a new name in one call", async () => {
    const { api } = await started([group(10, 3, 0.9)]);
    await open();
    const field = await screen.findByLabelText("Tag all 3");
    fireEvent.input(field, { target: { value: "aemeath" } });
    fireEvent.click(screen.getByRole("button", { name: "Tag all" }));
    await vi.waitFor(() => expect(api.addNewTag).toHaveBeenCalledWith([10, 11, 12], "aemeath"));
    expect(api.addNewTag).toHaveBeenCalledTimes(1);
  });

  it("shows the tags on some; a press on one puts it in Tag all", async () => {
    const { api, fake, tabs } = await started([]);
    const tag = await api.addNewTag([101], "rim light");
    await (await import("../tagging")).readVocabulary();
    fake.lookalikes.groups = [group(10, 3, 0.9, tag.id)];
    tabs.openLookalikes();
    await screen.findByText("Tags already on some:");
    fireEvent.click(screen.getByRole("button", { name: /rim light/ }));
    expect(screen.getByLabelText<HTMLInputElement>("Tag all 3").value).toBe("rim light");
  });

  it("says Not alike with a toast that offers Undo", async () => {
    await started([group(10, 4, 0.9), group(20, 3, 0.9)]);
    await open();
    fireEvent.click(await screen.findByRole("button", { name: "Not alike" }));
    await screen.findByText("Marked 4 files not alike");
    expect(screen.getByRole("button", { name: "Undo" })).toBeTruthy();
    await screen.findByRole("heading", { name: "3 files alike" });
  });

  it("takes one file out from its menu, never the file the group is named by", async () => {
    const { api } = await started([group(10, 4, 0.9)]);
    await open();
    const grid = await screen.findByLabelText("The files of the group");
    fireEvent.contextMenu(within(grid).getByTitle("look10.png"));
    const named = await screen.findByRole("menuitem", { name: /Take out of this group/ });
    expect(named.getAttribute("aria-disabled") ?? String(named.hasAttribute("disabled"))).toMatch(/true/);
    fireEvent.keyDown(named, { key: "Escape" });
    fireEvent.contextMenu(within(grid).getByTitle("look12.png"));
    fireEvent.click(await screen.findByRole("menuitem", { name: /Take out of this group/ }));
    await vi.waitFor(() => expect(api.takeOutOfGroup).toHaveBeenCalledWith(10, 12));
    await screen.findByText("Took 1 file out of the group");
  });

  it("tells look-alikes from duplicates when asked", async () => {
    await started([group(10, 3, 0.9)]);
    await open();
    fireEvent.click(screen.getByRole("button", { name: /Look-alikes against duplicates/ }));
    expect(await screen.findAllByText("The image similarity model")).toHaveLength(2);
    expect(screen.getByText("Keep one, send the others to the recycle bin")).toBeTruthy();
  });
});

describe("without the model", () => {
  it("has no row in the sidebar, and the tab says where groups come from", async () => {
    const { tabs } = await started([], (fake) => {
      fake.lookalikes.groupsFail = rejection("unavailable", "no_embedder");
    });
    expect(screen.queryByRole("button", { name: /Look-alikes/ })).toBeNull();
    tabs.openLookalikes();
    await screen.findByText("No look-alike groups yet");
    expect(screen.getByText(/They come from the image similarity model/)).toBeTruthy();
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
