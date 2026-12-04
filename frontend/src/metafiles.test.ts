// The metadata files dialog (board 118): a plan read for a scope no longer
// open never closes the dialog open now.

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
});
