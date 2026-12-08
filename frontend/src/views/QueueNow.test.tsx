// Now and Processed files on the Queue (board 95) over a fake API: a card
// per process with what it has in hand, the files processed with the Work
// picker and Only what failed, and a file opened in the viewer on its
// folder.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { controlsOf } from "../test/fakeApi";
import { laneOf, workRowOf } from "../test/fakeWork";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const ART = "C:\\Users\\me\\Pictures\\Art";
/** The Queue opened, its lanes followed. */
async function opened() {
  vi.resetModules();
  const api = vi.mocked(await import("../api"));
  const fake = controlsOf(api);
  fake.reset();
  const s = await import("../state");
  const tabs = await import("../tabs");
  s.start(tabs.start);
  (await import("../queuelines")).start();
  await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(4));
  tabs.openQueue();
  const { Queue } = await import("./Queue");
  render(<Queue />);
  await vi.waitFor(() => expect(api.watchWork).toHaveBeenCalledWith(true));
  return { api, fake, s, tabs };
}

/** The thumbnails reading two files, the description model describing one, image similarity done with one. */
const lanes = () => [
  laneOf({
    key: "thumbnail",
    doing: "thumbnail",
    perSecond: 41,
    files: [201, 202].map((file) => ({ file, name: `file${file}.jpg`, dir: 5, dirPath: ART, sentMs: 1, endMs: 0 })),
  }),
  laneOf({ key: "embedder:image", role: "embedder:image" }),
  laneOf({
    key: "qwen",
    role: "captioner:image",
    model: "qwen",
    where: "server",
    doing: "describe",
    batch: 1,
    asked: { code: "picked", path: "", count: 1, model: "" },
    files: [{ file: 203, name: "knight_03.png", dir: 5, dirPath: ART, sentMs: Date.now() - 2400, endMs: 0 }],
  }),
];

describe("Now (board 95)", () => {
  it("draws a card per process with what it has in hand, only while the Queue is shown", async () => {
    const { fake } = await opened();
    fake.sendWork(lanes());
    const now = await screen.findByRole("region", { name: "Now" });
    expect(within(now).getByText("Reading")).toBeTruthy();
    expect(within(now).getByText("2 at a time · 41 a second")).toBeTruthy();
    expect(within(now).getByText("Describing")).toBeTruthy();
    expect(within(now).getByText("1 file alone · for what you asked for")).toBeTruthy();
    expect(within(now).getByText(/^knight_03\.png, sent .* ago\.$/)).toBeTruthy();
    expect(within(now).getByText("Not in use")).toBeTruthy(); // a role with no model keeps its card
    expect(within(now).getByText("Description model")).toBeTruthy();
  });

  it("keeps each card one height: one strip of at most eight tiles, reserved with none, and one line each", async () => {
    const { fake } = await opened();
    const many = Array.from({ length: 16 }, (_, i) => ({
      file: 300 + i,
      name: `b${i}.jpg`,
      dir: 5,
      dirPath: ART,
      sentMs: 1,
      endMs: 0,
    }));
    fake.sendWork([
      ...lanes(),
      laneOf({ key: "pixai", role: "tagger:image", model: "pixai", doing: "tag", batch: 16, files: many }),
    ]);
    const now = await screen.findByRole("region", { name: "Now" });
    await within(now).findByText("Tagging");
    const strips = [...now.querySelectorAll(".queue__now-strip")];
    expect(strips).toHaveLength(4); // every card, the one with nothing in hand too
    const counts = strips.map((s) => s.querySelectorAll(".ap-tile").length);
    expect(counts).toEqual([2, 0, 1, 8]);
    for (const tile of now.querySelectorAll(".queue__now-strip .ap-tile__img"))
      expect(tile instanceof HTMLElement && tile.style.aspectRatio).toBe("1 / 1");
    for (const card of now.querySelectorAll(".ap-card")) {
      const parts = [...card.children].slice(-3).map((c) => c.className);
      expect(parts).toEqual(["queue__now-line", "queue__now-strip", "queue__mute queue__now-line"]);
    }
  });
  it("opens a picture in hand in the viewer, in a new tab on its folder", async () => {
    const { fake, tabs } = await opened();
    fake.sendWork(lanes());
    const now = await screen.findByRole("region", { name: "Now" });
    const tile = within(now).getByTitle(/^knight_03\.png, sent /);
    fireEvent.dblClick(tile);
    await vi.waitFor(() => expect(tabs.activeTab()?.kind).toBe("folder"));
    expect(tabs.activeTab()?.path).toBe(ART);
    const v = await import("../viewer");
    await vi.waitFor(() => expect(v.file()).toBe(203));
    expect(v.looking()).toBe(false); // the full viewer, over the folder's files
  });

  it("opens a picture its folder does not show alone, look only, over the folder", async () => {
    const { api, fake, s, tabs } = await opened();
    const DOWNLOADS = "C:\\Users\\me\\Downloads";
    await api.setShows(7, "image"); // file 301 is a text file: the folder's kind filter leaves it out
    fake.sendWork([
      laneOf({
        key: "thumbnail",
        doing: "thumbnail",
        files: [{ file: 301, name: "file_301.txt", dir: 7, dirPath: DOWNLOADS, sentMs: 1, endMs: 0 }],
      }),
    ]);
    const now = await screen.findByRole("region", { name: "Now" });
    fireEvent.dblClick(within(now).getByTitle("file_301.txt"));
    await vi.waitFor(() => expect(tabs.activeTab()?.path).toBe(DOWNLOADS));
    const v = await import("../viewer");
    await vi.waitFor(() => expect(v.file()).toBe(301));
    expect(s.ids.value).not.toContain(301);
    expect(v.looking()).toBe(true);
    expect(v.list.value.from).toBe("folder");
    expect(v.ids()).toEqual([301]);
  });
});

