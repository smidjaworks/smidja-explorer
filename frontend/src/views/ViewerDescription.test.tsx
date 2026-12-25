// The Description part of the viewer's panel (board 83) over a fake API,
// with Art open on file 260, Pictures a library folder: the text and its fields, its states with their
// one button, Describe now asking first past a full-screen program, and a
// description written while it is shown.

import { act, fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { DescriptionDTO } from "../api";
import { freshApi } from "../test/app";
import { modelOf, modelsStateOf } from "../test/fakeModels";
import { noDescription } from "../test/fakeDescribe";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

type Fake = Awaited<ReturnType<typeof freshApi>>["fake"];

const DESCRIBED: DescriptionDTO = {
  text: "A knight in silver armour stands in a misty forest. Light falls through the trees.",
  fields: [
    { name: "subject", value: "a knight in armour" },
    { name: "setting", value: "a misty forest" },
  ],
  model: "minicpm-v-4.6",
  prompt: 3,
  madeMs: Date.UTC(2026, 11, 2, 14, 10),
  current: true,
  state: "done",
  reason: "",
  edited: false,
  earlier: noDescription().earlier,
};

/** A description model in use: Describe now is offered. */
function captionerInUse(fake: Fake): void {
  const captioner = modelOf({ id: "minicpm", name: "MiniCPM-V 4.6", roles: ["captioner:image"], state: "ready" });
  fake.models.state = modelsStateOf([{ ...captioner, active: ["captioner:image"] }]);
}

/** The viewer drawn on file 260, the description part found; `before` sets the fake up first. */
async function opened(before?: (fake: Fake) => void, library = true) {
  const { api, fake } = await freshApi();
  if (library) fake.libraryFolder(4);
  before?.(fake);
  await (await import("../models")).load();
  const s = await import("../state");
  const v = await import("../viewer");
  const describing = await import("../describing");
  describing.listen();
  const { Viewer } = await import("./Viewer");
  const { ResumeAsk } = await import("./ResumeAsk");
  await s.openDir(5);
  v.open(260);
  render(
    <>
      <Viewer />
      <ResumeAsk />
    </>,
  );
  await screen.findByRole("region", { name: "File" });
  const notice = await import("../notice");
  const region = library ? await screen.findByRole("region", { name: "Description" }) : document.body;
  return { api, fake, part: within(region), notice };
}

describe("ViewerDescription", () => {
  layoutEachTest();

  it("shows the text, its fields under it and who made it; Copy puts the text on the clipboard", async () => {
    const { api, part, notice } = await opened((fake) => fake.descriptions.descriptions.set(260, DESCRIBED));
    expect(await part.findByText(DESCRIBED.text)).toBeTruthy();
    expect(part.getByText("Subject")).toBeTruthy();
    expect(part.getByText("a misty forest")).toBeTruthy();
    expect(part.getByText(/^Made by .* · prompt 3 · /)).toBeTruthy();
    expect(part.queryByRole("textbox")).toBeNull(); // the model's, not the owner's
    fireEvent.click(part.getByRole("button", { name: "More for the description" }));
    fireEvent.click(await screen.findByRole("menuitem", { name: "Copy the description" }));
    await vi.waitFor(() => expect(api.copyText).toHaveBeenCalledWith(DESCRIBED.text));
    await vi.waitFor(() => expect(notice.notice.value).toEqual({ kind: "descriptionCopied" }));
  });

  it("edits the text from its menu while the part is folded", async () => {
    const { part } = await opened((fake) => fake.descriptions.descriptions.set(260, DESCRIBED));
    expect(await part.findByText(DESCRIBED.text)).toBeTruthy();
    const meta = await import("../metadata");
    act(() => meta.setOpen("description", false));
    fireEvent.click(part.getByRole("button", { name: "More for the description" }));
    fireEvent.click(await screen.findByRole("menuitem", { name: "Edit" }));
    expect(await screen.findByRole("dialog", { name: "Edit the description" })).toBeTruthy();
  });

  it("is not drawn outside the library, whose files are never described", async () => {
    await opened((fake) => fake.descriptions.descriptions.set(260, DESCRIBED), false);
    await vi.waitFor(() =>
      expect(document.querySelectorAll(".viewer__info > .ap-disclosure").length).toBeGreaterThan(2),
    );
    expect(screen.queryByRole("region", { name: "Description" })).toBeNull();
  });

  it("says when no description model is in use, with the way to Models and no Describe now", async () => {
    const { part } = await opened();
    expect(await part.findByText("Descriptions need the description model")).toBeTruthy();
    expect(part.queryByRole("button", { name: "Describe now" })).toBeNull();
    fireEvent.click(part.getByRole("button", { name: "Open Models" }));
    const tabs = await import("../tabs");
    const set = await import("../settings");
    await vi.waitFor(() => expect(tabs.activeTab()?.kind === "settings" && set.section.value === "models").toBe(true));
  });

  it("puts a picture not described yet first, and says how many went first", async () => {
    const { api, part, notice } = await opened((fake) => {
      captionerInUse(fake);
      fake.descriptions.descriptions.set(260, { ...noDescription(), state: "pending" });
    });
    expect(await part.findByText("Not described yet")).toBeTruthy();
    fireEvent.click(part.getByRole("button", { name: "Describe now" }));
    await vi.waitFor(() => expect(api.describeNow).toHaveBeenCalledWith([260], false));
    await vi.waitFor(() => expect(notice.notice.value).toEqual({ kind: "describing", count: 1 }));
  });

  it("asks first during a full-screen program, and on yes runs past it for that picture", async () => {
    const { api, part } = await opened((fake) => {
      captionerInUse(fake);
      fake.descriptions.ask = "game";
      fake.descriptions.descriptions.set(260, { ...noDescription(), state: "held", reason: "game" });
    });
    fireEvent.click(await part.findByRole("button", { name: "Describe now" }));
    const dialog = within(await screen.findByRole("dialog", { name: /^Describe now while a full-screen program/ }));
    expect(dialog.getByText(/until the 1 picture you picked is described/)).toBeTruthy();
    fireEvent.click(dialog.getByRole("button", { name: "Describe now" }));
    await vi.waitFor(() => expect(api.describeNow).toHaveBeenCalledWith([260], true));
  });

  it("says why a picture could not be described, and Try again puts it first", async () => {
    const { api, part } = await opened((fake) => {
      captionerInUse(fake);
      fake.descriptions.descriptions.set(260, { ...noDescription(), state: "failed", reason: "cut" });
    });
    expect(await part.findByText("Could not be described")).toBeTruthy();
    expect(part.getByText("the description ran too long and was cut off")).toBeTruthy();
    fireEvent.click(part.getByRole("button", { name: "Try again" }));
    await vi.waitFor(() => expect(api.describeNow).toHaveBeenCalledWith([260], false));
  });

  it("shows an earlier model's description, saying so, until the model in use writes its own", async () => {
    const { part } = await opened((fake) => {
      captionerInUse(fake);
      fake.descriptions.descriptions.set(260, { ...DESCRIBED, current: false, state: "pending" });
    });
    expect(await part.findByText(DESCRIBED.text)).toBeTruthy();
    expect(part.getByText("From an earlier model")).toBeTruthy();
    expect(part.getByText(/the model before$/)).toBeTruthy();
  });

  it("reads the description again once Go says it was written", async () => {
    const { fake, part } = await opened((f) => {
      captionerInUse(f);
      f.descriptions.descriptions.set(260, { ...noDescription(), state: "working" });
    });
    expect(await part.findByText("Being described…")).toBeTruthy();
    fake.descriptions.descriptions.set(260, DESCRIBED);
    fake.descriptionsChanged([260]);
    expect(await part.findByText(DESCRIBED.text)).toBeTruthy();
  });
});
