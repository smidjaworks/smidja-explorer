// The export and the import as they are drawn (design board 43), over a fake
// API: each dialog, the pill, the toasts, the refusals and the files not found.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { beforeEach, describe, expect, it, vi } from "vitest";
import * as api from "../api";
import { controlsOf } from "../test/fakeApi";
import { exchangeOf } from "../test/fakeExchange";
import * as ex from "../exchange";
import * as notice from "../notice";
import * as undo from "../undo";
import { ExchangeDialogs, ExchangePill } from "./Exchange";
import { ExchangeCards } from "./ExchangeSettings";
import { ImportDialogs } from "./ImportDialogs";
import { Notice } from "./Notice";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const fake = controlsOf(api);
const button = (name: string): HTMLElement => screen.getByRole("button", { name });

const header = (path: string): api.ExportHeader => ({
  path,
  version: 1,
  app: "0.3.0",
  exportedMs: Date.UTC(2026, 10, 30, 15, 2),
  files: 1200,
  tags: 48,
  aliases: 3,
  collections: 2,
  views: 1,
  collection: "",
  roots: [
    { id: 1, path: "D:\\Refs", library: true, files: 1100, here: "D:\\Refs" },
    { id: 2, path: "D:\\Screenshots", library: true, files: 100, here: "" },
  ],
});

function draw(): void {
  render(
    <>
      <ExchangeCards />
      <ExchangeDialogs />
      <ImportDialogs />
      <ExchangePill />
      <Notice />
    </>,
  );
}

beforeEach(() => {
  fake.reset();
  ex.dialog.value = null;
  ex.now.value = null;
  ex.shown.value = false;
  notice.dismiss();
  ex.listen();
});

describe("the export", () => {
  it("opens its dialog from the settings, refuses a library folder, then runs with its dialog and pill", async () => {
    draw();
    fireEvent.click(button("Export…"));
    await vi.waitFor(() => expect(screen.getByText("1,200 with something of yours, of 1,500")).toBeDefined());
    expect(screen.getByDisplayValue("reflib-export-2026-11-30.jsonl")).toBeDefined();
    ex.dialog.value = ex.dialog.value?.kind === "export" ? { ...ex.dialog.value, folder: "D:\\Refs\\Art" } : null;
    fireEvent.click(button("Export"));
    await vi.waitFor(() => expect(screen.getByText(/Choose a folder outside the library/)).toBeDefined());

    ex.dialog.value = ex.dialog.value?.kind === "export" ? { ...ex.dialog.value, folder: "C:\\Out" } : null;
    fireEvent.click(button("Export"));
    await vi.waitFor(() =>
      expect(api.startExport).toHaveBeenCalledWith(0, "C:\\Out", "reflib-export-2026-11-30.jsonl"),
    );
    fake.exchanged(exchangeOf({ rev: 2, done: 100, total: 1200 }));
    await vi.waitFor(() => expect(screen.getByText("Writing 100 of 1,200 files")).toBeDefined());
    fireEvent.click(button("Hide"));
    await vi.waitFor(() => expect(screen.getByText("Exporting · 8%")).toBeDefined());
    fake.exchanged(exchangeOf({ rev: 3, done: 100, total: 1200, held: "game" }));
    fireEvent.click(screen.getByText("Exporting · 8%"));
    await vi.waitFor(() =>
      expect(screen.getByText("Held: a full-screen program is in front · 100 of 1,200 files")).toBeDefined(),
    );
  });

  it("ends with a toast that shows the file in Explorer, and no toast for a job that ended before", async () => {
    draw();
    ex.seed(exchangeOf({ id: 1, state: "done" }));
    expect(notice.notice.value).toBeNull();
    fake.exchanged(exchangeOf({ id: 2, rev: 1, state: "writing", total: 3 }));
    const result = { path: "C:\\Out\\e.jsonl", bytes: 900, files: 3, tags: 2, aliases: 0, collections: 1, views: 0 };
    fake.exchanged(exchangeOf({ id: 2, rev: 2, state: "done", total: 3, done: 3, export: result }));
    await vi.waitFor(() => expect(screen.getByText("Exported 3 files to e.jsonl")).toBeDefined());
    fireEvent.click(button("Show in Explorer"));
    expect(api.revealExport).toHaveBeenCalled();
  });
});

