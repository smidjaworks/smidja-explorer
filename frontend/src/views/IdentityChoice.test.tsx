// A file that came back matching several missing files (board 36), over a
// fake API: the banner over the missing files, the question, and the two
// answers, after which the next file is asked about.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { IdentityChoice, MissingFile } from "../api";
import { startedApp } from "../test/app";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

const DAY = 24 * 3600 * 1000;
const front = (id: number, dir: string): MissingFile => ({
  id,
  name: "armor-front.png",
  dirPath: dir,
  size: 2048,
  seenMs: DAY,
  missingMs: DAY,
  away: "",
});
const choices: IdentityChoice[] = [
  {
    file: {
      id: 700,
      name: "armor-front.png",
      dirPath: "D:\\Refs\\Armor\\2026",
      size: 2516582,
      seenMs: 0,
      missingMs: 0,
      away: "",
    },
    candidates: [front(501, "D:\\Refs\\Armor"), front(502, "D:\\Refs\\Old\\Armor")],
  },
  {
    file: { id: 701, name: "back.png", dirPath: "D:\\Refs", size: 10, seenMs: 0, missingMs: 0, away: "" },
    candidates: [front(503, "D:\\X")],
  },
];

/** The missing files shown, with two files waiting for a choice. */
async function shown() {
  const st = await startedApp();
  st.fake.lost([front(501, "D:\\Refs\\Armor"), front(502, "D:\\Refs\\Old\\Armor"), front(503, "D:\\X")]);
  st.fake.sources.choices = [...choices];
  const missing = await import("../missing");
  missing.listen();
  const { Folder } = await import("./Folder");
  render(<Folder />);
  missing.show();
  return st;
}

describe("a file that came back", () => {
  it("is counted in a banner over the missing files, and Choose asks which it is", async () => {
    await shown();
    const banner = await screen.findByText(/2 files came back that match more than one missing file/);
    expect(banner).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Choose" }));
    const question = within(await screen.findByRole("region", { name: "Which missing file is this?" }));
    expect(question.getByText("D:\\Refs\\Armor\\2026\\armor-front.png · 2.4 MB")).toBeTruthy();
    expect(question.getByText("Missing since")).toBeTruthy();
    expect(question.getByText("D:\\Refs\\Old\\Armor")).toBeTruthy();
  });

  it("takes the row selected, then asks about the next", async () => {
    const { api } = await shown();
    fireEvent.click(await screen.findByRole("button", { name: "Choose" }));
    const question = within(await screen.findByRole("region", { name: "Which missing file is this?" }));
    fireEvent.click(question.getByText("D:\\Refs\\Old\\Armor"));
    fireEvent.click(question.getByRole("button", { name: "It is the selected one" }));
    await vi.waitFor(() => expect(api.resolveIdentityChoice).toHaveBeenCalledWith(700, 502));
    expect(await screen.findByText("back.png")).toBeTruthy();
  });

  it("offers the candidates as one choice, moved with the arrow keys and holding the focus", async () => {
    await shown();
    fireEvent.click(await screen.findByRole("button", { name: "Choose" }));
    const group = within(await screen.findByRole("grid", { name: "Which missing file is this?" }));
    const [, first, second] = group.getAllByRole("row");
    if (!first || !second) throw new Error("no candidates");
    expect(first.getAttribute("aria-selected")).toBe("true");
    expect(second.getAttribute("aria-selected")).toBe("false");
    const head = document.querySelectorAll(".identity__candidates [role='columnheader']");
    expect([...head].map((h) => h.textContent)).toEqual(["Name", "Folder", "Missing since"]);
    await vi.waitFor(() => expect(document.activeElement).toBe(first));
    fireEvent.keyDown(first, { key: "ArrowDown" });
    await vi.waitFor(() => expect(second.getAttribute("aria-selected")).toBe("true"));
    expect(document.activeElement).toBe(second);
    expect(second.tabIndex).toBe(0);
    expect(first.tabIndex).toBe(-1);
  });

  it("keeps the focus near the question when the last one is answered", async () => {
    const { fake } = await shown();
    fake.sources.choices = choices.slice(0, 1);
    const identity = await import("../identity");
    await identity.load();
    fireEvent.click(await screen.findByRole("button", { name: "Choose" }));
    fireEvent.click(await screen.findByRole("button", { name: "None of these: keep it as a new file" }));
    await vi.waitFor(() => expect(screen.queryByRole("region", { name: "Which missing file is this?" })).toBeNull());
    await vi.waitFor(() => expect(document.activeElement).not.toBe(document.body));
    expect(document.activeElement?.isConnected).toBe(true);
  });

  it("stays a new file with None of these, and the question goes with the last", async () => {
    const { api, fake } = await shown();
    fake.sources.choices = choices.slice(0, 1);
    const identity = await import("../identity");
    await identity.load();
    fireEvent.click(await screen.findByRole("button", { name: "Choose" }));
    fireEvent.click(await screen.findByRole("button", { name: "None of these: keep it as a new file" }));
    await vi.waitFor(() => expect(api.resolveIdentityChoice).toHaveBeenCalledWith(700, 0));
    await vi.waitFor(() => expect(screen.queryByRole("region", { name: "Which missing file is this?" })).toBeNull());
    expect(screen.queryByRole("button", { name: "Choose" })).toBeNull();
  });

  it("takes one answer at a time, off while it is stored", async () => {
    const { api } = await shown();
    let stored: () => void = () => undefined;
    api.resolveIdentityChoice.mockImplementationOnce(() => new Promise((done) => (stored = done)));
    fireEvent.click(await screen.findByRole("button", { name: "Choose" }));
    const none = await screen.findByRole("button", { name: "None of these: keep it as a new file" });
    fireEvent.click(none);
    fireEvent.click(none);
    await vi.waitFor(() => expect(none).toHaveProperty("disabled", true));
    expect(screen.getByRole("button", { name: "It is the selected one" })).toHaveProperty("disabled", true);
    expect(api.resolveIdentityChoice).toHaveBeenCalledTimes(1);
    stored();
    await vi.waitFor(() => expect(none).toHaveProperty("disabled", false));
  });

  it("takes no answer from the second click of a double click", async () => {
    const { api } = await shown();
    fireEvent.click(await screen.findByRole("button", { name: "Choose" }));
    const none = await screen.findByRole("button", { name: "None of these: keep it as a new file" });
    fireEvent.click(none, { detail: 2 });
    expect(api.resolveIdentityChoice).not.toHaveBeenCalled();
    fireEvent.click(none, { detail: 1 });
    await vi.waitFor(() => expect(api.resolveIdentityChoice).toHaveBeenCalledTimes(1));
  });
});
