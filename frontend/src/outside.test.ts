// Search with an image from outside the library (board 72) over a fake
// API: a paste, a drop and a chosen file open find similar's tab with the
// image as its header; it is read, then searched; a file the library has
// alone is a plain Find similar; what is refused says why; the image goes
// with its tab; and Ctrl+V pastes the app's own items first.

import { describe, expect, it, vi } from "vitest";
import { dupRow } from "./test/fakeDuplicates";
import { rejection } from "./test/fakeApi";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

/** The app started with the tabs and Pictures (folder 4) open, the modules of the search with an image listening. */
async function started() {
  vi.resetModules();
  const api = vi.mocked(await import("./api"));
  const { controlsOf } = await import("./test/fakeApi");
  const fake = controlsOf(api);
  fake.reset();
  fake.outside.found = () => ({
    files: [dupRow(901, "a.png"), dupRow(902, "b.png")],
    similarity: [0.9, 0.8],
    inScope: 10,
    read: 10,
  });
  const s = await import("./state");
  const tabs = await import("./tabs");
  const similar = await import("./similar");
  const outside = await import("./outside");
  const notice = await import("./notice");
  const act = await import("./actions");
  const clip = await import("./clipboard");
  s.start(tabs.start);
  outside.listen();
  await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(4));
  await vi.waitFor(() => expect(outside.blocked.value).toBe(""));
  const problem = await import("./problem");
  return { api, fake, s, tabs, similar, outside, notice, act, clip, problem };
}

/** The search of the tab shown. */
function shown(app: Awaited<ReturnType<typeof started>>) {
  const tab = app.tabs.similarShown();
  return tab === undefined ? undefined : app.similar.searchOf(tab);
}

describe("a pasted image", () => {
  it("opens its tab, is read, then searched, and goes with the tab", async () => {
    const app = await started();
    app.fake.outside.clipboard = {};
    await app.outside.paste();
    await vi.waitFor(() => expect(shown(app)?.found?.files.length).toBe(2));
    const search = shown(app);
    expect(search?.outside?.read).toBe(true);
    expect(search?.outside?.width).toBe(1280);
    expect(search?.dir).toBe(4);
    expect(app.api.findSimilarOutside).toHaveBeenLastCalledWith({ id: 1, scope: "library", dir: 4 });
    app.tabs.close(app.tabs.active.value);
    await vi.waitFor(() => expect(app.fake.outside.forgotten).toEqual([1]));
  });

  it("looks in another scope without reading the image again", async () => {
    const app = await started();
    app.fake.outside.clipboard = {};
    await app.outside.paste();
    await vi.waitFor(() => expect(shown(app)?.found).not.toBeNull());
    await app.similar.setScope(app.tabs.active.value, "below");
    expect(app.api.readOutside).toHaveBeenCalledTimes(1);
    expect(app.api.findSimilarOutside).toHaveBeenLastCalledWith({ id: 1, scope: "below", dir: 4 });
  });

  it("does nothing when the clipboard holds no picture", async () => {
    const app = await started();
    await app.outside.paste();
    expect(app.tabs.similarShown()).toBeUndefined();
    expect(app.notice.notice.value).toBeNull();
    expect(app.problem.problem.value).toBeNull();
  });

  it("says in a toast that the model is needed", async () => {
    const app = await started();
    app.fake.outside.clipboard = {};
    app.fake.outside.blocked = "no_embedder";
    await app.outside.paste();
    expect(app.notice.notice.value).toEqual({ kind: "imageSearch", refusal: "noModel" });
    expect(app.tabs.similarShown()).toBeUndefined();
  });

  it("says the graphics card's reason, as Find similar does, without a supported card", async () => {
    const app = await started();
    const models = await import("./models");
    const st = await app.api.models();
    models.state.value = { ...st, features: { ...st.features, on: false, reason: "no_nvidia" } };
    app.fake.outside.clipboard = {};
    app.fake.outside.blocked = "no_embedder";
    await app.outside.paste();
    expect(app.outside.block()).toBe("noCard");
    expect(app.notice.notice.value).toEqual({ kind: "imageSearch", refusal: "noCard" });
  });

  it("shows why it could not be read in place of the files", async () => {
    const app = await started();
    app.fake.outside.clipboard = {};
    app.fake.outside.readFails = rejection("invalid", "cannot_read");
    await app.outside.paste();
    await vi.waitFor(() => expect(shown(app)?.failed).toBe("cannot_read"));
    expect(app.problem.problem.value).toBeNull();
  });
});