describe("Processed files (board 95)", () => {
  /** Two descriptions, one failed, and a thumbnail. */
  const rows = () => [
    workRowOf({ id: 1, file: 201, kind: "describe", role: "captioner:image", model: "qwen", endMs: 3000 }),
    workRowOf({
      id: 2,
      file: 202,
      kind: "describe",
      role: "captioner:image",
      model: "qwen",
      endMs: 4000,
      result: "failed",
      code: "cut",
    }),
    workRowOf({ id: 3, file: 203, kind: "thumbnail", tookMs: 50, endMs: 5000 }),
  ];

  it("lists All model work at first, the thumbnails apart, newest first, a failure with its reason", async () => {
    const { fake } = await opened();
    fake.sendWork(lanes(), rows());
    const done = await screen.findByRole("region", { name: "Processed files" });
    await within(done).findByText("Failed: the description ran too long and was cut off");
    const names = within(done)
      .getAllByRole("row")
      .slice(1)
      .map((r) => within(r).queryByText(/file20\d\.jpg/)?.textContent);
    expect(names).toEqual(["file202.jpg", "file201.jpg"]);
    expect(within(done).getByText("2 files since", { exact: false }).textContent).toContain("1 failed");
  });

  it("narrows to what failed, and to the thumbnails from the Work picker", async () => {
    const { fake } = await opened();
    fake.sendWork(lanes(), rows());
    const done = await screen.findByRole("region", { name: "Processed files" });
    await within(done).findByText("file201.jpg");
    fireEvent.click(within(done).getByRole("checkbox", { name: "Only what failed" }));
    await vi.waitFor(() => expect(within(done).queryByText("file201.jpg")).toBeNull());
    expect(within(done).getByText("file202.jpg")).toBeTruthy();
    fireEvent.click(within(done).getByRole("checkbox", { name: "Only what failed" }));
    fireEvent.click(within(done).getByRole("button", { name: /^Work/ }));
    fireEvent.click(await screen.findByRole("menuitemradio", { name: "Thumbnails and embedded metadata" }));
    await within(done).findByText("file203.jpg");
    expect(within(done).queryByText("file202.jpg")).toBeNull();
  });

  it("tries a failed file again from its row's menu", async () => {
    const { api, fake } = await opened();
    fake.sendWork(lanes(), rows());
    const done = await screen.findByRole("region", { name: "Processed files" });
    const row = (await within(done).findByText("file202.jpg")).closest<HTMLElement>("[role=row]");
    if (!row) throw new Error("no row");
    fireEvent.contextMenu(row);
    fireEvent.click(await screen.findByRole("menuitem", { name: "Try again" }));
    await vi.waitFor(() =>
      expect(api.retryWork).toHaveBeenCalledWith([{ file: 202, kind: "describe", model: "qwen" }]),
    );
  });

  it("picks several rows and tries only the failed ones again from the bar (board 108)", async () => {
    const { api, fake } = await opened();
    fake.sendWork(lanes(), rows());
    const done = await screen.findByRole("region", { name: "Processed files" });
    const rowOf = async (name: string): Promise<HTMLElement> => {
      const row = (await within(done).findByText(name)).closest<HTMLElement>("[role=row]");
      if (!row) throw new Error("no row");
      return row;
    };
    fireEvent.click(await rowOf("file201.jpg"));
    fireEvent.click(await rowOf("file202.jpg"), { ctrlKey: true });
    const bar = within(done).getByRole("toolbar", { name: "The processed files selected" });
    expect(within(bar).getByText("2 of 2 selected")).toBeTruthy();
    fireEvent.click(within(bar).getByRole("button", { name: "Try the 1 failed again" }));
    await vi.waitFor(() =>
      expect(api.retryWork).toHaveBeenCalledWith([{ file: 202, kind: "describe", model: "qwen" }]),
    );
  });

  it("greys Try again while nothing picked failed, saying why", async () => {
    const { fake } = await opened();
    const ok = (i: number) =>
      workRowOf({
        id: 10 + i,
        file: 210 + i,
        name: `ok${i}.jpg`,
        kind: "describe",
        role: "captioner:image",
        model: "qwen",
      });
    fake.sendWork(lanes(), [ok(0), ok(1)]);
    const done = await screen.findByRole("region", { name: "Processed files" });
    const first = (await within(done).findByText("ok0.jpg")).closest<HTMLElement>("[role=row]");
    const second = within(done).getByText("ok1.jpg").closest<HTMLElement>("[role=row]");
    if (!first || !second) throw new Error("no row");
    fireEvent.click(first);
    fireEvent.click(second, { shiftKey: true });
    const button = within(done).getByRole("button", { name: "Try again" });
    expect(button.getAttribute("aria-disabled")).toBe("true");
    expect(button.getAttribute("title")).toBe("Nothing picked failed");
  });
});
