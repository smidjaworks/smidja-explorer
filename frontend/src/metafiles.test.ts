// The metadata files dialog (boards 118, 133): a plan read for a scope no
// longer open never closes the dialog open now; the XMP files counted as
// ticked, another program's only while merged and deleting is allowed.

import { describe, expect, it, vi } from "vitest";
import * as api from "./api";
import * as mf from "./metafiles";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

describe("metafiles", () => {
  it("keeps the dialog open now when the plan of an earlier one fails late", async () => {
    let fail: (err: unknown) => void = () => undefined;
    vi.mocked(api.metadataPlan).mockImplementationOnce(() => new Promise((_resolve, reject) => (fail = reject)));
    mf.openFolder(4);
    mf.openFiles([101, 102]);
    const now = mf.asking.value;
    fail(new Error("too late"));
    await new Promise((resolve) => setTimeout(resolve, 0));
    expect(mf.asking.value?.scope).toBe(now?.scope);
    expect(mf.asking.value).not.toBeNull();
  });

  const counts = (n: number, ours: number, theirs: number): api.MetadataCounts => ({ new: n, ours, theirs, cannot: 0 });
  const plan = (deleteAllowed: boolean): api.MetadataPlan => ({
    pictures: 5,
    folder: "D:/Refs",
    folders: 1,
    sequenceName: "",
    sequences: 1,
    sidecars: counts(5, 0, 0),
    sequenceFiles: counts(1, 0, 0),
    xmp: counts(3, 1, 2),
    deleteAllowed,
  });

  it("counts the XMP files only when ticked", () => {
    const ch = { ...mf.FIRST_CHOICES, xmp: false };
    expect(mf.toWrite(plan(true), ch)).toBe(6);
    expect(mf.canWrite({ ...ch, sidecars: false, sequenceFiles: false })).toBe(false);
    expect(mf.canWrite({ ...ch, sidecars: false, sequenceFiles: false, xmp: true })).toBe(true);
  });

  it("merges another program's XMP only while deleting is allowed", () => {
    const ch = { ...mf.FIRST_CHOICES, xmp: true };
    expect(mf.xmpToWrite(plan(true), ch)).toBe(5);
    expect(mf.xmpToWrite(plan(false), ch)).toBe(3);
    expect(mf.xmpToWrite(plan(true), { ...ch, mergeXmp: false })).toBe(3);
    expect(mf.xmpToWrite(plan(true), { ...ch, again: true })).toBe(6);
    expect(mf.toWrite(plan(true), ch)).toBe(11);
  });
});
