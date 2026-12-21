import { describe, expect, it } from "vitest";
import * as boot from "./boot";
import * as rest from "./modelrest";
import * as models from "./models";
import { modelOf, modelsStateOf } from "./test/fakeModels";
import type { WorkerState } from "./api";

/** A ready worker with the runtime as given. */
const worker = (runtime: string, runtimeUntilMs: number): WorkerState => ({
  rev: 1,
  state: "ready",
  restarts: 3,
  stop: "exited",
  lowered: true,
  runtime,
  models: [],
  disabled: [],
  runtimeUntilMs,
  runtimeNextMs: 30 * 60_000,
});

describe("model work given a rest (board 184)", () => {
  it("rests until the time Go gives while the runtime failed, and not once it is over", () => {
    const now = 1_000_000;
    boot.worker.value = worker("failed", now + 60_000);
    expect(rest.restUntil(now)).toBe(now + 60_000);
    expect(rest.resting(now + 60_000)).toBe(false);
    expect(rest.nextRest()).toBe(30 * 60_000);
    boot.worker.value = worker("loaded", 0);
    expect(rest.resting(now)).toBe(false);
    boot.worker.value = null;
    expect(rest.restUntil(now)).toBe(0);
  });

  it("holds the image engine's models, not those on the model server", () => {
    boot.worker.value = worker("failed", Date.now() + 60_000);
    models.state.value = modelsStateOf([modelOf({ id: "tagger" }), modelOf({ id: "captioner", served: true })]);
    expect(rest.restsWith("tagger")).toBe(true);
    expect(rest.restsWith("captioner")).toBe(false);
    expect(rest.restsWith("not-read-yet")).toBe(true);
    models.state.value = null;
    boot.worker.value = null;
  });
});
