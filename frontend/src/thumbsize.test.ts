import { beforeEach, describe, expect, it } from "vitest";
import { measured, reset, sizeOf } from "./thumbsize";

describe("the shape of a thumbnail", () => {
  beforeEach(reset);

  it("is unknown until the thumbnail has loaded, then kept by its address", () => {
    expect(sizeOf("/thumb/1?v=a&s=l")).toBeUndefined();
    measured("/thumb/1?v=a&s=l", { width: 1024, height: 683 });
    expect(sizeOf("/thumb/1?v=a&s=l")).toEqual({ width: 1024, height: 683 });
    expect(sizeOf("/thumb/2?v=a&s=l")).toBeUndefined();
  });

  it("lets the oldest go past what is kept", () => {
    for (let i = 0; i <= 500; i++) measured(`/thumb/${i}`, { width: 4, height: 3 });
    expect(sizeOf("/thumb/500")).toEqual({ width: 4, height: 3 });
    expect(sizeOf("/thumb/0")).toBeUndefined();
  });
});