describe("the import", () => {
  it("asks where a folder not found is now, and imports once each folder is chosen or left out", async () => {
    fake.exchange.headers.set("E:\\e.jsonl", header("E:\\e.jsonl"));
    fake.exchange.picked = "E:\\e.jsonl";
    draw();
    fireEvent.click(button("Add tags from an export…"));
    await vi.waitFor(() => expect(screen.getByText("Add from e.jsonl")).toBeDefined());
    expect(screen.getByText("Not chosen")).toBeDefined();
    const roots = screen.getByRole("table", { name: "Where the folders are" });
    expect(within(roots).getAllByRole("columnheader")[2]?.className).toContain("is-end");
    fireEvent.click(button("Add"));
    expect(api.startImport).not.toHaveBeenCalled(); // Screenshots has no folder yet
    fireEvent.click(screen.getByText("Leave it out"));
    await vi.waitFor(() => expect(screen.getByText("Left out")).toBeDefined());
    fireEvent.click(button("Add"));
    await vi.waitFor(() =>
      expect(api.startImport).toHaveBeenCalledWith("E:\\e.jsonl", [
        { id: 1, path: "D:\\Refs" },
        { id: 2, path: "" },
      ]),
    );
  });

  it("shows the files read first, then the result, an Undo toast and the files not found", async () => {
    draw();
    ex.shown.value = true;
    fake.exchanged(exchangeOf({ kind: "import", state: "reading", hashed: 52, toHash: 148 }));
    await vi.waitFor(() => expect(screen.getByText("Reading the files first: 52 of 148")).toBeDefined());
    expect(screen.getByText("Matching: waits for the files to be read")).toBeDefined();
    const result = {
      matched: 140,
      notFound: 2,
      changed: 1,
      several: 0,
      leftOut: 0,
      notesKept: 1,
      descriptionsKept: 1,
      collectionsLeft: 1,
      sequencesLeft: 2,
      pinsAdded: 3,
      pinsAway: 1,
      pinsLeftOut: 0,
      step: 9,
      aliasesSkipped: 0,
      skippedAliases: [],
    };
    fake.exchange.undoable = 9;
    fake.exchange.unmatched = [
      {
        path: "Refs/Hands/warm_04.jpg",
        size: 880_000,
        reason: "not_found",
        tags: 2,
        note: true,
        description: true,
        collections: ["favourites"],
      },
    ];
    fake.exchanged(exchangeOf({ kind: "import", rev: 2, state: "done", import: result }));
    await vi.waitFor(() => expect(screen.getByText("140 files matched")).toBeDefined());
    expect(screen.getByText("1 file: the same path with other content; not matched")).toBeDefined();
    expect(screen.getByText("1 file already had another description of yours here")).toBeDefined();
    expect(screen.getByText("1: its name is taken here by a collection of other files")).toBeDefined();
    expect(screen.getByText("Sequences left out")).toBeDefined();
    expect(screen.getByText("2: they could not be made here")).toBeDefined();
    expect(screen.getByText(/^3 pins added to the sidebar\. 1 of them/)).toBeDefined();
    expect(screen.getByText("Added tags and notes to 140 files")).toBeDefined();
    fireEvent.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Show the files not found" }));
    await vi.waitFor(() => expect(screen.getByText("2 tags, a note, a description, in Favourites")).toBeDefined());
    const notFound = screen.getByRole("table", { name: "Not found" });
    expect(within(notFound).getAllByRole("columnheader")[1]?.className).toContain("is-end");
    fireEvent.click(button("Undo"));
    await vi.waitFor(() => expect(api.undoStep).toHaveBeenCalledWith(9));
  });

  it("ends with one toast, its own: the history does not announce the import's step again", async () => {
    const { container } = render(<Notice />);
    undo.listen();
    await vi.waitFor(() => expect(undo.history.value).not.toBeNull());
    fake.made({ action: "import", files: 3 });
    await vi.waitFor(() => expect(undo.history.value?.steps[0]?.action).toBe("import"));
    expect(notice.notice.value).toBeNull(); // the step is the import's to say
    const step = undo.history.value?.steps[0] ?? { id: 0 };
    const result = {
      matched: 3,
      notFound: 0,
      changed: 0,
      several: 0,
      leftOut: 0,
      notesKept: 0,
      descriptionsKept: 0,
      collectionsLeft: 0,
      sequencesLeft: 0,
      pinsAdded: 0,
      pinsAway: 0,
      pinsLeftOut: 0,
      step: step.id,
      aliasesSkipped: 0,
      skippedAliases: [],
    };
    fake.exchanged(exchangeOf({ kind: "import", rev: 2, state: "done", import: result }));
    await vi.waitFor(() => expect(screen.getByText("Added tags and notes to 3 files")).toBeDefined());
    expect(container.querySelectorAll(".ap-toast")).toHaveLength(1);
  });

  it("opens the files the last import did not find again from the settings, once the result is closed", async () => {
    draw();
    expect(screen.queryByRole("button", { name: "Show the files not found" })).toBeNull();
    fake.exchange.unmatched = [
      { path: "Refs/a.jpg", size: 10, reason: "not_found", tags: 1, note: false, description: false, collections: [] },
    ];
    await ex.loadNotFound();
    fireEvent.click(await screen.findByRole("button", { name: "Show the files not found" }));
    await vi.waitFor(() => expect(screen.getByRole("table", { name: "Not found" })).toBeDefined());
  });

  it("refuses an export of a newer version, and a file that is none", async () => {
    fake.exchange.newer.add("E:\\new.jsonl");
    draw();
    await ex.readImport("E:\\new.jsonl");
    await vi.waitFor(() => expect(screen.getByText("This export was made by a newer version")).toBeDefined());
    expect(screen.getByText("It is format 2; this version reads up to format 1. Nothing was added.")).toBeDefined();
    fireEvent.click(button("Close"));
    await ex.readImport("E:\\notes.txt");
    await vi.waitFor(() => expect(screen.getByText("This is not an export of the library")).toBeDefined());
  });

  it("offers the import the start-up window chose", async () => {
    fake.exchange.headers.set("E:\\e.jsonl", header("E:\\e.jsonl"));
    fake.exchange.pending = "E:\\e.jsonl";
    ex.listen();
    await vi.waitFor(() => expect(ex.dialog.value?.kind).toBe("roots"));
  });
});

describe("how far a job is", () => {
  it("counts an import's reading, matching and saving as thirds", () => {
    expect(ex.share(exchangeOf({ kind: "import", state: "reading", hashed: 50, toHash: 100 }))).toBeCloseTo(1 / 6);
    expect(ex.share(exchangeOf({ kind: "import", state: "matching", done: 0, total: 10 }))).toBeCloseTo(1 / 3);
    expect(ex.share(exchangeOf({ kind: "import", state: "saving", done: 10, total: 10 }))).toBeCloseTo(1);
    expect(ex.canImport([{ id: 1, path: "", leftOut: true }])).toBe(false);
    expect(
      ex.canImport([
        { id: 1, path: "E:\\", leftOut: false },
        { id: 2, path: "", leftOut: true },
      ]),
    ).toBe(true);
  });
});
