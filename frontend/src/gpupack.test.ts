// The GPU pack and whether the model features can run (board 46).

import { describe, expect, it } from "vitest";
import { featureLook, packBusy, packNeeded, packOf, packReady, serverNeeded, serverOf } from "./gpupack";
import { modelOf, modelsStateOf, packOf as fakePack } from "./test/fakeModels";

const features = modelsStateOf([]).features;

describe("the model features", () => {
  it("are on, or off with the reason, an unknown one read as a card that can't be used", () => {
    expect(featureLook(features)).toBe("on");
    expect(featureLook({ ...features, on: false, reason: "no_nvidia" })).toBe("noCard");
    expect(featureLook({ ...features, on: false, reason: "driver_old" })).toBe("driverOld");
    expect(featureLook({ ...features, on: false, reason: "card_old" })).toBe("cardOld");
    expect(featureLook({ ...features, on: false, reason: "vc_runtime_missing" })).toBe("vcRuntime");
    expect(featureLook({ ...features, on: false, reason: "something" })).toBe("noReading");
  });
});

describe("the pack", () => {
  it("is asked for before the first model, shown while under way, and ready once checked", () => {
    const model = modelOf({ id: "m" });
    expect(packNeeded([model])).toBe(false);
    expect(packNeeded([model, fakePack()])).toBe(true);
    expect(packBusy([fakePack({ state: "downloading" })])).toBe(true);
    expect(packBusy([fakePack({ state: "ready" })])).toBe(false);
    expect(packReady([fakePack({ state: "ready" })])).toBe(true);
  });

  it("is the one installed before the one the catalogue offers", () => {
    const old = fakePack({ id: "old", state: "ready" });
    const offered = fakePack({ id: "new" });
    expect(packOf([offered, old])?.id).toBe("old");
    expect(packOf([offered])?.id).toBe("new");
  });

  it("is not llama-server, the other runtime, which is asked for while it is not installed", () => {
    const llama = fakePack({ id: "llama", roles: ["runtime:llama-server"] });
    const pack = fakePack({ state: "ready" });
    expect(packOf([llama, pack])?.id).toBe("gpu-pack");
    expect(serverOf([llama, pack])?.id).toBe("llama");
    expect(serverNeeded([llama, pack])).toBe(true);
    expect(serverNeeded([{ ...llama, state: "ready" }])).toBe(false);
  });
});
