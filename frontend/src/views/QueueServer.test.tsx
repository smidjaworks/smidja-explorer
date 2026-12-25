// The model server where one line says how it is: the Queue's panel (board
// 85) and the status bar's segment (board 110), over a fake API, with the
// two models that can each run on a server of the app's.

import { render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { ServedModelState } from "../api";
import { freshApi } from "../test/app";
import { controlsOf } from "../test/fakeApi";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

type Shown = Pick<ServedModelState, "state"> & Partial<ServedModelState>;

/** A model on a server of the app's. */
const served = (model: string, o: Shown): ServedModelState => ({
  model,
  role: "captioner:image",
  address: "",
  reason: "",
  restarts: 0,
  pid: 0,
  sinceMs: 0,
  memoryMb: -1,
  needMb: 2500,
  stopped: "",
  stoppedMs: 0,
  ...o,
});

/** The Queue's panel over a captioner and a text model in these states, and the status bar's segment. */
async function drawn(captioner: Shown, text: Shown) {
  const { api } = await freshApi();
  const fake = controlsOf(api);
  fake.descriptions.server = {
    ...fake.descriptions.server,
    program: "b12774",
    models: [served("captioner", captioner), served("text", text)],
  };
  const { QueueServer } = await import("./QueueServer");
  const { serverSegment } = await import("./statusSegments");
  render(<QueueServer />);
  await screen.findByRole("heading", { name: "Model server" });
  return serverSegment();
}

describe("the model server in the Queue and the status bar", () => {
  it("speaks for the second model when the first is stopped", async () => {
    const segment = await drawn({ state: "stopped" }, { state: "running", address: "127.0.0.1:52184", restarts: 1 });
    expect(screen.getByText("Running")).toBeTruthy();
    expect(screen.getByText("127.0.0.1:52184")).toBeTruthy();
    expect(segment?.tone).toBe("ok");
  });

  it("says one that failed before one that runs", async () => {
    const segment = await drawn({ state: "running" }, { state: "failed", reason: "ended_twice" });
    expect(screen.getByText("Stopped: it ended by itself twice")).toBeTruthy();
    expect(segment?.detail).toBe("ended by itself twice");
  });

  it("says Starting while a server loads its model", async () => {
    const segment = await drawn({ state: "starting" }, { state: "stopped" });
    expect(screen.getByText("Starting")).toBeTruthy();
    expect(segment?.detail).toBe("Starting");
  });
});
