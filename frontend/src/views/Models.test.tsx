// The model screens as they are drawn (boards 9, 17, 45, 46, 47), over a
// fake API: the roles with their rows, the licences before a download,
// the pack asked first, a switch asked before it is made, the screen with
// no usable card, Settings › Models, the comparison's empty states, and
// About's downloaded licences.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { Model, ModelsState } from "../api";
import { openSettingsAt, startedApp } from "../test/app";
import { modelOf, modelsStateOf, packOf } from "../test/fakeModels";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const pixai = modelOf({
  id: "pixai",
  name: "PixAI tagger v0.9",
  state: "ready",
  active: ["tagger:image"],
  default: true,
});
const wd = modelOf({ id: "wd", name: "WD EVA02-Large v3" });
const siglip = modelOf({
  id: "siglip",
  name: "SigLIP 2 so400m",
  roles: ["embedder:image"],
  state: "ready",
  active: ["embedder:image"],
});
const base = modelOf({ id: "base", name: "SigLIP 2 base", roles: ["embedder:image"], state: "ready" });
const joy = modelOf({
  id: "joy",
  name: "JoyTag",
  roles: ["tagger:image:photo"],
  state: "paused",
  done: 63,
  total: 100,
});

/** The app with the Models tab open over a catalogue. */
async function drawn(list: Model[], change: (st: ModelsState) => ModelsState = (st) => st) {
  const { api, fake } = await startedApp(async () => {
    const controls = (await import("../test/fakeApi")).controlsOf(await import("../api"));
    controls.models.state = change(modelsStateOf(list));
  });
  const models = await import("../models");
  await models.load();
  const tabs = await import("../tabs");
  const { App } = await import("./App");
  render(<App />);
  tabs.openModels();
  const panel = await screen.findByRole("region", { name: "Models" });
  return { api, fake, models, tabs, panel: within(panel) };
}

describe("the Models tab", () => {
  it("lists each role with its models in words, and counts those installed", async () => {
    const { panel } = await drawn([packOf({ state: "ready" }), siglip, base, pixai, wd, joy]);
    expect(panel.getByText("4 of 5 installed")).toBeTruthy();
    for (const role of ["Image similarity", "Tagging", "Photo tagger"]) expect(panel.getByText(role)).toBeTruthy();
    expect(panel.getAllByText("Active")).toHaveLength(2);
    expect(panel.getByText("Not installed")).toBeTruthy();
    expect(panel.getByText(/paused by you/)).toBeTruthy();
    expect(panel.getByRole("button", { name: "Make it active" })).toBeTruthy();
    expect(panel.getByText("Checking for new models is off in this version of the app")).toBeTruthy();
  });

  it("asks for the licences before a download, and downloads only on Accept and download", async () => {
    const { api, panel } = await drawn([packOf({ state: "ready" }), pixai, wd]);
    fireEvent.click(panel.getByRole("button", { name: "Download" }));
    const dialog = within(await screen.findByRole("dialog", { name: "Download WD EVA02-Large v3?" }));
    expect(dialog.getByText(/is free\. It is checked before it is used\./)).toBeTruthy();
    expect(dialog.getByText("Use, change and share it for anything, keeping its notices.")).toBeTruthy();
    expect(api.downloadModel).not.toHaveBeenCalled();
    fireEvent.click(dialog.getByRole("button", { name: "Accept and download" }));
    await vi.waitFor(() => expect(api.downloadModel).toHaveBeenCalledWith("wd", "key-wd"));
  });

  it("asks for the GPU pack and its three licences before the first model", async () => {
    const { api, panel } = await drawn([packOf(), pixai, wd]);
    expect(panel.getByText("The GPU pack is needed first.")).toBeTruthy();
    fireEvent.click(panel.getByRole("button", { name: "Download" }));
    const dialog = within(await screen.findByRole("dialog", { name: "Download the GPU pack?" }));
    expect(dialog.getByText("NVIDIA CUDA Toolkit EULA")).toBeTruthy();
    expect(dialog.getByText("cuDNN")).toBeTruthy();
    fireEvent.click(dialog.getByRole("button", { name: "Accept and download" }));
    await screen.findByRole("dialog", { name: "Download WD EVA02-Large v3?" });
    expect(api.downloadModel).toHaveBeenCalledWith("gpu-pack", "key-gpu-pack");
  });

  it("asks before a switch, with the model that serves until then", async () => {
    const { api, panel } = await drawn([packOf({ state: "ready" }), siglip, base]);
    fireEvent.click(panel.getByRole("button", { name: "Make it active" }));
    const dialog = within(await screen.findByRole("dialog", { name: "Make SigLIP 2 base active?" }));
    expect(dialog.getByText(/keeps using SigLIP 2 so400m/)).toBeTruthy();
    fireEvent.click(dialog.getByRole("button", { name: "Switch" }));
    await vi.waitFor(() => expect(api.selectModel).toHaveBeenCalledWith("embedder:image", "base"));
    expect(await panel.findByText("Switching to SigLIP 2 base")).toBeTruthy();
    fireEvent.click(panel.getByRole("button", { name: "Cancel the switch" }));
    await vi.waitFor(() => expect(api.cancelSwitch).toHaveBeenCalledWith("embedder:image"));
  });

  it("shows only why, with no usable NVIDIA card", async () => {
    const { panel } = await drawn([packOf(), pixai], (st) => ({
      ...st,
      features: { ...st.features, on: false, reason: "no_nvidia" },
    }));
    expect(panel.getByText("Model features are off.")).toBeTruthy();
    expect(panel.queryByText("Tagging")).toBeNull();
  });

  it("says when the models folder is not there", async () => {
    const { panel } = await drawn([pixai], (st) => ({
      ...st,
      folder: { ...st.folder, state: "missing", path: "E:\\Models" },
    }));
    expect(panel.getByText("The models folder is not there.")).toBeTruthy();
    expect(panel.getByText(/^E:\\Models\. Tagging and find similar wait/)).toBeTruthy();
  });

  it("opens the comparison from the active tagger, with how many files have answers of those needed", async () => {
    const { fake, panel } = await drawn([pixai, wd]);
    fake.models.answered = { general: 37, character: 12 };
    fireEvent.click(panel.getByRole("button", { name: "Compare taggers" }));
    const compare = within(await screen.findByRole("region", { name: "Compare taggers" }));
    expect(compare.getByText("PixAI tagger v0.9 against WD EVA02-Large v3")).toBeTruthy();
    expect(await compare.findByText("Not enough answers to compare")).toBeTruthy();
    expect(compare.getByText("37 of 200 answered")).toBeTruthy();
    const { answered } = await import("../taggercompare");
    answered.value = 250;
    expect(await compare.findByText("No comparison yet")).toBeTruthy();
  });
});

