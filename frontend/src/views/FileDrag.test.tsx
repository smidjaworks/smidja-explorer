// Files dragged in from Explorer onto the search field and its button
// (board 72). Go takes the drag for the web view, which composition hosting
// leaves without a drop target (ADR 0022), and sends its steps; the page
// turns each into the drag events it would have had. Here the steps come
// from the fake API, and the browser's drag events, which happy-dom lacks,
// are given as Chromium makes them (test/pointerdrag.ts).

import { render } from "@testing-library/preact";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { FileDragStep } from "../api";
import { startedApp } from "../test/app";
import { ChromeDataTransfer, ChromeDragEvent } from "../test/pointerdrag";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

beforeEach(() => {
  vi.stubGlobal("DataTransfer", ChromeDataTransfer);
  vi.stubGlobal("DragEvent", ChromeDragEvent);
  vi.stubGlobal("devicePixelRatio", 2);
});

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

/** A step of a drag as Go sends it, the pointer at (x, y) in the window's pixels. */
const at = (phase: string, x: number, y: number, more: Partial<FileDragStep> = {}): FileDragStep => ({
  phase,
  paths: [],
  types: [],
  files: [],
  x,
  y,
  shift: false,
  ctrl: false,
  ...more,
});

/** The app with the search field and its button drawn, the drags listened to; the element under the pointer is `under`. */
async function started(blocked = "") {
  const app = await startedApp();
  app.fake.outside.blocked = blocked;
  const outside = await import("../outside");
  outside.listen();
  await vi.waitFor(() => expect(outside.blocked.value).toBe(blocked));
  const filedrag = await import("../filedrag");
  filedrag.listen();
  const drag = await import("../dragging");
  const { SearchField } = await import("./SearchField");
  const { ImageSearchButton } = await import("./ImageSearch");
  render(
    <>
      <SearchField />
      <ImageSearchButton />
    </>,
  );
  const pointAt = vi.spyOn(document, "elementFromPoint");
  return { ...app, drag, filedrag, pointAt };
}

describe("an image dragged from Explorer onto the search field", () => {
  it("says it would search with it, and on the drop hands the place to Wails", async () => {
    const app = await started();
    const field = document.querySelector(".search-field input");
    if (!field) throw new Error("no search field");
    app.pointAt.mockReturnValue(field);
    app.fake.drag(at("enter", 300, 80, { paths: ["C:\\pics\\knight.png"], types: ["image/png"] }));
    expect(app.pointAt).toHaveBeenLastCalledWith(150, 40); // the window's pixels over the device pixel ratio
    expect(app.drag.hint.value?.search).toBe("image");
    expect(app.api.fileDragTaken).toHaveBeenLastCalledWith(true);
    app.fake.drag(at("drop", 300, 80, { paths: ["C:\\pics\\knight.png"] }));
    expect(app.drag.hint.value).toBeNull();
    expect(app.api.dropFilesAt).toHaveBeenCalledWith(["C:\\pics\\knight.png"], 150, 40);
  });

  it("says a file that is not an image is not searched with", async () => {
    const app = await started();
    const field = document.querySelector(".search-field input");
    if (!field) throw new Error("no search field");
    app.pointAt.mockReturnValue(field);
    app.fake.drag(at("enter", 300, 80, { paths: ["C:\\docs\\a.pdf"], types: ["application/pdf"] }));
    expect(app.drag.hint.value?.search).toBe("notImage");
  });

  it("says an image outside the library of a format not approved is not searched with", async () => {
    const app = await started();
    const field = document.querySelector(".search-field input");
    if (!field) throw new Error("no search field");
    app.pointAt.mockReturnValue(field);
    app.fake.drag(at("enter", 300, 80, { paths: ["C:\\pics\\scan.bmp"], types: ["image/bmp"], unsearched: true }));
    expect(app.drag.hint.value?.search).toBe("notSearched");
    app.fake.drag(at("leave", 0, 0));
    app.fake.drag(at("enter", 300, 80, { paths: ["C:\\pics\\knight.png"], types: ["image/png"] }));
    expect(app.drag.hint.value?.search).toBe("image");
  });

  it("forgets the drag when the files leave the window", async () => {
    const app = await started();
    const field = document.querySelector(".search-field input");
    if (!field) throw new Error("no search field");
    app.pointAt.mockReturnValue(field);
    app.fake.drag(at("enter", 300, 80, { paths: ["C:\\pics\\knight.png"], types: ["image/png"] }));
    app.fake.drag(at("leave", 0, 0));
    expect(app.drag.hint.value).toBeNull();
    expect(app.api.endFileDrag).toHaveBeenCalled();
    expect(app.api.fileDragTaken).toHaveBeenLastCalledWith(false);
  });
});

