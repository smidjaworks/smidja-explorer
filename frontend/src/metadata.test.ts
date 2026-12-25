// The metadata of the shown file over a fake API (board 31): what is read
// when, how values are written, and what Copy all puts on the clipboard.

import { describe, expect, it, vi } from "vitest";
import type { FileMetadata } from "./api";
import { freshApi } from "./test/app";
import { EIFFEL, NO_PLACE, TAKEN_MS, field, photo } from "./test/metadata";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

async function started() {
  const { api, fake } = await freshApi();
  const m = await import("./metadata");
  const i18n = await import("./i18n");
  return { api, fake, m, i18n };
}

describe("reading", () => {
  it("reads the shown file and drops an answer for a file no longer shown", async () => {
    const { api, fake, m } = await started();
    fake.metadata.set(1, photo);
    let answer: (value: FileMetadata) => void = () => undefined;
    api.fileMetadata.mockImplementationOnce(() => new Promise<FileMetadata>((resolve) => (answer = resolve)));
    m.read(1); // its answer is held
    m.read(2);
    await vi.waitFor(() => expect(m.shown.value?.file).toBe(2));
    answer(photo);
    await Promise.resolve();
    expect(m.shown.value).toEqual({
      file: 2,
      data: { state: "none", parts: [], keywords: [], other: [], place: NO_PLACE, photo: false },
    });
    m.forget();
    expect(m.shown.value).toBeNull();
  });

  it("reads a file not read yet again when its thumbnail is made, and only then", async () => {
    const { api, fake, m } = await started();
    fake.metadata.set(7, { state: "not_read", parts: [], keywords: [], other: [], place: NO_PLACE, photo: false });
    m.read(7);
    await vi.waitFor(() => expect(m.shown.value?.data.state).toBe("not_read"));
    m.thumbsReady([8], false);
    expect(api.fileMetadata).toHaveBeenCalledTimes(1);
    fake.metadata.set(7, photo);
    m.thumbsReady([7], false);
    await vi.waitFor(() => expect(m.shown.value?.data.state).toBe("found"));
    m.thumbsReady([], true);
    expect(api.fileMetadata).toHaveBeenCalledTimes(2);
  });

  it("keeps which parts are open, from the last run on", async () => {
    const { api, m } = await started();
    const first = {
      file: true,
      view: false,
      metadata: false,
      source: false,
      tags: true,
      collections: false,
      colours: false,
      description: true,
      navigator: true,
      why: false,
      mergeHelp: false,
      taggers: false,
      note: false,
      tagScoring: false,
      tagSuggested: false,
      tagSeries: false,
      tagFaces: false,
      sequence: true,
      location: true,
      faces: true,
      group: true,
      faceBoxes: false,
      order: [],
      hidden: [],
      extensions: [],
    };
    expect(m.panel.value).toEqual(first);
    expect(m.isOpen("source") || m.isOpen("colours")).toBe(false);
    expect(m.isOpen("tags") && m.isOpen("description")).toBe(true);
    const kept = { ...first, file: false, metadata: true, navigator: false, tags: false };
    m.takePanel(kept);
    m.takePanel(undefined); // a store from before the setting
    expect(m.panel.value).toEqual(kept);
    expect(m.isOpen("tags")).toBe(false);
    m.setOpen("view", true);
    expect(api.savePanel).toHaveBeenLastCalledWith({ ...kept, view: true });
    m.setOpen("tags", true);
    m.setOpen("source", false);
    await vi.waitFor(() =>
      expect(api.savePanel).toHaveBeenLastCalledWith({ ...kept, view: true, tags: true, source: false }),
    ); // one save after another
    m.setNavigator(true);
    expect(m.panel.value.navigator).toBe(true);
  });
});

describe("values", () => {
  it("writes an exposure from its numbers, each part only when given", async () => {
    const { m } = await started();
    const e = (seconds: number, fNumber: number, iso: number, focalMm: number) =>
      m.exposureText({ seconds, fNumber, iso, focalMm });
    expect(e(0.004, 4, 400, 50)).toBe("1/250 s · f/4 · ISO 400 · 50 mm");
    expect(e(1 / 4000, 2.8, 0, 0)).toBe("1/4000 s · f/2.8");
    expect(e(2.5, 0, 12800, 0)).toBe("2.5 s · ISO 12800");
    expect(e(0, 0, 0, 23.66)).toBe("23.7 mm");
  });

  it("writes a date through the formatting module, and the text as written when it is no date", async () => {
    const { m, i18n } = await started();
    const taken = field({ code: "taken", text: "2024:09:03 14:22:05", atMs: TAKEN_MS });
    expect(m.fieldValue(taken)).toBe(i18n.formatDateTime(TAKEN_MS));
    expect(m.fieldValue({ ...taken, atMs: 0, text: "    :  :" })).toBe("    :  :");
  });

  it("writes a position in degrees with its side, never a sign", async () => {
    const { m } = await started();
    expect(m.fieldValue(field({ code: "location", lat: 48.14856, lon: -17.1077 }))).toBe("48.1486° N, 17.1077° W");
    expect(m.positionText(-33.85686, 151.2151)).toBe("33.8569° S, 151.2151° E");
  });

  it("asks again whether a file with a place is a photo when tags change, and no other file", async () => {
    const { api, fake, m } = await started();
    const tagging = await import("./tagging");
    const stop = m.start();
    fake.metadata.set(1, photo);
    m.read(1);
    await vi.waitFor(() => expect(m.shown.value?.file).toBe(1));
    tagging.changes.value++;
    expect(api.fileMetadata).toHaveBeenCalledTimes(1);
    fake.metadata.set(2, { ...photo, place: EIFFEL });
    m.read(2);
    await vi.waitFor(() => expect(m.shown.value?.file).toBe(2));
    fake.metadata.set(2, { ...photo, place: EIFFEL, photo: true });
    tagging.changes.value++;
    await vi.waitFor(() => expect(m.shown.value?.data.photo).toBe(true));
    expect(api.fileMetadata).toHaveBeenCalledTimes(3);
    stop();
  });

  it("names a well-known field plainly and any other by its own name and origin", async () => {
    const { m } = await started();
    expect(m.fieldLabel(field({ code: "lens", name: "LensModel" }))).toBe("Lens");
    expect(m.fieldLabel(field({ name: "parameters", origin: "png" }))).toBe("parameters");
    expect(m.otherLabel(field({ name: "xmp:CreatorTool", origin: "xmp" }))).toBe("xmp:CreatorTool (XMP)");
    expect(m.partTitle("text")).toBe("Text in the file (PNG text)");
  });

  it("copies every field as Name: value lines", async () => {
    const { api, m, i18n } = await started();
    const text = [
      "Camera: Canon EOS R6",
      `Taken: ${i18n.formatDateTime(TAKEN_MS)}`,
      "Exposure: 1/250 s · f/4 · ISO 400 · 50 mm",
      "Location: 48.1486° N, 17.1077° W",
      "Creator: M. Ilves",
      "Keywords (IPTC): portrait, studio light",
      "Orientation (EXIF): 1",
    ].join("\n");
    expect(m.copyAllText(photo)).toBe(text);
    m.read(3);
    m.copyAll(); // nothing read yet: nothing copied
    expect(api.copyText).not.toHaveBeenCalled();
  });
});
