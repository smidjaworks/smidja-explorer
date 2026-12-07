import { describe, expect, it } from "vitest";
import { FACE_MARGIN, faceCrop } from "./facecrop";

describe("a face's cut-out from the thumbnail", () => {
  it("fills the frame with the box and its margin, centred on the face", () => {
    const got = faceCrop({ x: 0.4, y: 0.4, w: 0.1, h: 0.2 }, 1000, 500, 72);
    const shown = 100 * (1 + 2 * FACE_MARGIN); // the box is 100 px square in the picture
    expect(got.width).toBeCloseTo((1000 * 72) / shown);
    expect(got.height).toBeCloseTo((500 * 72) / shown);
    expect(got.left).toBeCloseTo(36 - 0.45 * got.width);
    expect(got.top).toBeCloseTo(36 - 0.5 * got.height);
  });

  it("keeps a face at the edge inside the picture", () => {
    const got = faceCrop({ x: 0, y: 0, w: 0.1, h: 0.1 }, 800, 800, 72);
    expect(got.left).toBe(0);
    expect(got.top).toBe(0);
    const far = faceCrop({ x: 0.9, y: 0.9, w: 0.1, h: 0.1 }, 800, 800, 72);
    expect(far.left).toBeCloseTo(72 - far.width);
    expect(far.top).toBeCloseTo(72 - far.height);
  });

  it("shows the whole short side for a face larger than it, and the picture as it is without a size", () => {
    const got = faceCrop({ x: 0.1, y: 0, w: 0.8, h: 1 }, 400, 200, 72);
    expect(got.height).toBeCloseTo(72);
    expect(got.top).toBeCloseTo(0);
    expect(faceCrop({ x: 0, y: 0, w: 0.5, h: 0.5 }, 0, 0, 72)).toEqual({ width: 72, height: 72, left: 0, top: 0 });
  });
});
