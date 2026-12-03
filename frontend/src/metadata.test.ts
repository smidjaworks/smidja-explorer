// The metadata of the shown file over a fake API (board 31): what is read
// when, how values are written, and what Copy all puts on the clipboard.

import { describe, expect, it, vi } from "vitest";
import type { FileMetadata } from "./api";
import { freshApi } from "./test/app";
import { TAKEN_MS, field, photo } from "./test/metadata";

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
    expect(m.shown.value).toEqual({ file: 2, data: { state: "none", parts: [], keywords: [], other: [] } });
    m.forget();
    expect(m.shown.value).toBeNull();
  });

  it("reads a file not read yet again when its thumbnail is made, and only then", async () => {
    const { api, fake, m } = await started();
    fake.metadata.set(7, { state: "not_read", parts: [], keywords: [], other: [] });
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
    expect(m.panel.value).toEqual({
      file: false,
      metadata: true,
      navigatorOff: false,
      why: false,
      mergeHelp: false,
      taggers: false,
      note: false,
      coloursFolded: false,
    });
    m.takePanel({
      file: true,
      metadata: false,
      navigatorOff: true,
      why: false,
      mergeHelp: false,
      taggers: false,
      note: false,
      coloursFolded: false,
    });
    m.takePanel(undefined); // a store from before the setting
    expect(m.panel.value).toEqual({
      file: true,
      metadata: false,
      navigatorOff: true,
      why: false,
      mergeHelp: false,
      taggers: false,
      note: false,
      coloursFolded: false,
    });
    m.setOpen("metadata", true);
    expect(api.savePanel).toHaveBeenCalledWith({
      file: true,
      metadata: true,
      navigatorOff: true,
      why: false,
      mergeHelp: false,
      taggers: false,
      note: false,
      coloursFolded: false,
    });
    m.setNavigatorOff(false);
    expect(api.savePanel).toHaveBeenLastCalledWith({
      file: true,
      metadata: true,
      navigatorOff: false,
      why: false,
      mergeHelp: false,
      taggers: false,
      note: false,
      coloursFolded: false,
    });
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

  it("writes a place as two numbers", async () => {
    const { m } = await started();
    expect(m.fieldValue(field({ code: "location", lat: 48.14856, lon: -17.1077 }))).toBe("48.1486, -17.1077");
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
      "Location: 48.1486, -17.1077",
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
