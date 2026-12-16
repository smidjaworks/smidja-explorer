// An import's result, again (board 63), over a fake API: History offers
// "Show the result" for an import whose result is kept (the heading's
// first button, Enter, the row's menu and a double-click) and nothing for
// other steps; the dialog says when and from where, with the folder's
// pictures as it is now; undone, it offers Redo the import; the toast and
// the pill lead to the same dialog.

import { act, fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";
import { folderImportOf, importPlanOf, importResultOf } from "../test/fakeFileWork";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The app started with an import step whose result is kept, and a step of tags after it; History drawn and open. */
async function opened() {
  const app = await startedApp();
  app.fake.made({ action: "file.import", args: { from: "gallery-dl" }, files: 60, hasResult: true });
  app.fake.made({ action: "tags.add", args: { tag: "rim light" }, files: 5 });
  const tabs = await import("../tabs");
  tabs.start(app.boot.info.value);
  const undo = await import("../undo");
  await undo.load();
  const step = { id: undo.history.value?.steps.find((st) => st.hasResult)?.id ?? -1 };
  app.fake.fileWork.results[step.id] = importResultOf({ copied: 60, dest: 5 });
  const { History } = await import("./History");
  const { FolderImportDialogs } = await import("./FolderImport");
  render(
    <>
      <History />
      <FolderImportDialogs />
    </>,
  );
  act(() => tabs.openHistory());
  const table = await screen.findByRole("grid", { name: "Steps" });
  const row = (what: RegExp): HTMLElement => within(table).getByText(what).closest<HTMLElement>("[role=row]") ?? table;
  return { ...app, undo, step, row };
}

const button = (name: string): HTMLElement => screen.getByRole("button", { name });

describe("History", () => {
  it("says the result is kept, and offers it first while the import is chosen", async () => {
    const { api, step, row } = await opened();
    expect(screen.getByText("Done · result kept")).toBeDefined();
    fireEvent.click(row(/^Added/));
    expect(screen.queryByRole("button", { name: "Show the result" })).toBeNull();
    expect(button("Undo to here").className).toContain("primary");
    fireEvent.click(row(/^Imported/));
    const show = button("Show the result");
    expect(show.className).toContain("primary");
    expect(button("Undo to here").className).not.toContain("primary");
    expect(show.compareDocumentPosition(button("Undo to here")) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    fireEvent.click(show);
    await screen.findByText("60 files imported into Artists");
    expect(api.folderImportResult).toHaveBeenCalledWith(step.id);
  });

  it("opens the result on a double-click of the import's row, with when, where from and the folder's pictures", async () => {
    const { row } = await opened();
    fireEvent.dblClick(row(/^Added/));
    expect(screen.queryByText("60 files imported into Artists")).toBeNull();
    fireEvent.dblClick(row(/^Imported/));
    await screen.findByText("60 files imported into Artists");
    expect(screen.getByText(/, from E:\\Downloads\\gallery-dl\.$/)).toBeDefined();
    const pictures = await screen.findByRole("group", { name: "Pictures of the folder it made" });
    expect(pictures.querySelectorAll(".ap-tile")).toHaveLength(16);
    expect(screen.getByText(/^The folder as it is now/)).toBeDefined();
    fireEvent.click(button("Done"));
    expect(screen.queryByText("60 files imported into Artists")).toBeNull();
  });

  it("offers Find similar on the folder's pictures, its menu starting with the three lines (board 71)", async () => {
    const { row } = await opened();
    fireEvent.dblClick(row(/^Imported/));
    const pictures = await screen.findByRole("group", { name: "Pictures of the folder it made" });
    expect(within(pictures).getAllByRole("button", { name: "Find similar" })).toHaveLength(16);
    const first = pictures.querySelector<HTMLElement>("[data-file]");
    if (!first) throw new Error("no picture");
    fireEvent.contextMenu(first);
    const menu = await screen.findByRole("menu");
    expect(menu.closest("dialog")).not.toBeNull(); // drawn inside the dialog, which lies over everything
    const lines = within(menu).getAllByRole("menuitem");
    expect(lines.map((m) => m.textContent)).toEqual([
      "Open",
      "Find similarShift S",
      "Like this palette",
      "Show in Explorer",
    ]);
    fireEvent.click(lines[1] ?? menu);
    await vi.waitFor(() => expect(screen.queryByText("60 files imported into Artists")).toBeNull());
    const tabs = await import("../tabs");
    const similar = await import("../similar");
    await vi.waitFor(() => expect(similar.searchOf(tabs.similarShown() ?? 0)?.dir).toBe(5));
  });

  it("is a Table: the arrows choose a step, Enter on the import's row shows its result", async () => {
    const { undo, step, row } = await opened();
    fireEvent.click(row(/^Added/));
    const added = undo.chosen.value;
    fireEvent.keyDown(row(/^Added/), { key: "End" });
    fireEvent.keyDown(row(/^Added/), { key: "Home" });
    expect(undo.chosen.value).not.toBe(0);
    const imported = row(/^Imported/);
    fireEvent.click(imported);
    expect(undo.chosen.value).toBe(step.id);
    expect(imported.getAttribute("aria-selected")).toBe("true");
    expect(undo.chosen.value).not.toBe(added);
    fireEvent.keyDown(imported, { key: "Enter" });
    await screen.findByText("60 files imported into Artists");
  });

  it("leaves Enter to the button it presses", async () => {
    const { row } = await opened();
    fireEvent.click(row(/^Imported/));
    const pressed = fireEvent.keyDown(button("Undo to here"), { key: "Enter" });
    expect(pressed).toBe(true); // not prevented, so the browser presses the button
    expect(screen.queryByText("60 files imported into Artists")).toBeNull();
  });

  it("offers the result first in the row's menu, as Enter does", async () => {
    const { row } = await opened();
    fireEvent.contextMenu(row(/^Added/), { clientX: 10, clientY: 10 });
    expect(screen.queryByRole("menuitem", { name: /Show the result/ })).toBeNull();
    fireEvent.keyDown(screen.getByRole("menu"), { key: "Escape" });
    fireEvent.contextMenu(row(/^Imported/), { clientX: 10, clientY: 10 });
    const items = await screen.findAllByRole("menuitem");
    expect(items[0]?.textContent).toContain("Show the result");
    fireEvent.click(items[0] as HTMLElement);
    await screen.findByText("60 files imported into Artists");
    fireEvent.click(button("Done"));
    fireEvent.keyDown(window, { key: "Enter" });
    await screen.findByText("60 files imported into Artists");
  });

  it("says an undone import's result was undone, with no pictures, and Redo the import while it can", async () => {
    const { api, undo, row } = await opened();
    await api.undo();
    await api.undo();
    await undo.load();
    fireEvent.dblClick(row(/^Imported/));
    await screen.findByText("Undone");
    expect(screen.getByText("Undone · result kept")).toBeDefined();
    expect(screen.queryByRole("group", { name: "Pictures of the folder it made" })).toBeNull();
    fireEvent.click(button("Redo the import"));
    await vi.waitFor(() => expect(api.redo).toHaveBeenCalled());
  });
});

describe("the toast and the pill", () => {
  it("open the result of the import that ran last", async () => {
    const app = await startedApp();
    const fi = await import("../folderimport");
    const { actionsOf } = await import("./Notice");
    const { FolderImportDialogs } = await import("./FolderImport");
    const { TransferPill } = await import("./Transfers");
    fi.listen(() => false);
    render(
      <>
        <TransferPill />
        <FolderImportDialogs />
      </>,
    );
    const plan = importPlanOf({});
    app.fake.folderImported(folderImportOf({ rev: 2, phase: "copying", plan, transfer: 42 }));
    app.fake.folderImported(folderImportOf({ rev: 3, phase: "done", plan, transfer: 42, result: importResultOf({}) }));
    await screen.findByText("Import done: 9 files");
    fireEvent.click(button("Show"));
    await screen.findByText("9 files imported into Artists");
    expect(screen.queryByText("Import done: 9 files")).toBeNull();
    fireEvent.click(button("Done"));
    const acts = actionsOf({ kind: "imported", count: 9, dest: "Artists" });
    expect(acts.map((a) => a.label)).toEqual(["Undo", "Show the result"]);
    act(() => acts[1]?.onClick());
    await screen.findByText("9 files imported into Artists");
  });
});
