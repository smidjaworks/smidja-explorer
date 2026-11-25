import { afterEach, describe, expect, it } from "vitest";
import { failedPictures, forgetFailedPictures, pictureFailed, pictureUrl, fullUrl, type Pictured } from "./picture";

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