describe("Settings › Models", () => {
  it("shows the folder, and asks before moving it to another drive", async () => {
    const { api, fake } = await startedApp(async () => {
      const controls = (await import("../test/fakeApi")).controlsOf(await import("../api"));
      controls.models.state = modelsStateOf([pixai]);
    });
    await openSettingsAt("Models");
    expect(await screen.findByText("D:\\Apps\\reflib\\models")).toBeTruthy();
    fake.pick("J:\\RefLib\\models");
    fireEvent.click(screen.getByRole("button", { name: "Change" }));
    const dialog = within(await screen.findByRole("dialog", { name: "Move the models to J:\\RefLib\\models?" }));
    expect(dialog.getByText(/is copied to J: and each file checked/)).toBeTruthy();
    fireEvent.click(dialog.getByRole("button", { name: "Copy and move" }));
    await vi.waitFor(() => expect(api.moveModelsFolder).toHaveBeenCalledWith("J:\\RefLib\\models"));
  });
});

describe("About › Licences", () => {
  it("lists what was downloaded, and opens a row with when it was accepted", async () => {
    await startedApp(async () => {
      const controls = (await import("../test/fakeApi")).controlsOf(await import("../api"));
      controls.models.downloaded = [
        {
          id: "pixai",
          name: "PixAI tagger v0.9",
          part: "model",
          spdx: "Apache-2.0",
          path: "D:\\m\\LICENSE",
          missing: false,
          version: "d8cf666",
          summary: "models.licence.apache2",
          source: "deepghs/pixai-tagger-v0.9-onnx at d8cf666",
          cardUrl: "",
          acceptedMs: new Date(2026, 10, 30).getTime(),
        },
      ];
      controls.models.texts.set("pixai/model", { text: "Apache License", url: "" });
    });
    await openSettingsAt("About and diagnostics");
    const part = within(await screen.findByRole("region", { name: "Downloaded models and runtime" }));
    fireEvent.click(await part.findByText("PixAI tagger v0.9"));
    expect(await part.findByText("Accepted Nov 30, 2026")).toBeTruthy();
    expect(await part.findByText("Apache License")).toBeTruthy();
  });
});
