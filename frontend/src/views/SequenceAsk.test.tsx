// Boards 126 to 128 as drawn, over a fake API in the app on Pictures: Why
// this? on the Sequences tab explains each clue; Rename in its heading
// names the sequence; "Add to a sequence…" adds the pictures to the one
// chosen; "Look for sequences here" says what it found; the Settings line
// says which rules are used and goes back to the starting ones.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { fileRow } from "../test/fakeApi";
import { startedApp } from "../test/app";
import { sequenceOf } from "../test/fakeSequences";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The app with one suggestion, drawn; To sort out once it shows. */
async function drawn() {
  const app = await startedApp();
  app.fake.sequences.sequences = [sequenceOf(1, "knight", [101, 102], fileRow, true)];
  const seq = await import("../sequences");
  const seqlist = await import("../seqlist");
  const tabs = await import("../tabs");
  seq.listen();
  seqlist.listen(tabs.sequencesShown);
  const { App } = await import("./App");
  render(<App />);
  const work = within(await screen.findByRole("region", { name: "To sort out" }));
  return { ...app, seq, work };
}

/** Opens the Sequences tab from the sidebar. */
async function openTab(work: ReturnType<typeof within>): Promise<void> {
  fireEvent.click(await work.findByRole("button", { name: /This might be a sequence/ }));
  await screen.findByRole("heading", { name: "This might be a sequence: knight" });
}

describe("the owner's own questions about sequences", () => {
  it("keeps the answers and the keys at the panel's foot, outside what scrolls with the steps", async () => {
    const { work } = await drawn();
    await openTab(work);
    const steps = document.querySelector(".seqs__steps");
    const keys = steps?.closest(".dupes__group")?.lastElementChild;
    expect(keys?.className).toBe("ap-keys");
    expect(keys?.previousElementSibling?.className).toBe("dupes__actions");
    expect(keys?.previousElementSibling?.previousElementSibling?.contains(steps)).toBe(true);
  });

  it("explains a suggestion's clues from Why this?, and closes", async () => {
    const { api, work } = await drawn();
    await openTab(work);
    fireEvent.click(screen.getByRole("button", { name: "Why this?" }));
    const dialog = within(await screen.findByRole("dialog"));
    await vi.waitFor(() => expect(api.explainSequence).toHaveBeenCalledWith([101, 102]));
    expect(await dialog.findByText("The same colours")).toBeTruthy();
    expect(dialog.getByText("In all")).toBeTruthy();
    expect(dialog.getByText(/Not suggested as steps of one/)).toBeTruthy();
    fireEvent.click(dialog.getByRole("button", { name: "Close" }));
    await vi.waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  });

  it("renames from the heading", async () => {
    const { api, work } = await drawn();
    await openTab(work);
    fireEvent.click(screen.getByRole("button", { name: "Rename" }));
    const dialog = within(await screen.findByRole("dialog"));
    fireEvent.input(dialog.getByRole("textbox"), { target: { value: "knight, final" } });
    fireEvent.click(dialog.getByRole("button", { name: "Rename" }));
    await vi.waitFor(() => expect(api.renameSequence).toHaveBeenCalledWith(1, "knight, final"));
  });

  it("adds pictures to the sequence chosen", async () => {
    const { api, seq } = await drawn();
    seq.askAdd([120]);
    const dialog = within(await screen.findByRole("dialog"));
    fireEvent.click(await dialog.findByText("knight"));
    fireEvent.click(dialog.getByRole("button", { name: "Add to knight" }));
    await vi.waitFor(() => expect(api.addToSequence).toHaveBeenCalledWith(1, [120]));
  });

  it("says what a look found, and shows them", async () => {
    const { fake, seq } = await drawn();
    fake.sequences.look = { suggested: 2, maybe: 1 };
    await seq.lookHere(7);
    expect(await screen.findByText("2 sequences suggested in this folder, 1 of them as Maybe")).toBeTruthy();
  });
});

describe("Settings, sequences", () => {
  it("says the answers are used, on how many and when, and goes back from them", async () => {
    const { api, fake } = await startedApp();
    fake.sequences.learning = {
      yes: 40,
      no: 35,
      needed: 30,
      fittedAt: Date.UTC(2026, 11, 4, 12),
      fittedOn: 75,
      outcome: "used",
      using: "answers",
      use: true,
    };
    const { SequenceSettings } = await import("./SequenceSettings");
    render(<SequenceSettings />);
    expect(await screen.findByText(/^Using your answers, fitted on 75 answers on /)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Go back to the starting rules" }));
    await vi.waitFor(() => expect(api.setSequenceLearning).toHaveBeenCalledWith(false));
    expect(await screen.findByText("Using the starting rules: you went back from your answers.")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Use what your answers teach" })).toBeTruthy();
  });
});
