import { describe, expect, it } from "vitest";
import { workerTone } from "./workertone";

describe("the worker's tone", () => {
  it("is idle while starting and resting, warn only for a restart, danger when not running", () => {
    expect(workerTone("starting")).toBe("idle");
    expect(workerTone("resting")).toBe("idle");
    expect(workerTone("ready")).toBe("ok");
    expect(workerTone("restarting")).toBe("warn");
    expect(workerTone("failed")).toBe("danger");
    expect(workerTone("unknown")).toBe("idle");
  });
});