describe("a drop on the search field", () => {
  it("opens the tab of the image dropped", async () => {
    const app = await started();
    app.fake.outsideDropped({ name: "sketch.png", from: "D:\\Downloads" });
    await vi.waitFor(() => expect(shown(app)?.found?.files.length).toBe(2));
    expect(shown(app)?.outside?.name).toBe("sketch.png");
  });

  it("is a plain find similar when the library has every file", async () => {
    const app = await started();
    app.fake.outsideDropped({ name: "file_101.png", outside: 0, files: [101] });
    await vi.waitFor(() =>
      expect(app.api.findSimilar).toHaveBeenCalledWith({ files: [101], scope: "library", dir: 4 }),
    );
    expect(shown(app)?.outside).toBeUndefined();
    expect(app.fake.outside.forgotten).toEqual([1]);
  });

  it("says when a file is not an image, and opens nothing", async () => {
    const app = await started();
    app.fake.outsideDropped({}, "not_image");
    expect(app.notice.notice.value).toEqual({ kind: "imageSearch", refusal: "notImage" });
    expect(app.tabs.similarShown()).toBeUndefined();
  });

  it("says a picture from outside the library of a format not approved is not searched with, and opens nothing", async () => {
    const app = await started();
    app.fake.outsideDropped({}, "not_searched");
    expect(app.notice.notice.value).toEqual({ kind: "imageSearch", refusal: "notSearched" });
    expect(app.tabs.similarShown()).toBeUndefined();
  });
});

describe("Ctrl+V", () => {
  it("pastes the files on the clipboard first, and a picture only when it holds none", async () => {
    const app = await started();
    app.fake.outside.clipboard = {};
    await app.clip.copy({ files: [101], dirs: [], from: 4 });
    app.act.run("paste");
    await vi.waitFor(() => expect(app.api.pasteFiles).toHaveBeenCalledTimes(1));
    expect(app.api.pasteImage).not.toHaveBeenCalled();
    app.clip.held.value = null;
    app.fake.clipboard.files = 0;
    app.act.run("paste");
    await vi.waitFor(() => expect(app.api.pasteImage).toHaveBeenCalledTimes(1));
  });
});

describe("saving", () => {
  it("names a pasted image by when it was pasted and says where it went", async () => {
    const app = await started();
    app.fake.outside.saved = {
      path: "D:\\Inbox\\pasted 2026-12-02 1402.png",
      name: "pasted 2026-12-02 1402.png",
      folder: "D:\\Inbox",
      dir: 0,
      file: 0,
    };
    const img = {
      ...(await import("./test/fakeOutside")).outsideImage(7),
      atMs: new Date(2026, 11, 2, 14, 2).getTime(),
    };
    await app.outside.save(img);
    expect(app.api.saveOutside).toHaveBeenCalledWith(7, "Save the image to a folder", "pasted 2026-12-02 1402");
    expect(app.notice.notice.value).toEqual({
      kind: "imageSaved",
      name: "pasted 2026-12-02 1402.png",
      folder: "D:\\Inbox",
      dir: 0,
    });
  });

  it("says nothing when the dialog was cancelled", async () => {
    const app = await started();
    const img = (await import("./test/fakeOutside")).outsideImage(7);
    await app.outside.save(img);
    expect(app.notice.notice.value).toBeNull();
  });
});
