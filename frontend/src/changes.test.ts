// What the UI does with the events that say what changed (ADR 0019):
// thumbs.ready, tags.changed and a gap in the revisions. The open folder is
// Art, files 260 down to 201.

import { describe, expect, it, vi } from "vitest";
import { gapCheck } from "./revs";
import { freshApi } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

/** Art open, with the app listening to the changes. */
async function started(before: (fake: Awaited<ReturnType<typeof freshApi>>["fake"]) => void = () => undefined) {
  const { api, fake } = await freshApi();
  before(fake);
  const s = await import("./state");
  const rows = await import("./rows");
  const app = await import("./app");
  const picture = await import("./picture");
  const tagging = await import("./tagging");
  const v = await import("./viewer");
  app.listenToChanges();
  tagging.start();
  await s.openDir(5);
  rows.need([260, 259, 258]);
  await vi.waitFor(() => expect(rows.row(258)).toBeDefined());
  const filtering = await import("./filtering");
  return { api, fake, s, picture, tagging, v, rows, filtering };
}

describe("the revisions of an event", () => {
  it("find a gap past the next revision, per event name", () => {
    const gap = gapCheck();
    expect(gap("thumbs.ready", 4)).toBe(false); // the first sets where it starts
    expect(gap("thumbs.ready", 5)).toBe(false);
    expect(gap("tags.changed", 1)).toBe(false);
    expect(gap("thumbs.ready", 7)).toBe(true);
    expect(gap("thumbs.ready", 8)).toBe(false);
  });

  it("take a late or repeated event for no gap", () => {
    const gap = gapCheck();
    gap("files.changed", 3);
    expect(gap("files.changed", 3)).toBe(false);
    expect(gap("files.changed", 2)).toBe(false);
    expect(gap("files.changed", 4)).toBe(false);
  });
});

describe("thumbs.ready", () => {
  it("loads again only the pictures of those files that had failed", async () => {
    const { fake, picture } = await started();
    picture.pictureFailed("/thumb/260?v=a");
    picture.pictureFailed("/thumb/259?v=a");
    picture.pictureFailed("/file/258");
    fake.thumbsReady([260, 258]);
    expect([...picture.failedPictures.value]).toEqual(["/thumb/259?v=a", "/file/258"]);
  });

  it("draws nothing again when none of them had failed", async () => {
    const { fake, picture } = await started();
    picture.pictureFailed("/thumb/259?v=a");
    const before = picture.failedPictures.value;
    fake.thumbsReady([260]);
    expect(picture.failedPictures.value).toBe(before);
  });

  it("reads the row of a file marked as failed for good, and no other", async () => {
    const { api, fake, rows } = await started((f) => f.thumbFailed.set(259, "decode_failed"));
    await vi.waitFor(() => expect(rows.row(259)?.thumbFailed).toBe("decode_failed"));
    fake.thumbFailed.delete(259);
    api.rows.mockClear();
    fake.thumbsReady([259, 260]);
    await vi.waitFor(() => expect(rows.row(259)?.thumbFailed).toBe(""));
    expect(api.rows).toHaveBeenCalledWith([259]);
  });

  it("reads the row of a GIF or WebP listed before it was read: it may now be animated (board 150)", async () => {
    const { api, fake, rows } = await started((f) => f.fileNames.set(259, "loop.gif"));
    await vi.waitFor(() => expect(rows.row(259)?.name).toBe("loop.gif"));
    expect(rows.row(259)?.animMs).toBe(0);
    fake.animated.set(259, 700);
    api.rows.mockClear();
    fake.thumbsReady([259, 260]);
    await vi.waitFor(() => expect(rows.row(259)?.animMs).toBe(700));
    expect(api.rows).toHaveBeenCalledWith([259]);
  });

  it("forgets every failure when too many were stored to name", async () => {
    const { fake, picture } = await started();
    picture.pictureFailed("/thumb/259?v=a");
    fake.thumbsReady([], true);
    expect(picture.failedPictures.value.size).toBe(0);
  });
});