describe("an image dragged onto the button after the search field", () => {
  it("says the model is missing while the button is disabled, and the drop is still taken to say why", async () => {
    const app = await started("no_embedder");
    const button = document.querySelector("button[aria-disabled=true]");
    if (!button) throw new Error("the button is not disabled");
    app.pointAt.mockReturnValue(button);
    app.fake.drag(at("enter", 900, 80, { paths: ["C:\\pics\\knight.png"], types: ["image/png"] }));
    expect(app.drag.hint.value?.search).toBe("noModel");
    expect(app.api.fileDragTaken).toHaveBeenLastCalledWith(true);
  });
});

describe("files dragged where nothing takes them", () => {
  it("leave the pointer showing no drop", async () => {
    const app = await started();
    app.pointAt.mockReturnValue(document.body);
    app.fake.drag(at("enter", 10, 10, { paths: ["C:\\pics\\knight.png"], types: ["image/png"] }));
    app.fake.drag(at("over", 12, 10));
    expect(app.drag.hint.value).toBeNull();
    expect(app.api.fileDragTaken).not.toHaveBeenCalledWith(true);
  });
});

describe("a picture dragged from a web browser (board 136)", () => {
  /** A folder that takes drops, as the folder views mark one, drawn beside the search field. */
  async function folder(app: Awaited<ReturnType<typeof started>>): Promise<HTMLElement> {
    const el = document.createElement("div");
    for (const [name, value] of Object.entries(app.drag.dropTarget({ id: 7 }))) el.setAttribute(name, value);
    el.addEventListener("dragover", (e) => app.drag.over(e, { id: 7, name: "refs" }));
    document.body.append(el);
    return el;
  }

  it("says it is saved into the folder under its name, and hands the place to Wails on the drop", async () => {
    const app = await started();
    app.pointAt.mockReturnValue(await folder(app));
    app.fake.drag(at("enter", 300, 80, { paths: ["cat.png"], types: ["image/*"], web: true }));
    expect(app.drag.hint.value?.web).toEqual({ name: "cat.png" });
    expect(app.drag.hint.value?.op).toBe("copy");
    const { dropLines } = await import("./DragHint");
    const hint = app.drag.hint.value;
    if (!hint) throw new Error("no hint");
    expect(dropLines(hint)).toEqual(["Save cat.png into refs", "As a new file; a name already there asks first"]);
    expect(app.api.fileDragTaken).toHaveBeenLastCalledWith(true);
    app.fake.drag(at("drop", 300, 80, { paths: ["cat.png"], web: true }));
    expect(app.api.dropFilesAt).toHaveBeenCalledWith(["cat.png"], 150, 40);
  });

  it("is not taken by the search field", async () => {
    const app = await started();
    const field = document.querySelector(".search-field input");
    if (!field) throw new Error("no search field");
    app.pointAt.mockReturnValue(field);
    app.fake.drag(at("enter", 300, 80, { paths: ["cat.png"], types: ["image/*"], web: true }));
    expect(app.drag.hint.value).toBeNull();
    expect(app.api.fileDragTaken).not.toHaveBeenCalledWith(true);
  });

  it("says why it was not saved", async () => {
    const app = await started();
    const notice = await import("../notice");
    app.fake.webPicture({ reason: "web_fetch_failed", values: { host: "example.org" } });
    expect(notice.notice.value).toEqual({ kind: "webRefused", reason: "web_fetch_failed", host: "example.org" });
  });
});
