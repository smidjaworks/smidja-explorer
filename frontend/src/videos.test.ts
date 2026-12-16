import { beforeEach, describe, expect, it, vi } from "vitest";
import { lengthIn } from "./i18n/format";
import { fileRow } from "./test/fakeApi";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const videos = await import("./videos");
const { failedPictures, forgetFailedPictures, mayYetHaveLength, pictureUrl } = await import("./picture");

const film = {
  ...fileRow(101),
  name: "film.mp4",
  kind: "video",
  thumbV: "v1",
  width: 640,
  height: 360,
  videoMs: 84_000,
};

beforeEach(() => forgetFailedPictures());

describe("videos", () => {
  it("writes a length as a player does", () => {
    expect([400, 8_000, 84_400, 3_765_000].map(lengthIn)).toEqual(["0:01", "0:08", "1:24", "1:02:45"]);
  });

  it("draws the thumbnail of a video and never its own bytes", () => {
    expect(pictureUrl(film)).toBe("/thumb/101?v=v1");
    expect(pictureUrl({ ...film, thumbV: "" })).toBeUndefined();
    expect(videos.stillUrl(film)).toBe("/thumb/101?v=v1&s=l");
    expect(videos.stillUrl({ ...film, undrawn: "unreadable" })).toBeUndefined();
  });

  it("says why there is no picture, and reads the row again when one did not load", () => {
    expect(["no_tool", "none", "unreadable", ""].map((undrawn) => videos.unframed({ undrawn }))).toEqual([
      "no_tool",
      "none",
      "unreadable",
      "waiting",
    ]);
    videos.frameFailed(film, "/thumb/101?v=v1&s=l");
    expect(failedPictures.value.size).toBe(1);
    expect(videos.stillUrl(film)).toBeUndefined();
  });

  it("knows a row read before its video was", () => {
    expect([film, { ...film, width: 0 }, { ...film, width: 0, kind: "image" }].map(mayYetHaveLength)).toEqual([
      false,
      true,
      false,
    ]);
  });
});
