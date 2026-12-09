import { beforeEach, describe, expect, it, vi } from "vitest";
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

  it("measures again a thumbnail whose size was let go", () => {
    const made: string[] = [];
    vi.stubGlobal(
      "Image",
      class {
        set src(value: string) {
          made.push(value);
        }
      },
    );
    sizeOf("/thumb/0");
    measured("/thumb/0", { width: 4, height: 3 });
    for (let i = 1; i <= 500; i++) measured(`/thumb/${i}`, { width: 4, height: 3 });
    expect(sizeOf("/thumb/0")).toBeUndefined();
    expect(made).toEqual(["/thumb/0", "/thumb/0"]);
    vi.unstubAllGlobals();
  });
});
