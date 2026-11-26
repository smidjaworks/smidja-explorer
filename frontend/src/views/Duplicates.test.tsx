// The duplicates as they are drawn (design board 12), over a fake API: the
// row in the sidebar that opens their tab, the groups and the cards, a chain
// whose far copy stays, the move asked first with its toast or its results,
// deleting switched off, and no duplicates.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { DuplicateGroup } from "../api";
import { startedApp } from "../test/app";
import { dupCopy, dupGroup, dupRow } from "../test/fakeDuplicates";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

const exact = (): DuplicateGroup =>
  dupGroup(true, [dupCopy(dupRow(1, "hands.png")), dupCopy(dupRow(2, "hands copy.png"), { note: "for the cover" })]);

/** 11 like 12, 12 like 13: 13 is no pair of 11, which is kept. */
const chain = (): DuplicateGroup =>
  dupGroup(false, [
    dupCopy(dupRow(11, "aemeath.jpg", 3000), { pairs: [12], siteName: "Pixiv" }),
    dupCopy(dupRow(12, "8841_p0.jpg", 2000), { pairs: [11, 13] }),
    dupCopy(dupRow(13, "image (14).webp", 1000), { pairs: [12] }),
  ]);

/** The app with these groups, deleting on or off, the sidebar, the screen and the toast drawn. */
async function started(groups: DuplicateGroup[], allow = true) {
  const app = await startedApp();
  app.fake.duplicates.groups = groups;
  const set = await import("../settings");
  await vi.waitFor(() => expect(app.s.info.value).not.toBeNull());
  if (allow) await set.setAllowDelete(true);
  const dupes = await import("../duplicates");
  const tabs = await import("../tabs");
  tabs.start(app.s.info.value);
  dupes.listen();
  const { Sidebar } = await import("./Sidebar");
  const { Duplicates } = await import("./Duplicates");
  const { Notice } = await import("./Notice");
  render(
    <>
      <Sidebar />
      <Duplicates />
      <Notice />
    </>,
  );
  return { ...app, dupes, tabs, set };
}

/** Opens the tab from the sidebar and waits for the groups. */
async function open(): Promise<void> {
  fireEvent.click(await screen.findByRole("button", { name: /Duplicates/ }));
  await screen.findByText(/groups? in the library folders/);
}

/** The card of a copy, found by its name. */
function card(name: string): HTMLElement {
  const found = screen.getByTitle(name).closest<HTMLElement>(".dupes__card");
  if (!found) throw new Error(`no card for ${name}`);
  return found;
}

describe("the duplicates", () => {
  it("open in a tab from the sidebar, the same file first", async () => {
    const { tabs } = await started([exact(), chain()]);
    await open();
    expect(tabs.activeTab()?.kind).toBe("duplicates");
    const kinds = screen.getAllByRole("table").map((t) => t.getAttribute("aria-label"));
    expect(kinds).toEqual(["The same file", "The same picture"]);
    expect(screen.getByText("2 copies of the same file")).toBeTruthy();
    expect(within(card("hands.png")).getByText("Keep · suggested: the longest on this disk")).toBeTruthy();
    expect(within(card("hands copy.png")).getByText("Goes to the recycle bin")).toBeTruthy();
    expect(within(card("hands copy.png")).getByText('"for the cover"')).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Not the same picture" })).toBeNull();
  });

  it("show a chain's far copy as staying, and keep another copy on request", async () => {
    await started([chain()]);
    await open();
    expect(within(card("aemeath.jpg")).getByText("Keep · suggested: the largest file")).toBeTruthy();
    expect(within(card("image (14).webp")).getByText(/Stays/)).toBeTruthy();
    expect(within(card("image (14).webp")).queryByRole("button", { name: "Not the same picture" })).toBeNull();
    expect(within(card("8841_p0.jpg")).getByRole("button", { name: "Not the same picture" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Move the other 1 to the recycle bin" })).toBeTruthy();
    fireEvent.click(within(card("8841_p0.jpg")).getByRole("button", { name: "Keep this one instead" }));
    expect(within(card("8841_p0.jpg")).getByText("Keep · your choice")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Move the other 2 to the recycle bin" })).toBeTruthy();
  });

  it("move the others after a question with Cancel first, and say so in a toast", async () => {
    const { api } = await started([exact()]);
    await open();
    fireEvent.click(screen.getByRole("button", { name: "Move the other 1 to the recycle bin" }));
    const dialog = await screen.findByRole("dialog");
    const buttons = within(dialog).getAllByRole("button");
    expect(buttons.map((b) => b.textContent)).toEqual(["Cancel", "Move 1 copy"]);
    fireEvent.click(within(dialog).getByRole("button", { name: "Move 1 copy" }));
    expect(await screen.findByText("1 copy moved to the recycle bin")).toBeTruthy();
    expect(api.removeDuplicates).toHaveBeenCalledWith(1, [2]);
    expect(await screen.findByText("No duplicates in the library folders")).toBeTruthy();
    expect(screen.queryByRole("button", { name: /Duplicates/ })).toBeNull();
  });

  it("list what became of each copy when one was not moved", async () => {
    const three = dupGroup(
      true,
      [1, 2, 3].map((id) => dupCopy(dupRow(id, `f${id}.png`))),
    );
    const { fake } = await started([three]);
    fake.duplicates.refusals.set(3, "too_large_for_bin");
    await open();
    fireEvent.click(screen.getByRole("button", { name: "Move the other 2 to the recycle bin" }));
    fireEvent.click(within(await screen.findByRole("dialog")).getByRole("button", { name: "Move 2 copies" }));
    expect(await screen.findByText("1 of 2 copies was not moved.")).toBeTruthy();
    const results = screen.getByRole("table", { name: "What became of each copy" });
    expect(within(results).getByText("In the recycle bin")).toBeTruthy();
    expect(within(results).getByText("Not moved: it is too large for the recycle bin")).toBeTruthy();
  });

  it("say when deleting is off, without the move, and open Settings at Files", async () => {
    const { set, tabs } = await started([chain()], false);
    await open();
    expect(screen.queryByRole("button", { name: /Move the other/ })).toBeNull();
    expect(screen.queryByText(/gets from the other/)).toBeNull();
    expect(within(card("8841_p0.jpg")).getByText("Another copy")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Open Settings" }));
    expect(tabs.activeTab()?.kind).toBe("settings");
    expect(set.section.value).toBe("files");
  });

  it("answer keep all, and show when there is none left", async () => {
    const { api } = await started([chain()]);
    await open();
    fireEvent.click(screen.getByRole("button", { name: "Keep all" }));
    expect(await screen.findByText("No duplicates in the library folders")).toBeTruthy();
    expect(api.keepAllDuplicates).toHaveBeenCalledWith([11, 12, 13]);
  });
});
