// Asking for descriptions (board 97) over a fake API: the question before
// a folder, its boxes planning again, the toast after; over 100 picked
// pictures asking first and fewer going at once; the Queue's "Asked for"
// with Cancel; the whole-library switch in Settings, off at first.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { DescribeAsk as Ask } from "../api";
import { freshApi } from "../test/app";
import { modelOf, modelsStateOf } from "../test/fakeModels";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

/** The question drawn, a description model in use. */
async function drawn() {
  const { api, fake } = await freshApi();
  const qwen = modelOf({ id: "qwen", name: "Qwen", roles: ["captioner:image"], state: "ready" });
  fake.models.state = modelsStateOf([{ ...qwen, active: ["captioner:image"] }]);
  await (await import("../models")).load();
  const ask = await import("../describeask");
  const notice = await import("../notice");
  const { DescribeAsk } = await import("./DescribeAsk");
  render(<DescribeAsk />);
  return { api, fake, ask, notice };
}

describe("DescribeAsk", () => {
  it("asks before a folder with its count and time; a box plans again; yes asks and says so", async () => {
    const { api, fake, ask, notice } = await drawn();
    fake.descriptions.plan = { pictures: 2410, described: 1180, seconds: 1260, name: "D:\\Refs\\Armor" };
    ask.askFolder(7);
    const question = await screen.findByRole("dialog", { name: "Describe the pictures in Armor?" });
    expect(await within(question).findByText(/2,410 pictures in D:\\Refs\\Armor and its subfolders/)).toBeTruthy();
    expect(within(question).getByRole("checkbox", { name: "With its subfolders" })).toBeTruthy();
    fireEvent.click(within(question).getByRole("checkbox", { name: "Describe new pictures added to it later" }));
    await vi.waitFor(() =>
      expect(api.describePlan).toHaveBeenLastCalledWith(expect.objectContaining({ follow: true })),
    );
    fireEvent.click(await within(question).findByRole("button", { name: "Describe 1,230 pictures" }));
    await vi.waitFor(() =>
      expect(api.describeAsk).toHaveBeenCalledWith(expect.objectContaining({ kind: "dir", dir: 7, below: true })),
    );
    await vi.waitFor(() =>
      expect(notice.notice.value).toEqual({ kind: "asked", count: 1230, already: 1180, name: "D:\\Refs\\Armor" }),
    );
  });

  it("asks first over 100 picked pictures; fewer go at once", async () => {
    const { api } = await drawn();
    const describing = await import("../describing");
    await describing.describeNow([1, 2, 3]);
    expect(api.describeNow).toHaveBeenCalledWith([1, 2, 3], false);
    await describing.describeNow(Array.from({ length: 101 }, (_, i) => i + 1));
    expect(await screen.findByRole("dialog", { name: "Describe 101 pictures?" })).toBeTruthy();
    expect(api.describeNow).toHaveBeenCalledTimes(1);
  });
});

const askOf = (part: Partial<Ask>): Ask => ({
  id: 1,
  scope: {
    kind: "dir",
    files: [],
    dir: 7,
    below: true,
    tag: 0,
    suggested: false,
    again: false,
    follow: false,
    pastHolds: false,
  },
  name: "D:\\Refs\\Armor",
  askedMs: Date.UTC(2026, 11, 3, 21, 48),
  total: 1230,
  done: 0,
  failed: 0,
  seconds: 1260,
  state: "waiting",
  ...part,
});

describe("QueueAsks", () => {
  it("lists each ask in order with its state, and Cancel takes one out", async () => {
    const { api, fake } = await freshApi();
    fake.descriptions.asks = [
      askOf({ id: 1, scope: { ...askOf({}).scope, kind: "files" }, name: "", total: 380, done: 36, state: "working" }),
      askOf({ id: 2 }),
    ];
    const { QueueAsks } = await import("./QueueAsks");
    render(<QueueAsks />);
    const table = await screen
      .findByRole("table", { name: "Asked for" })
      .catch(() => screen.findByRole("grid", { name: "Asked for" }));
    expect(within(table).getByText("380 pictures you picked")).toBeTruthy();
    expect(within(table).getByText("D:\\Refs\\Armor and its subfolders")).toBeTruthy();
    expect(within(table).getByText("Waiting its turn")).toBeTruthy();
    fireEvent.click(within(table).getAllByRole("button", { name: "Cancel" })[1] ?? table);
    await vi.waitFor(() => expect(api.cancelAsk).toHaveBeenCalledWith(2));
    await vi.waitFor(() => expect(screen.queryByText("D:\\Refs\\Armor and its subfolders")).toBeNull());
  });
});

describe("DescribeLibrary", () => {
  it("is off at first, says what on would take, and turns on", async () => {
    const { api, fake } = await freshApi();
    fake.descriptions.library = { on: false, described: 12076, images: 148212, seconds: 136800, reason: "" };
    const { DescribeLibrary } = await import("./DescribeLibrary");
    render(<DescribeLibrary />);
    const toggle = await screen.findByRole("switch", { name: "Describe the whole library in the background" });
    expect(toggle.getAttribute("aria-checked")).toBe("false");
    expect(await screen.findByText(/^Off, only what you ask for is described/)).toBeTruthy();
    fireEvent.click(toggle);
    await vi.waitFor(() => expect(api.setDescribeLibrary).toHaveBeenCalledWith(true));
    expect(await screen.findByText(/^12,076 of 148,212 described/)).toBeTruthy();
  });

  it("is greyed without a description model, with no Open Models: it is in the model's card (board 162)", async () => {
    const { fake } = await freshApi();
    fake.descriptions.library = { on: false, described: 0, images: 10, seconds: 0, reason: "no_description_model" };
    const { DescribeLibrary } = await import("./DescribeLibrary");
    render(<DescribeLibrary />);
    expect(await screen.findByText("Needs a description model.")).toBeTruthy();
    const toggle = screen.getByRole("switch", { name: "Describe the whole library in the background" });
    expect(toggle.hasAttribute("disabled")).toBe(true);
    expect(screen.queryByRole("button", { name: "Open Models" })).toBeNull();
  });
});
