// The File log tab as it is drawn (board 62), over a fake API: opened from
// Settings and from a step of History; the rows with their bars and their
// results in words; the chosen entry with its links; the summary's Show;
// the filters and Clear; the keys; nothing matching.

import { act, fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { FileLogEntry } from "../api";
import { startedApp } from "../test/app";
import { rejection } from "../test/fakeApi";
import { fileLogEntryOf } from "../test/fakeFileWork";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

const today = new Date().setHours(0, 0, 0, 0);
const at = (minute: number): number => today + minute * 60_000;
const yesterday = new Date(new Date(today).setDate(new Date(today).getDate() - 1)).getTime();

/** Today's changes, newest first: a trash of three, an unfinished copy still running, a failed copy of step 9, a rename, a stopped copy. */
const ENTRIES: FileLogEntry[] = [
  fileLogEntryOf({
    seq: 50,
    startMs: at(50),
    op: "trash",
    from: "",
    to: "",
    paths: ["D:\\Refs\\a.jpg", "D:\\Refs\\b.jpg", "D:\\Refs\\c.jpg"],
    by: "ui.delete",
    job: "",
    tookMs: 41,
  }),
  fileLogEntryOf({ seq: 40, startMs: at(40), result: "unfinished", running: true, tookMs: -1 }),
  fileLogEntryOf({ seq: 30, startMs: at(30), result: "failed", err: "in_use", step: 9, size: 88_290_918 }),
  fileLogEntryOf({
    seq: 20,
    startMs: at(20),
    op: "rename",
    from: "D:\\Refs\\coat ref.jpg",
    to: "D:\\Refs\\coat_folds.jpg",
    by: "ui.rename",
    job: "",
    tookMs: 3,
  }),
  fileLogEntryOf({ seq: 10, startMs: at(10), result: "stopped", err: "cancelled", step: 9, tookMs: 4100 }),
];

/** The app started with the log's entries, the tab and History drawn, the tab open. */
async function opened(entries = ENTRIES, step = 0) {
  const app = await startedApp();
  app.fake.fileWork.entries = entries;
  const tabs = await import("../tabs");
  tabs.start(app.boot.info.value);
  const { FileLog } = await import("./FileLog");
  const { History } = await import("./History");
  render(
    <>
      <FileLog />
      <History />
    </>,
  );
  act(() => tabs.openFileLog(step));
  const table = await screen.findByRole("grid", { name: "The entries of the file log" }).catch(() => null);
  return { ...app, tabs, table };
}

/** The rows of the table, header aside. */
const rowsOf = (table: HTMLElement): HTMLElement[] =>
  within(table)
    .getAllByRole("row")
    .filter((r) => !r.classList.contains("is-header"));

describe("the table", () => {
  it("lists today's changes newest first, with bars and results in words", async () => {
    const { table } = await opened();
    if (!table) throw new Error("no table");
    const rows = rowsOf(table);
    expect(rows).toHaveLength(5);
    const texts = rows.map((r) =>
      within(r)
        .getAllByRole("gridcell")
        .map((c) => c.textContent),
    );
    expect(texts[0]?.slice(1)).toEqual([
      "To the recycle bin",
      "D:\\Refs\\a.jpg and 2 more",
      "You: delete",
      "Done",
      "41 ms",
    ]);
    expect(texts[1]?.[4]).toBe("Unfinished: still running");
    expect(texts[2]?.[4]).toBe("Failed: open in another program");
    expect(texts[3]?.[2]).toBe("D:\\Refs\\coat ref.jpg to coat_folds.jpg");
    expect(texts[4]?.slice(4)).toEqual(["Stopped by you", "4.1 s"]);
    expect(rows.map((r) => r.className.match(/ap-lrow--(\w+)/)?.[1] ?? "")).toEqual(["", "warn", "danger", "", "warn"]);
    const heads = within(table).getAllByRole("columnheader");
    expect(heads.map((h) => h.textContent)).toEqual(["Time", "What was done", "File", "By", "Result", "Took"]);
    expect(heads[5]?.className).toContain("is-end");
    expect(within(rows[0] ?? table).getAllByRole("gridcell")[5]?.className).toContain("is-end");
    expect(screen.getByText("5 entries, all there are.")).toBeDefined();
  });

  it("says the day's counts, and Show narrows to a result", async () => {
    const { api } = await opened();
    expect(screen.getByText("2 done")).toBeDefined();
    expect(screen.getByText("1 failed")).toBeDefined();
    fireEvent.click(
      within(screen.getByText("1 failed").parentElement as HTMLElement).getByRole("button", { name: "Show" }),
    );
    await vi.waitFor(() =>
      expect(api.fileLogEntries).toHaveBeenLastCalledWith(expect.objectContaining({ result: ["failed"] })),
    );
    await vi.waitFor(() => expect(screen.getByRole("button", { name: /Result.*Failed/ })).toBeDefined());
  });

  it("moves the choice with Up and Down, and Escape closes the tab", async () => {
    const { tabs } = await opened();
    const fv = await import("../filelogview");
    expect(fv.chosen.value).toBe(50);
    fireEvent.keyDown(window, { key: "ArrowDown" });
    fireEvent.keyDown(window, { key: "ArrowDown" });
    expect(fv.chosen.value).toBe(30);
    fireEvent.keyDown(window, { key: "ArrowUp" });
    expect(fv.chosen.value).toBe(40);
    fireEvent.keyDown(window, { key: "Escape" });
    expect(tabs.fileLogShown()).toBe(false);
  });
});

describe("the chosen entry", () => {
  it("says every field, the code in brackets, and leads to its step, its file and its action's entries", async () => {
    const { api, tabs, table } = await opened();
    if (!table) throw new Error("no table");
    fireEvent.click(within(rowsOf(table)[2] as HTMLElement).getAllByRole("gridcell")[0] as HTMLElement);
    const panel = within(screen.getByRole("complementary", { name: "The chosen entry" }));
    expect(panel.getByText("It failed: open in another program.")).toBeDefined();
    expect(panel.getByText("Failed: open in another program (in_use)")).toBeDefined();
    expect(panel.getByText("E:\\Downloads\\armor_031.psd")).toBeDefined();
    expect(panel.getByText("Step 9")).toBeDefined();
    expect(panel.getByText("seq 30")).toBeDefined();
    fireEvent.click(panel.getByRole("button", { name: "Show the file in Explorer" }));
    expect(api.revealFileLogEntry).toHaveBeenCalledWith(30);
    fireEvent.click(panel.getByRole("button", { name: "Show only this action's entries" }));
    await vi.waitFor(() => expect(rowsOf(table)).toHaveLength(2));
    expect(screen.getByText("Only the entries of one step: Step 9")).toBeDefined();
    fireEvent.click(panel.getByRole("button", { name: "Show its step in History" }));
    expect(tabs.historyShown()).toBe(true);
    const undo = await import("../undo");
    expect(undo.chosen.value).toBe(9);
  });

  it("has no step links for an entry without an undo step", async () => {
    await opened();
    const panel = within(screen.getByRole("complementary", { name: "The chosen entry" }));
    expect(panel.getByText("To the recycle bin", { selector: ".ap-heading *" })).toBeDefined();
    expect(panel.queryByRole("button", { name: "Show its step in History" })).toBeNull();
    expect(panel.queryByRole("button", { name: "Show only this action's entries" })).toBeNull();
    expect(panel.getByRole("button", { name: "Show the file in Explorer" })).toBeDefined();
  });
});

describe("the ways in and the filters", () => {
  it("opens narrowed to a step from History's menu, over all the log keeps", async () => {
    const { api } = await opened(ENTRIES, 9);
    await vi.waitFor(() =>
      expect(api.fileLogEntries).toHaveBeenLastCalledWith(expect.objectContaining({ step: 9, from: 0, to: 0 })),
    );
    expect(screen.getByRole("button", { name: /Day.*All the log keeps/ })).toBeDefined();
  });

  it("says when nothing matches, and Clear the filters brings the entries back", async () => {
    await opened();
    const fv = await import("../filelogview");
    await fv.setFilter("by", "app.start");
    await screen.findByText("Nothing on this day matches");
    expect(screen.getByText("Nothing changed, or the filters hide all 5 entries.")).toBeDefined();
    fireEvent.click(screen.getAllByRole("button", { name: "Clear the filters" }).at(-1) as HTMLElement);
    await screen.findByRole("grid", { name: "The entries of the file log" });
  });

  it("says the app changed nothing on a day without entries", async () => {
    await opened([]);
    await screen.findByText("The app changed none of your files then.");
  });
});

describe("History's menu of a step", () => {
  it("opens the file log narrowed to the step", async () => {
    const { api, fake, tabs } = await opened();
    fake.made({ action: "tags.add", args: { tag: "rim light" }, files: 5 });
    const undo = await import("../undo");
    await undo.load();
    const id = undo.history.value?.steps[0]?.id ?? -1;
    act(() => tabs.openHistory());
    const table = await screen.findByRole("grid", { name: "Steps" });
    const row = within(table).getAllByRole("row").at(-1) as HTMLElement;
    fireEvent.contextMenu(row, { clientX: 10, clientY: 10 });
    fireEvent.click(await screen.findByRole("menuitem", { name: "Show in the file log" }));
    expect(tabs.fileLogShown()).toBe(true);
    await vi.waitFor(() => expect(api.fileLogEntries).toHaveBeenLastCalledWith(expect.objectContaining({ step: id })));
    expect(await screen.findByText('Only the entries of one step: Added "rim light" to 5 files')).toBeDefined();
  });
});

describe("the day", () => {
  it("steps back a day and forward again, never past today", async () => {
    const { api } = await opened();
    const after = screen.getByRole("button", { name: "The day after" });
    expect(after.hasAttribute("disabled")).toBe(true);
    fireEvent.click(screen.getByRole("button", { name: "The day before" }));
    await vi.waitFor(() => expect(api.fileLogSummary).toHaveBeenLastCalledWith(yesterday, yesterday));
    await screen.findByText("Nothing on this day matches");
    fireEvent.click(screen.getByRole("button", { name: "The day after" }));
    await screen.findByRole("grid", { name: "The entries of the file log" });
  });

  it("offers ranges in its menu, and its arrows then step the whole range", async () => {
    await opened();
    fireEvent.click(screen.getByRole("button", { name: /^Day/ }));
    fireEvent.click(await screen.findByRole("menuitem", { name: "The last 7 days" }));
    await screen.findByText("On these days, by what was done");
    expect(screen.getByRole("button", { name: "The days before" })).toBeDefined();
  });
});

describe("a read of the log that failed", () => {
  it("shows in the tab with Try again, which reads again (board 75)", async () => {
    const app = await startedApp();
    vi.mocked(app.api.fileLogEntries).mockRejectedValueOnce(rejection("internal", ""));
    const tabs = await import("../tabs");
    tabs.start(app.boot.info.value);
    const { FileLog } = await import("./FileLog");
    render(<FileLog />);
    act(() => tabs.openFileLog(0));
    expect((await screen.findByRole("alert")).textContent).toContain("The file log could not be read.");
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    await vi.waitFor(() => expect(screen.queryByRole("alert")).toBeNull());
  });
});

/** Changes seen outside the app (board 155), newest first: a move known by its content, a file gone, a file grown, beside the app's rename. */
const OUTSIDE: FileLogEntry[] = [
  fileLogEntryOf({
    seq: 90,
    kind: "outside",
    startMs: at(90),
    op: "outside.moved",
    from: "D:\\Refs\\Downloads\\helm_08.jpg",
    to: "D:\\Refs\\Armor\\Helms\\helm_08.jpg",
    by: "outside",
    job: "",
    seen: "content",
    counts: { tags: 4, notes: 1, sources: 1 },
    tookMs: -1,
  }),
  fileLogEntryOf({
    seq: 80,
    kind: "outside",
    startMs: at(80),
    op: "outside.gone",
    from: "",
    to: "",
    path: "D:\\Refs\\Armor\\old\\plate_03.jpg",
    by: "outside",
    job: "",
    seen: "watch",
    tookMs: -1,
  }),
  fileLogEntryOf({
    seq: 70,
    kind: "outside",
    startMs: at(70),
    op: "outside.changed",
    from: "",
    to: "",
    path: "D:\\Refs\\Armor\\plate_sketch.psd",
    size: 2048,
    was: 1024,
    by: "outside",
    job: "",
    seen: "start",
    tookMs: -1,
  }),
  ...ENTRIES.slice(3, 4),
];

describe("the changes made outside the app (board 155)", () => {
  it("are left out of Every change; the summary's Show picks them, with their words", async () => {
    const { api, table } = await opened(OUTSIDE);
    if (!table) throw new Error("no table");
    expect(rowsOf(table)).toHaveLength(1);
    expect(screen.getByText("3 changes seen outside the app")).toBeDefined();
    fireEvent.click(
      within(screen.getByText("3 changes seen outside the app").parentElement as HTMLElement).getByRole("button", {
        name: "Show",
      }),
    );
    await vi.waitFor(() =>
      expect(api.fileLogEntries).toHaveBeenLastCalledWith(expect.objectContaining({ kind: "outside", op: null })),
    );
    await vi.waitFor(() => expect(rowsOf(table)).toHaveLength(3));
    const cells = (i: number): string[] =>
      within(rowsOf(table)[i] as HTMLElement)
        .getAllByRole("gridcell")
        .map((c) => c.textContent ?? "");
    expect(cells(0).slice(1, 6)).toEqual([
      "Moved outside the app",
      "D:\\Refs\\Downloads\\helm_08.jpg to D:\\Refs\\Armor\\Helms",
      "Outside the app",
      "Known by its content; tags kept",
      "",
    ]);
    expect(cells(1)[4]).toBe("Marked missing");
    expect(cells(2)[2]).toBe("D:\\Refs\\Armor\\plate_sketch.psd, 1 kB to 2 kB");
    expect(cells(2)[4]).toBe("Seen at start-up; read again");
    expect(screen.getByRole("button", { name: /What.*Every change outside the app/ })).toBeDefined();
  });

  it("show the chosen one's panel: a move with what its row kept, a file gone leading to Missing files", async () => {
    const { api, table } = await opened(OUTSIDE);
    if (!table) throw new Error("no table");
    const fv = await import("../filelogview");
    await act(() => fv.setFilter("what", "outside"));
    await vi.waitFor(() => expect(rowsOf(table)).toHaveLength(3));
    const panel = within(screen.getByRole("complementary", { name: "The chosen entry" }));
    expect(panel.getByText(/Another program moved this file/)).toBeDefined();
    expect(panel.getByText("Outside the app: another program")).toBeDefined();
    expect(panel.getByText("Its content matched the file gone from Downloads")).toBeDefined();
    expect(panel.getByText("4 tags, a note, 1 source")).toBeDefined();
    fireEvent.click(panel.getByRole("button", { name: "Show in the browser" }));
    await vi.waitFor(() => expect(api.fileLogEntryFile).toHaveBeenCalledWith(90));
    fireEvent.click(within(rowsOf(table)[1] as HTMLElement).getAllByRole("gridcell")[0] as HTMLElement);
    expect(panel.getByRole("button", { name: "Show in Missing files" })).toBeDefined();
    fireEvent.click(panel.getByRole("button", { name: "Show the folder in Explorer" }));
    expect(api.revealFileLogEntry).toHaveBeenCalledWith(80);
  });
});

describe("Choose days in Czech", () => {
  it("shows the days its fields start with, and says when one cannot be read", async () => {
    const { api } = await opened();
    const { setLanguage, t } = await import("../i18n");
    act(() => setLanguage("cs"));
    const choose = async (): Promise<HTMLElement> => {
      fireEvent.click(screen.getByRole("button", { name: new RegExp(`^${t("filelog.day")}`) }));
      fireEvent.click(await screen.findByRole("menuitem", { name: t("filelog.day.choose") }));
      return screen.findByRole("dialog", { name: t("filelog.choose.title") });
    };
    let dialog = await choose();
    api.fileLogEntries.mockClear();
    fireEvent.click(within(dialog).getByRole("button", { name: t("filelog.choose.show") }));
    await vi.waitFor(() => expect(api.fileLogEntries).toHaveBeenCalled());
    expect(api.fileLogEntries.mock.calls[0]?.[0].from).toBe(today);
    dialog = await choose();
    api.fileLogEntries.mockClear();
    fireEvent.input(within(dialog).getByRole("textbox", { name: t("filelog.choose.from") }), {
      target: { value: "5. nic 2026" },
    });
    fireEvent.click(within(dialog).getByRole("button", { name: t("filelog.choose.show") }));
    expect(within(dialog).getByText(/^Zadejte den, například /)).toBeDefined();
    expect(api.fileLogEntries).not.toHaveBeenCalled();
  });
});
