import { afterEach, describe, expect, it } from "vitest";
import {
  failedPictures,
  forgetFailedPictures,
  iconUrl,
  pictureFailed,
  pictureProps,
  pictureUrl,
  fullUrl,
  type Pictured,
} from "./picture";

const image = (over: Partial<Pictured> = {}): Pictured => ({
  id: 7,
  kind: "image",
  thumbV: "",
  previewed: false,
  ...over,
});

describe("pictureUrl", () => {
  afterEach(forgetFailedPictures);

  it("gives the thumbnail of an image the worker can draw, with its version", () => {
    expect(pictureUrl(image({ thumbV: "abc-1 2" }))).toBe("/thumb/7?v=abc-1%202");
  });

  it("asks for the large thumbnail when told to, and only of a thumbnail", () => {
    expect(pictureUrl(image({ thumbV: "abc" }), new Set(), true)).toBe("/thumb/7?v=abc&s=l");
    expect(pictureUrl(image(), new Set(), true)).toBe("/file/7");
  });

  it("keeps the failures of the two sizes apart", () => {
    pictureFailed("/thumb/7?v=abc&s=l");
    expect(pictureUrl(image({ thumbV: "abc" }), failedPictures.value, true)).toBeUndefined();
    expect(pictureUrl(image({ thumbV: "abc" }))).toBe("/thumb/7?v=abc");
  });

  it("gives the file itself when only the webview can draw it", () => {
    expect(pictureUrl(image())).toBe("/file/7");
  });

  it("gives nothing for an image neither can draw, nor for another kind of file", () => {
    expect(pictureUrl(image({ previewed: true }))).toBeUndefined();
    expect(pictureUrl(image({ kind: "text", thumbV: "abc" }))).toBeUndefined();
  });

  it("gives nothing once the picture has failed, until the failures are forgotten", () => {
    const row = image({ thumbV: "abc" });
    pictureFailed("/thumb/7?v=abc");
    expect(pictureUrl(row)).toBeUndefined();
    expect(pictureUrl(image({ id: 8, thumbV: "abc" }))).toBe("/thumb/8?v=abc");
    forgetFailedPictures();
    expect(pictureUrl(row)).toBe("/thumb/7?v=abc");
  });

  it("tells a reader of the failures when one is added, and only then", () => {
    const before = failedPictures.value;
    pictureFailed("/file/1");
    const after = failedPictures.value;
    expect(after).not.toBe(before);
    pictureFailed("/file/1");
    expect(failedPictures.value).toBe(after);
  });
});

describe("pictureProps", () => {
  afterEach(forgetFailedPictures);

  it("gives a tile the address and a call that remembers its failure, then nothing", () => {
    const tile = pictureProps(image({ thumbV: "abc" }), true);
    expect(tile.src).toBe("/thumb/7?v=abc&s=l");
    tile.onPictureError?.();
    expect(failedPictures.value.has("/thumb/7?v=abc&s=l")).toBe(true);
    expect(pictureProps(image({ thumbV: "abc" }), true)).toEqual({});
  });

  it("gives nothing for a row not read yet or a file without a picture", () => {
    expect(pictureProps(undefined)).toEqual({});
    expect(pictureProps(image({ kind: "text" }))).toEqual({});
  });
});

describe("fullUrl", () => {
  afterEach(forgetFailedPictures);

  it("gives the file itself for a format the webview draws", () => {
    expect(fullUrl(image({ thumbV: "abc" }))).toBe("/file/7");
  });

  it("gives a preview, with the version, for a format only the worker draws", () => {
    expect(fullUrl(image({ previewed: true, thumbV: "abc-1 2" }))).toBe("/preview/7?v=abc-1%202");
  });

  it("gives nothing for an image neither can draw, for another kind of file, or after a failure", () => {
    expect(fullUrl(image({ previewed: true }))).toBeUndefined();
    expect(fullUrl(image({ kind: "video" }))).toBeUndefined();
    pictureFailed("/file/7");
    expect(fullUrl(image())).toBeUndefined();
  });
});

describe("iconUrl", () => {
  afterEach(forgetFailedPictures);

  it("asks for the icon of the type, in the size the system has that fills the space", () => {
    expect(iconUrl({ id: 7, name: "scan_0412.PSD" }, 40)).toBe("/icon/psd?s=48");
    expect(iconUrl({ id: 7, name: "notes.txt" }, 16)).toBe("/icon/txt?s=16");
    expect(iconUrl({ id: 7, name: "a.zip" }, 72)).toBe("/icon/zip?s=256");
    expect(iconUrl({ id: 7, name: "a.zip" }, 900)).toBe("/icon/zip?s=256");
  });

  it("asks by the file for the types whose files carry their own icon", () => {
    expect(iconUrl({ id: 7, name: "Tool.EXE" }, 32)).toBe("/icon/exe?s=32&id=7");
    expect(iconUrl({ id: 8, name: "link.lnk" }, 32)).toBe("/icon/lnk?s=32&id=8");
  });

  it("gives none for a name without a type, or after the icon failed", () => {
    expect(iconUrl({ id: 7, name: "README" }, 32)).toBeUndefined();
    expect(iconUrl({ id: 7, name: "dot." }, 32)).toBeUndefined();
    expect(iconUrl({ id: 7, name: "a.strange type" }, 32)).toBeUndefined();
    pictureFailed("/icon/psd?s=48");
    expect(iconUrl({ id: 7, name: "a.psd" }, 48)).toBeUndefined();
  });
});