describe("tags.changed", () => {
  it("reads the rows and the counts in the sidebar again; the vocabulary's uses follow counts.changed", async () => {
    const { api, fake, tagging, rows } = await started();
    const red = await api.addNewTag([260, 259], "red"); // as another part of the app would
    api.tags.mockClear();
    fake.tagsChanged([260, 259]);
    await vi.waitFor(() => expect(rows.row(260)?.tags).toEqual([red.id]));
    expect(api.tags).not.toHaveBeenCalled();
    fake.countsChanged({ tagUses: true });
    await vi.waitFor(() => expect(tagging.vocabulary.value.find((t) => t.id === red.id)?.count).toBe(2));
    await vi.waitFor(() =>
      expect(tagging.inView.value).toEqual([{ tag: red.id, kind: "general", count: 2, suggested: 0 }]),
    );
  });

  it("reads the viewer's tags again when its file is one of them", async () => {
    const { api, fake, v } = await started();
    v.open(260);
    await vi.waitFor(() => expect(v.fileTags.value?.tags).toEqual([]));
    const red = await api.addNewTag([260], "red");
    fake.tagsChanged([259]);
    await new Promise((r) => setTimeout(r, 10));
    expect(v.fileTags.value?.tags).toEqual([]);
    fake.tagsChanged([260]);
    await vi.waitFor(() => expect(v.fileTags.value?.tags.map((t) => t.tag)).toEqual([red.id]));
  });

  it("lists a folder filtered by a tag again, as files may have left it", async () => {
    const { api, fake, s, filtering } = await started();
    const red = await api.addNewTag([260, 259], "red");
    filtering.toggleTagFilter(red.id);
    await vi.waitFor(() => expect(s.ids.value).toEqual([260, 259]));
    await api.takeOffTag([259], red.id);
    fake.tagsChanged([259]);
    await vi.waitFor(() => expect(s.ids.value).toEqual([260]));
  });
});

describe("a missed event", () => {
  it("reads the open folder, its rows and the failures again", async () => {
    const { api, fake, s, picture } = await started();
    picture.pictureFailed("/thumb/259?v=a");
    fake.addFile(5, 270);
    api.rows.mockClear();
    fake.missedEvent();
    await vi.waitFor(() => expect(s.ids.value).toContain(270));
    expect(picture.failedPictures.value.size).toBe(0);
    expect(api.missingCount).toHaveBeenCalled();
  });
});

describe("a missed lookalikes.changed or sources.changed", () => {
  it("counts the look-alike groups again, and reads the Batches tab again while it is shown", async () => {
    const { api, fake } = await started();
    const tabs = await import("./tabs");
    tabs.openBatches();
    await vi.waitFor(() => expect(api.batchList).toHaveBeenCalled());
    api.batchList.mockClear();
    api.lookalikeGroups.mockClear();
    fake.missedEvent();
    await vi.waitFor(() => expect(api.batchList).toHaveBeenCalled());
    expect(api.lookalikeGroups).toHaveBeenCalled();
  });
});

describe("counts.changed (ADR 0051)", () => {
  it("reads Tags in this view again when a held view moved, and the vocabulary when the uses did", async () => {
    const { api, fake } = await started();
    await vi.waitFor(() => expect(api.tagsInView).toHaveBeenCalled());
    api.tagsInView.mockClear();
    api.tags.mockClear();
    fake.countsChanged({ inView: true });
    await vi.waitFor(() => expect(api.tagsInView).toHaveBeenCalledTimes(1));
    expect(api.tags).not.toHaveBeenCalled();
    fake.countsChanged({ tagUses: true });
    await vi.waitFor(() => expect(api.tags).toHaveBeenCalledTimes(1));
  });

  it("does not read the tag manager on tags.changed of files, nor while it is not shown", async () => {
    const { api, fake } = await started();
    api.managedTags.mockClear();
    fake.tagsChanged([260]);
    fake.countsChanged({ suggested: true });
    await new Promise((r) => setTimeout(r, 10));
    expect(api.managedTags).not.toHaveBeenCalled();
  });
});
