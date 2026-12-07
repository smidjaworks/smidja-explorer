// The one size of the tiles (board 66): six steps, kept in the settings,
// stepped by Ctrl+ and Ctrl-, and the large thumbnail asked for at the big
// sizes.

import { describe, expect, it, vi } from "vitest";
import { freshApi } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

async function started() {
  const { api, fake } = await freshApi();
  const tiles = await import("./tilesize");
  return { api, fake, tiles };
}

const press = (key: string, ctrlKey = true, shiftKey = false) => ({ key, ctrlKey, shiftKey, altKey: false });

describe("tilesize", () => {
  it("has six sizes, 168 the default", async () => {
    const { tiles } = await started();
    expect(tiles.sizes).toEqual([120, 168, 240, 320, 480, 640]);
    expect(tiles.size.value).toBe(168);
  });

  it("steps through the sizes, stops at either end, and keeps each size it shows", async () => {
    const { api, tiles } = await started();
    tiles.step(1);
    expect(tiles.size.value).toBe(240);
    for (const _ of tiles.sizes) tiles.step(1);
    expect(tiles.size.value).toBe(640);
    await vi.waitFor(() => expect(api.saveTileSize).toHaveBeenLastCalledWith(640));
    const saves = api.saveTileSize.mock.calls.length;
    tiles.step(1); // past the biggest: nothing, nothing kept
    for (const _ of tiles.sizes) tiles.step(-1);
    expect(tiles.size.value).toBe(120);
    await vi.waitFor(() => expect(api.saveTileSize).toHaveBeenLastCalledWith(120));
    expect(api.saveTileSize.mock.calls.length).toBe(saves + 5);
  });

  it("starts with the size the last run kept, and the default for none or one not offered", async () => {
    const { api, tiles } = await started();
    await api.saveTileSize(480);
    tiles.startSize(await api.boot());
    expect(tiles.size.value).toBe(480);
    tiles.startSize(null);
    expect(tiles.size.value).toBe(168);
    expect(tiles.sizeOf(200)).toBeUndefined();
  });

  it("reads Ctrl+ and Ctrl- as a step and nothing else", async () => {
    const { tiles } = await started();
    expect(tiles.sizeStepFor(press("="))).toBe(1);
    expect(tiles.sizeStepFor(press("+"))).toBe(1);
    expect(tiles.sizeStepFor(press("+", true, true))).toBe(1);
    expect(tiles.sizeStepFor(press("-"))).toBe(-1);
    expect(tiles.sizeStepFor(press("-", false))).toBeUndefined();
    expect(tiles.sizeStepFor(press("a"))).toBeUndefined();
  });

  it("steps the one size by a key in a tab and takes the key", async () => {
    const { tiles } = await started();
    const minus = new KeyboardEvent("keydown", { key: "-", ctrlKey: true, cancelable: true });
    expect(tiles.stepByKey(minus)).toBe(true);
    expect(minus.defaultPrevented).toBe(true);
    expect(tiles.size.value).toBe(120);
    const other = new KeyboardEvent("keydown", { key: "a", ctrlKey: true, cancelable: true });
    expect(tiles.stepByKey(other)).toBe(false);
    expect(other.defaultPrevented).toBe(false);
  });
});

describe("cellWidth", () => {
  it("makes a tile four thirds as wide as its picture is high, and its cell the gap wider", async () => {
    const { tiles } = await started();
    expect(tiles.sizes.map(tiles.tileWidth)).toEqual([160, 224, 320, 427, 640, 853]);
    expect(tiles.cellWidth(168)).toBe(224 + 8);
  });
});

describe("wantsLarge", () => {
  it("asks for the large thumbnail once the picture's width in device pixels passes the normal size", async () => {
    const { tiles } = await started();
    const { wantsLarge } = tiles;
    expect(wantsLarge(168, 1, 384)).toBe(false); // 224 wide
    expect(wantsLarge(168, 1.5, 384)).toBe(false); // 336
    expect(wantsLarge(168, 2, 384)).toBe(true); // 448: a square picture covers it, 384 would be stretched
    expect(wantsLarge(240, 1, 384)).toBe(false); // 320
    expect(wantsLarge(240, 1.25, 384)).toBe(true); // 400
    expect(wantsLarge(240, 1.5, 384)).toBe(true); // 480
    expect(wantsLarge(288, 1, 384)).toBe(false); // exactly the normal size
    expect(wantsLarge(320, 1, 384)).toBe(true); // 427
    expect(wantsLarge(168, 1, 256)).toBe(false); // a smaller setting: 224
    expect(wantsLarge(240, 1, 256)).toBe(true); // 320
    expect(wantsLarge(240, 2, 512)).toBe(true); // a larger one: 640
    expect(wantsLarge(168, 2, 512)).toBe(false); // 448
  });

  it("asks for it from 320 at 100%, from 240 at 125% and 150%, from 168 at 200%", async () => {
    const { tiles } = await started();
    const first = (ratio: number): number | undefined => tiles.sizes.find((h) => tiles.wantsLarge(h, ratio, 384));
    expect(first(1)).toBe(320);
    expect(first(1.25)).toBe(240);
    expect(first(1.5)).toBe(240);
    expect(first(2)).toBe(168);
  });
});
