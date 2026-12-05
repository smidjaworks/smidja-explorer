// The asks to list the open folder again: nothing happens while nobody
// lists, and each ask reaches the one that does.

import { describe, expect, it, vi } from "vitest";

describe("the asks to list again", () => {
  it("do nothing, and know no open folder, while nothing lists", async () => {
    vi.resetModules();
    const relisting = await import("./relisting");
    expect(relisting.openDir()).toBeUndefined();
    expect(() => {
      relisting.relist();
      relisting.relistAfter(10);
      relisting.resort();
    }).not.toThrow();
  });

  it("reach the lister", async () => {
    vi.resetModules();
    const relisting = await import("./relisting");
    const lister = { dir: vi.fn(() => 4), relist: vi.fn(), relistAfter: vi.fn(), resort: vi.fn() };
    relisting.listedBy(lister);
    expect(relisting.openDir()).toBe(4);
    relisting.relist();
    relisting.relistAfter(200);
    relisting.resort();
    expect(lister.relist).toHaveBeenCalledTimes(1);
    expect(lister.relistAfter).toHaveBeenCalledWith(200);
    expect(lister.resort).toHaveBeenCalledTimes(1);
  });
});
