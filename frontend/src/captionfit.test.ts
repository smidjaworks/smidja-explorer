// The line saying what the tags from descriptions are scored by (board 134).

import { describe, expect, it, vi } from "vitest";
import { freshApi } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

describe("the tags from descriptions' calibration", () => {
  it("says your answers once fitted, else what is used until 50 answers, and nothing without a text model", async () => {
    const { fake } = await freshApi();
    const fit = await import("./captionfit");
    await fit.read();
    expect(fit.calibration.value?.using).toBe("");
    expect(fit.lineOf(fit.calibration.value ?? fake.models.calibration)).toBeNull();
    const base = { answers: 12, needed: 50, fittedOn: 0, fittedMs: 0 };
    expect(fit.lineOf({ ...base, using: "model" })).toContain("model's own scale");
    expect(fit.lineOf({ ...base, using: "model" })).toContain("12 so far");
    expect(fit.lineOf({ ...base, using: "cosine" })).toContain("similarity as it is");
    const line = fit.lineOf({ ...base, using: "answers", answers: 63, fittedOn: 63, fittedMs: Date.UTC(2026, 11, 4) });
    expect(line).toContain("Using your answers");
    expect(line).toContain("63 answers");
  });
});
