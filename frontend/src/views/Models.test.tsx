// The model screens as they are drawn (boards 9, 17, 45, 46, 47), over a
// fake API: the roles with their rows, the licences before a download,
// the pack asked first, a switch asked before it is made, the screen with
// no usable card, Settings › Models, the comparison's empty states, and
// About's downloaded licences.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { Model, ModelsState, ServedModelState } from "../api";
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

/** Opens every role's "Other choices", folded under its active model at first (board 99). */
function openOthers(panel: ReturnType<typeof within>): void {
  for (const fold of panel.queryAllByRole("button", { name: "Other choices" })) fireEvent.click(fold);
}

/** The app with Settings › Models open over a catalogue. */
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

describe("Settings › Models, its rows", () => {
  it("lists each role with its models in words, and counts those installed", async () => {
    const { panel } = await drawn([packOf({ state: "ready" }), siglip, base, pixai, wd, joy]);
    openOthers(panel);
    expect(panel.getByText("4 of 5 installed")).toBeTruthy();
    for (const role of ["Image similarity", "Photo tagger"]) expect(panel.getByText(role)).toBeTruthy();
    expect(panel.getAllByText("Tagging").length).toBeGreaterThan(0);
    expect(panel.getAllByText("Active")).toHaveLength(2);
    expect(panel.getAllByText("Not installed")).toHaveLength(2); // a model's row, and llama-server in the Model server block
    expect(panel.getByText(/paused by you/)).toBeTruthy();
    expect(panel.getByRole("button", { name: "Make it active" })).toBeTruthy();
    expect(panel.getByText("Checking for new models is off in this version of the app")).toBeTruthy();
  });

  it("says Waiting and until when on each model of the image engine while model work rests (board 184)", async () => {
    const { fake, panel } = await drawn([packOf({ state: "ready" }), siglip, base, pixai, wd, joy]);
    const { formatTime } = await import("../i18n");
    const until = Date.now() + 15 * 60_000;
    fake.modelsRest(until, 30 * 60_000);
    const resting = await panel.findAllByText(`Waiting, model work rests until ${formatTime(until)}`);
    expect(resting).toHaveLength(2); // the two active models; the rest keep their words
    expect(panel.queryAllByText("Active")).toHaveLength(0);
  });

  it("says the Queue's words on each model at work while the models are held or paused (H11)", async () => {
    const { fake, panel } = await drawn([packOf({ state: "ready" }), siglip, base, pixai, wd, joy]);
    (await import("../jobs")).start(); // the background work's state, as the app follows it
    fake.heavy({ light: "run", heavy: "paused", heavyReason: "game", override: "", untilMs: 0 });
    expect(await panel.findAllByText("Held: a full-screen program is in front")).toHaveLength(2);
    expect(panel.queryAllByText("Active")).toHaveLength(0);
    fake.heavy({ light: "run", heavy: "run", heavyReason: "", override: "", untilMs: 0 });
    expect(await panel.findAllByText("Active")).toHaveLength(2);
  });

  it("asks for the licences before a download, and downloads only on Accept and download", async () => {
    const { api, panel } = await drawn([packOf({ state: "ready" }), pixai, wd]);
    openOthers(panel);
    fireEvent.click(panel.getByRole("button", { name: "Accept and download" }));
    const dialog = within(await screen.findByRole("dialog", { name: "Download WD EVA02-Large v3?" }));
    expect(dialog.getByText(/is free\. It is checked before it is used\./)).toBeTruthy();
    expect(dialog.getByText("Use, change and share it for anything, keeping its notices.")).toBeTruthy();
    expect(api.downloadModel).not.toHaveBeenCalled();
    fireEvent.click(dialog.getByRole("button", { name: "Accept and download" }));
    await vi.waitFor(() => expect(api.downloadModel).toHaveBeenCalledWith("wd", "key-wd"));
  });

  it("asks for the GPU pack and its three licences before the first model", async () => {
    const { api, panel } = await drawn([packOf(), pixai, wd]);
    openOthers(panel);
    expect(panel.getByText("The GPU pack is needed first.")).toBeTruthy();
    expect(panel.queryByRole("heading", { name: /^The GPU pack/ })).toBeNull(); // the banner alone offers it (UX J2)
    // The models' rows: WD's is the last.
    fireEvent.click(
      panel.getAllByRole("button", { name: "Accept and download" }).at(-1) ?? panel.getByText("WD EVA02-Large v3"),
    );
    const dialog = within(await screen.findByRole("dialog", { name: "Download the GPU pack?" }));
    expect(dialog.getByText("NVIDIA CUDA Toolkit EULA")).toBeTruthy();
    expect(dialog.getByText("cuDNN")).toBeTruthy();
    fireEvent.click(dialog.getByRole("button", { name: "Accept and download" }));
    await screen.findByRole("dialog", { name: "Download WD EVA02-Large v3?" });
    expect(api.downloadModel).toHaveBeenCalledWith("gpu-pack", "key-gpu-pack");
  });

  it("asks before a switch, with the model that serves until then", async () => {
    const { api, panel } = await drawn([packOf({ state: "ready" }), siglip, base]);
    openOthers(panel);
    fireEvent.click(panel.getByRole("button", { name: "Make it active" }));
    const dialog = within(await screen.findByRole("dialog", { name: "Make SigLIP 2 base active?" }));
    expect(dialog.getByText(/keeps using SigLIP 2 so400m/)).toBeTruthy();
    fireEvent.click(dialog.getByRole("button", { name: "Switch" }));
    await vi.waitFor(() => expect(api.selectModel).toHaveBeenCalledWith("embedder:image", "base"));
    expect(await panel.findByText("Switching to SigLIP 2 base")).toBeTruthy();
    fireEvent.click(panel.getByRole("button", { name: "Cancel the switch" }));
    await vi.waitFor(() => expect(api.cancelSwitch).toHaveBeenCalledWith("embedder:image"));
  });

  it("says no NVIDIA card was found, with Check again, the log, what still works and the owner's server (board 175)", async () => {
    const { api, panel } = await drawn([packOf(), pixai], (st) => ({
      ...st,
      features: { ...st.features, on: false, reason: "no_nvidia" },
    }));
    expect(panel.getByText("No NVIDIA graphics card was found")).toBeTruthy();
    expect(panel.queryByText("Tagging")).toBeNull();
    expect(panel.getByRole("table", { name: "What works without a card" })).toBeTruthy();
    expect(panel.getByText("Through your own model server")).toBeTruthy();
    expect(panel.getByRole("heading", { name: "Your own model server" })).toBeTruthy();
    const reads = vi.mocked(api.models).mock.calls.length;
    fireEvent.click(panel.getByRole("button", { name: "Check again" }));
    await vi.waitFor(() => expect(vi.mocked(api.models).mock.calls.length).toBe(reads + 1));
    fireEvent.click(panel.getByRole("button", { name: "Open the log folder" }));
    expect(api.showLog).toHaveBeenCalled();
  });

  it("says the card could not be read, with the same ways on (board 175)", async () => {
    const { panel } = await drawn([packOf(), pixai], (st) => ({
      ...st,
      features: { ...st.features, on: false, reason: "no_gpu_reading" },
    }));
    expect(panel.getByText("Could not read the graphics card")).toBeTruthy();
    expect(panel.getByRole("button", { name: "Check again" })).toBeTruthy();
    expect(panel.getByRole("button", { name: "Open the log folder" })).toBeTruthy();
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

describe("Settings › Models by purpose (board 87)", () => {
  it("groups the roles by purpose, each with its status, and marks the recommended model", async () => {
    const { panel } = await drawn([packOf({ state: "ready" }), siglip, base, pixai, wd, joy]);
    const finding = within(panel.getByRole("region", { name: "Finding pictures" }));
    const tagging = within(panel.getByRole("region", { name: "Tagging" }));
    expect(finding.getByText(/^Waits without it: find similar/)).toBeTruthy();
    expect(finding.getByText("SigLIP 2 so400m is active")).toBeTruthy();
    expect(tagging.getByText("PixAI tagger v0.9 is active")).toBeTruthy();
    expect(tagging.getByText("Art tagger")).toBeTruthy();
    expect(tagging.getByText("Recommended")).toBeTruthy();
    const describing = within(panel.getByRole("region", { name: "Describing pictures" }));
    expect(describing.getByText("Off")).toBeTruthy();
    expect(describing.getByText(/^No description model is offered yet/)).toBeTruthy();
    expect(describing.queryByRole("button", { name: /Download/ })).toBeNull();
  });

  it("offers a model the server runs as not offered yet, in its own purpose, Search by meaning", async () => {
    const text = modelOf({
      id: "qwen",
      name: "Qwen3 Embedding 0.6B",
      roles: ["embedder:text"],
      supported: false,
      served: true,
    });
    const { panel } = await drawn([packOf({ state: "ready" }), siglip, text]);
    const meaning = within(panel.getByRole("region", { name: "Search by meaning" }));
    expect(meaning.getByText("Text model")).toBeTruthy();
    expect(meaning.getByText("Not offered yet")).toBeTruthy();
    expect(meaning.queryByText("Needs a newer version of the app")).toBeNull();
    const finding = within(panel.getByRole("region", { name: "Finding pictures" }));
    expect(finding.queryByText("Text model")).toBeNull();
  });

  it("shows what each model is, the app's own text first and the catalogue's for one it does not know", async () => {
    const known = modelOf({ id: "joytag-v1", name: "JoyTag", roles: ["tagger:image:photo"], about: "Not shown." });
    const { panel } = await drawn([packOf({ state: "ready" }), known, wd]);
    expect(panel.getByText(/^JoyTag, a tagger for pictures of every style/)).toBeTruthy();
    expect(panel.queryByText("Not shown.")).toBeNull();
    expect(panel.getByText("WD EVA02-Large v3, as the catalogue describes it.")).toBeTruthy();
  });

  it("opens the licence's page and the model card in the browser", async () => {
    const { api, panel } = await drawn([packOf({ state: "ready" }), wd]);
    fireEvent.click(panel.getByRole("button", { name: "Licence" }));
    await vi.waitFor(() => expect(api.openURL).toHaveBeenCalledWith("https://www.apache.org/licenses/LICENSE-2.0"));
    fireEvent.click(panel.getByRole("button", { name: "Model card" }));
    await vi.waitFor(() => expect(api.openURL).toHaveBeenCalledWith("https://example.org/card"));
  });

  it("offers Accept for files in place, which installs without downloading", async () => {
    const placed = modelOf({ id: "wd", name: "WD EVA02-Large v3", inPlace: "all" });
    const { api, panel } = await drawn([packOf({ state: "ready" }), pixai, placed]);
    openOthers(panel);
    expect(panel.getByText("Files in place")).toBeTruthy();
    const accept = panel.getByRole("button", { name: "Accept" });
    expect(accept.className).toContain("ap-btn--primary");
    fireEvent.click(accept);
    const dialog = within(await screen.findByRole("dialog", { name: "Use WD EVA02-Large v3?" }));
    expect(dialog.getByText(/^Its 2 files are in .*nothing is downloaded\.$/)).toBeTruthy();
    fireEvent.click(dialog.getByRole("button", { name: "Accept" }));
    await vi.waitFor(() => expect(api.downloadModel).toHaveBeenCalledWith("wd", "key-wd"));
  });

  it("counts the files in place, and shows a file in the way in Explorer", async () => {
    const some = modelOf({
      id: "wd",
      name: "WD EVA02-Large v3",
      inPlace: "some",
      files: [
        { name: "model.onnx", size: 1024, url: "https://huggingface.co/m", sha256: "a".repeat(64), found: "missing" },
        { name: "tags.csv", size: 10, url: "https://huggingface.co/t", sha256: "b".repeat(64), found: "in_place" },
      ],
    });
    const blocked = modelOf({ id: "joy", name: "JoyTag", roles: ["tagger:image:photo"], inTheWay: "model.onnx" });
    const { api, panel } = await drawn([packOf({ state: "ready" }), some, blocked]);
    expect(panel.getByText("1 of 2 files in place")).toBeTruthy();
    expect(panel.getByText(/^Only model\.onnx is downloaded/)).toBeTruthy();
    expect(panel.getByText("A file is in the way")).toBeTruthy();
    const tagging = within(panel.getByRole("region", { name: "Tagging" }));
    fireEvent.click(tagging.getByRole("button", { name: "Show in Explorer" }));
    await vi.waitFor(() => expect(api.showModelFiles).toHaveBeenCalledWith("joy"));
  });

  it("tells where the files come from and how to get them by hand, and copies their addresses (board 217)", async () => {
    const { api, panel } = await drawn([packOf({ state: "ready" }), wd]);
    expect(panel.getAllByRole("button", { name: "example.org/card" }).length).toBeGreaterThan(0);
    fireEvent.click(panel.getByRole("button", { name: "Where the files come from" }));
    expect(panel.getByText("Both files are from the model's own repository.")).toBeTruthy();
    expect(panel.getByText("D:\\Apps\\reflib\\models\\models\\wd")).toBeTruthy();
    const files = within(panel.getByRole("table", { name: "The model's files" }));
    expect(files.getByText("model.onnx")).toBeTruthy();
    expect(files.getByText(`${"a".repeat(8)}…${"a".repeat(4)}`)).toBeTruthy();
    expect(panel.getByText(/^Every file is pinned to a commit/)).toBeTruthy();
    const tagging = within(panel.getByRole("region", { name: "Tagging" }));
    fireEvent.click(tagging.getByRole("button", { name: "Show in Explorer" }));
    await vi.waitFor(() => expect(api.showModelFiles).toHaveBeenCalledWith("wd"));
    fireEvent.click(panel.getByRole("button", { name: "Copy the addresses" }));
    await vi.waitFor(() => expect(api.copyText).toHaveBeenCalledOnce());
    const text = api.copyText.mock.calls[0]?.[0] ?? "";
    expect(text).toContain("https://huggingface.co/wd/model.onnx");
    expect(text).toContain(`SHA-256 ${"b".repeat(64)}`);
    expect(await screen.findByText("Copied the addresses of 2 files, with their SHA-256")).toBeTruthy();
  });
});

describe("Settings › Models (board 99)", () => {
  it("shows the purposes at a glance, and folds a role's other choices under its active model, the fold kept", async () => {
    const { api, panel } = await drawn([packOf({ state: "ready" }), siglip, base, pixai, wd]);
    const glance = panel.getAllByText("Finding pictures")[0]?.closest(".ap-facts");
    expect(glance?.textContent).toContain("SigLIP 2 so400m is active");
    const finding = within(panel.getByRole("region", { name: "Finding pictures" }));
    expect(finding.getByText("SigLIP 2 so400m")).toBeTruthy();
    expect(finding.queryByText("SigLIP 2 base")).toBeNull();
    expect(finding.getByText("1 · SigLIP 2 base")).toBeTruthy();
    fireEvent.click(finding.getByRole("button", { name: "Other choices" }));
    expect(finding.getByText("SigLIP 2 base")).toBeTruthy();
    await vi.waitFor(() =>
      expect(api.saveList).toHaveBeenLastCalledWith("models.others", {
        sort: "",
        desc: false,
        filters: { "embedder:image": "open" },
      }),
    );
    expect(finding.getAllByRole("button", { name: "About and licence" })).toHaveLength(2);
    expect(finding.queryByText("SigLIP 2 so400m, as the catalogue describes it.")).toBeNull();
  });

  it("shows every choice of a role with no active model, with what each is", async () => {
    const { panel } = await drawn([packOf({ state: "ready" }), wd, modelOf({ id: "two", name: "Another tagger" })]);
    const tagging = within(panel.getByRole("region", { name: "Tagging" }));
    expect(tagging.getByText("WD EVA02-Large v3")).toBeTruthy();
    expect(tagging.getByText("Another tagger")).toBeTruthy();
    expect(tagging.queryByRole("button", { name: "Other choices" })).toBeNull();
    expect(tagging.getByText("WD EVA02-Large v3, as the catalogue describes it.")).toBeTruthy();
  });
});

describe("Settings › Models, the text model (board 99, D6 and rule 9)", () => {
  const captioner = modelOf({
    id: "qwen3.5-2b-q8-v1",
    name: "Qwen3.5-2B, Q8_0",
    roles: ["captioner:image"],
    state: "ready",
    active: ["captioner:image"],
    served: true,
  });
  const text = (m: Partial<Model> = {}) =>
    modelOf({
      id: "qwen3-embedding-0.6b-q8-v1",
      name: "Qwen3 Embedding 0.6B, Q8_0",
      roles: ["embedder:text"],
      default: true,
      served: true,
      ...m,
    });
  const hint = "Search by meaning through descriptions needs the text model.";

  it("draws its own purpose with its row and Download while the image and description models are active", async () => {
    const { panel } = await drawn([packOf({ state: "ready" }), siglip, captioner, text()]);
    const meaning = within(panel.getByRole("region", { name: "Search by meaning" }));
    expect(meaning.getByText("Text model")).toBeTruthy();
    expect(meaning.getByText("Qwen3 Embedding 0.6B, Q8_0")).toBeTruthy();
    expect(meaning.getByText("Off")).toBeTruthy();
    expect(meaning.getAllByRole("button", { name: "Accept and download" })).toHaveLength(2); // the hint's and the row's
    const glance = panel.getAllByText("Search by meaning")[0]?.closest(".ap-facts");
    expect(glance?.textContent).toContain("Search by meaning");
    const order = panel.getAllByRole("region").map((r) => r.getAttribute("aria-label"));
    expect(order.indexOf("Search by meaning")).toBe(order.indexOf("Describing pictures") + 1);
  });

  it("says the text model is missing in Describing pictures and Search by meaning, and its Download asks for the licence", async () => {
    const { panel } = await drawn([packOf({ state: "ready" }), siglip, captioner, text()]);
    for (const name of ["Describing pictures", "Search by meaning"]) {
      const card = within(panel.getByRole("region", { name }));
      expect(card.getByText(hint)).toBeTruthy();
    }
    const describing = within(panel.getByRole("region", { name: "Describing pictures" }));
    fireEvent.click(describing.getByRole("button", { name: "Accept and download" }));
    expect(await screen.findByRole("dialog", { name: "Download Qwen3 Embedding 0.6B, Q8_0?" })).toBeTruthy();
  });

  it("says nothing of it without an active description model", async () => {
    const idle = { ...captioner, state: "", active: [] };
    const { panel } = await drawn([packOf({ state: "ready" }), siglip, idle, text()]);
    expect(panel.queryByText(hint)).toBeNull();
  });

  it("says nothing of it once the text model is active", async () => {
    const on = text({ state: "ready", active: ["embedder:text"] });
    const { panel } = await drawn([packOf({ state: "ready" }), siglip, captioner, on]);
    expect(panel.queryByText(hint)).toBeNull();
    const meaning = within(panel.getByRole("region", { name: "Search by meaning" }));
    expect(meaning.getByText("On")).toBeTruthy();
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

describe("the Model server block (board 84)", () => {
  it("says llama-server is not installed while the app runs it and no model is on it, with no download", async () => {
    const { panel } = await drawn([packOf({ state: "ready" }), siglip]);
    const describing = within(panel.getByRole("region", { name: "Describing pictures" }));
    expect(describing.getByText("Model server")).toBeTruthy();
    expect(describing.getByRole("radio", { name: "Run by the app" }).getAttribute("aria-checked")).toBe("true");
    expect(describing.getByText("Not installed")).toBeTruthy();
    expect(
      describing.getByText("The model server (llama-server) comes with the first description or text model"),
    ).toBeTruthy();
  });

  it("refuses an address not on this computer where it is typed, and checks one that is", async () => {
    const { api, fake, panel } = await drawn([packOf({ state: "ready" }), siglip]);
    fake.descriptions.check = { listed: ["qwen2.5-vl", "gemma"], reason: "" };
    const describing = within(panel.getByRole("region", { name: "Describing pictures" }));
    fireEvent.click(describing.getByRole("radio", { name: "Your own server" }));
    const field = describing.getByRole("textbox", { name: "Address" });
    fireEvent.input(field, { target: { value: "192.168.1.20:8080" } });
    fireEvent.click(describing.getByRole("button", { name: "Check" }));
    expect(
      await describing.findByText("The model server must be on this computer: 192.168.1.20:8080 is not"),
    ).toBeTruthy();
    expect(api.checkServer).not.toHaveBeenCalled();
    fireEvent.input(field, { target: { value: "127.0.0.1:8080" } });
    fireEvent.click(describing.getByRole("button", { name: "Check" }));
    expect(await describing.findByText("Answers")).toBeTruthy();
    expect(describing.getByText(/^qwen2\.5-vl\W+(and )?gemma$/)).toBeTruthy();
    expect(api.setServer).toHaveBeenLastCalledWith("127.0.0.1:8080");
  });

  it("goes back to the app's server on Run by the app", async () => {
    const { api, fake, panel } = await drawn([packOf({ state: "ready" }), siglip]);
    fake.descriptions.server = {
      ...fake.descriptions.server,
      kind: "own",
      address: "127.0.0.1:8080",
      reason: "no_answer",
    };
    fake.serverChanged(); // the block is read at start-up, then followed (board 110)
    const describing = within(panel.getByRole("region", { name: "Describing pictures" }));
    expect(await describing.findByText("Does not answer at 127.0.0.1:8080")).toBeTruthy();
    fireEvent.click(describing.getByRole("radio", { name: "Run by the app" }));
    await vi.waitFor(() => expect(api.setServer).toHaveBeenCalledWith(""));
    expect(await describing.findByText("Not installed")).toBeTruthy();
  });

  it("offers Start again on a model whose server ended by itself twice", async () => {
    const { api, fake, panel } = await drawn([packOf({ state: "ready" }), siglip]);
    fake.descriptions.server = { ...fake.descriptions.server, models: [servedModel({})] };
    fake.serverChanged();
    const describing = within(panel.getByRole("region", { name: "Describing pictures" }));
    expect(await describing.findByText("Stopped: it ended by itself twice")).toBeTruthy();
    expect(describing.getByText("2 times since the app started")).toBeTruthy();
    fireEvent.click(describing.getByRole("button", { name: "Start again" }));
    await vi.waitFor(() => expect(api.startServerAgain).toHaveBeenCalled());
    expect(await describing.findByText("Stopped")).toBeTruthy();
  });

  it("shows the app's server running, its memory on the cards, and stops it", async () => {
    const { api, fake, panel } = await drawn([packOf({ state: "ready" }), siglip]);
    const since = new Date(2026, 11, 3, 20, 2).getTime();
    fake.descriptions.server = {
      ...fake.descriptions.server,
      program: "b12774",
      models: [
        servedModel({
          state: "running",
          reason: "",
          restarts: 0,
          address: "127.0.0.1:52184",
          pid: 4242,
          sinceMs: since,
          memoryMb: 3072,
        }),
      ],
    };
    fake.serverChanged();
    const describing = within(panel.getByRole("region", { name: "Describing pictures" }));
    expect(await describing.findByText("127.0.0.1:52184, on this computer only")).toBeTruthy();
    expect(describing.getByText("4242")).toBeTruthy();
    expect(panel.getByText("Model server run by the app (llama-server b12774)")).toBeTruthy();
    expect(panel.getByText(/^The model server holds 3/)).toBeTruthy();
    fireEvent.click(describing.getByRole("button", { name: "Stop" }));
    await vi.waitFor(() => expect(api.stopServer).toHaveBeenCalled());
    expect(await describing.findByText("Stopped by you")).toBeTruthy();
    fireEvent.click(describing.getByRole("button", { name: "Start" }));
    await vi.waitFor(() => expect(api.startServer).toHaveBeenCalled());
    expect(await describing.findAllByText("Starting")).toBeTruthy();
    fireEvent.click(describing.getByRole("button", { name: "Open the log folder" }));
    await vi.waitFor(() => expect(api.showLog).toHaveBeenCalled());
  });

  it("keeps the owner's API key without showing it again", async () => {
    const { api, fake, panel } = await drawn([packOf({ state: "ready" }), siglip]);
    fake.descriptions.server = { ...fake.descriptions.server, kind: "own", address: "127.0.0.1:8080" };
    fake.serverChanged();
    const describing = within(panel.getByRole("region", { name: "Describing pictures" }));
    const key = await describing.findByLabelText("API key");
    expect(key.getAttribute("type")).toBe("password");
    fireEvent.input(key, { target: { value: "secret" } });
    fireEvent.click(describing.getByRole("button", { name: "Save key" }));
    await vi.waitFor(() => expect(api.setServerKey).toHaveBeenCalledWith("secret"));
    await vi.waitFor(() => expect(key.getAttribute("placeholder")).toBe("A key is kept; type another to change it"));
    expect(key instanceof HTMLInputElement && key.value).toBe("");
  });
});

/** A model on the app's server, ended twice unless told otherwise. */
function servedModel(o: Partial<ServedModelState>): ServedModelState {
  return {
    ...{
      model: "minicpm",
      role: "captioner:image",
      state: "failed",
      address: "",
      reason: "ended_twice",
      restarts: 2,
      pid: 0,
      sinceMs: 0,
      memoryMb: -1,
      needMb: 2500,
      stopped: "",
      stoppedMs: 0,
    },
    ...o,
  };
}
