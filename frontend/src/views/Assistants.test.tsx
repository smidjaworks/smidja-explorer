// Settings › Assistants (MCP) and Privacy (boards 105, 106), over a fake
// API: off at first with every part shown, the tag tools disabled while
// Read only, the snippets from smidja.exe's path, a refused call with its
// reason, the banner of a refused attempt, and Privacy's never-send rules.

import { fireEvent, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { controlsOf } from "../test/fakeApi";
import { extensionFixture, PROFILE } from "../test/fakeExtensions";
import { startState } from "../test/fakeAssistants";
import { rejection } from "../test/rejection";
import { openSettingsAt, settingsAt, startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

async function opened() {
  const { api } = await settingsAt("Assistants (MCP)");
  await screen.findByRole("radiogroup", { name: "What assistants may do" });
  return { api, fake: controlsOf(api) };
}

describe("Settings, assistants", () => {
  it("comes after Privacy, off at first, with every part shown", async () => {
    await opened();
    const names = screen.getAllByRole("button").map((b) => b.textContent);
    expect(names.indexOf("Assistants (MCP)")).toBe(names.indexOf("Privacy") + 1);
    expect(screen.getAllByText("Off").length).toBeGreaterThan(0);
    expect(screen.getByText("Claude Code")).toBeTruthy();
    expect(
      screen.getByText(/claude mcp add smidja-explorer -- "C:\\Program Files\\reflib\\smidja.exe" mcp/),
    ).toBeTruthy();
    expect(screen.getByText('Refused: no tag named "kitty"')).toBeTruthy();
  });

  it("sets the access, and keeps the tag tools disabled while Read only", async () => {
    const { api } = await opened();
    fireEvent.click(
      within(screen.getByRole("radiogroup", { name: "What assistants may do" })).getByRole("radio", {
        name: "Read only",
      }),
    );
    expect(api.setAssistantAccess).toHaveBeenCalledWith("read");
    fireEvent.click(screen.getByRole("button", { name: /Tools/ }));
    const add = await screen.findByRole("checkbox", { name: "Add tags" });
    await vi.waitFor(() => expect(add).toHaveProperty("disabled", true));
    expect(screen.getByRole("checkbox", { name: "Search the library" })).toHaveProperty("checked", true);
  });

  it("copies a snippet through Go", async () => {
    const { api } = await opened();
    const desktop = screen.getByLabelText("Claude Desktop: claude_desktop_config.json").closest(".ap-snippet");
    if (!(desktop instanceof HTMLElement)) throw new Error("no snippet");
    fireEvent.click(within(desktop).getByRole("button", { name: "Copy" }));
    expect(api.copySnippet).toHaveBeenCalledWith(expect.stringContaining('"mcpServers"'));
  });

  it("shows a program refused while off, and turns on read only from it", async () => {
    const { api, fake } = await opened();
    fake.assistantRefused("Claude Desktop", Date.now());
    const turnOn = await screen.findByRole("button", { name: "Turn on read only" });
    expect(screen.getByText(/Claude Desktop tried to connect/)).toBeTruthy();
    fireEvent.click(turnOn);
    expect(api.setAssistantAccess).toHaveBeenCalledWith("read");
  });
});

/** A read that fails until it is mended. */
function broken<T>(answer: () => T): { read: () => Promise<T>; mend: () => void } {
  let fails = true;
  return {
    read: async () => {
      if (fails) throw rejection("internal", "store_failed");
      return answer();
    },
    mend: () => (fails = false),
  };
}

describe("a read that fails", () => {
  it("is said in Assistants though the reads beside it work, until Try again reads it", async () => {
    const reading = broken(startState);
    await settingsAt(
      "Assistants (MCP)",
      async (api) => void vi.mocked(api.assistantState).mockImplementation(reading.read),
    );
    const said = await screen.findByText("The state of the assistants could not be read.");
    expect(said).toBeTruthy();
    expect(screen.queryByRole("radiogroup", { name: "What assistants may do" })).toBeNull();
    reading.mend();
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    await screen.findByRole("radiogroup", { name: "What assistants may do" });
    await vi.waitFor(() => expect(screen.queryByText("The state of the assistants could not be read.")).toBeNull());
  });

  it("is said in Privacy, with Try again", async () => {
    const reading = broken(() => ({ folders: [], tags: [], files: 0 }));
    const words = "The never-send lists and what was sent could not be read.";
    await settingsAt("Privacy", async (api) => void vi.mocked(api.neverSend).mockImplementation(reading.read));
    await screen.findByText(words);
    reading.mend();
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    await screen.findByRole("button", { name: "Add a folder" });
    await vi.waitFor(() => expect(screen.queryByText(words)).toBeNull());
  });
});

describe("Settings, privacy", () => {
  it("adds a folder never to send through the dialog", async () => {
    const { api } = await startedApp();
    controlsOf(api).pick("D:\\Refs\\family");
    await openSettingsAt("Privacy");
    fireEvent.click(await screen.findByRole("button", { name: "Add a folder" }));
    await vi.waitFor(() => expect(api.addNeverSendFolder).toHaveBeenCalled());
    await screen.findByText(
      "1 file is never sent. A rule takes effect at the next call; what was sent before stays in each file's sent list.",
    );
  });

  it("says a folder renamed outside the app is not found", async () => {
    const { api } = await startedApp();
    vi.mocked(api.neverSend).mockResolvedValue({
      folders: [
        { path: "D:\\Refs\\family", shown: "Refs\\family", files: 0, missing: true },
        { path: "D:\\Refs\\work", shown: "Refs\\work", files: 7, missing: false },
      ],
      tags: [],
      files: 7,
    });
    await openSettingsAt("Privacy");
    const table = await screen.findByRole("table", { name: "Folders never sent" });
    const [gone, there] = within(table).getAllByRole("row").slice(1);
    expect(gone?.textContent).toBe("Refs\\familyNot found");
    expect(there?.textContent).toBe("Refs\\work7");
  });

  it("counts what extensions were given beside what assistants were sent, by the extension's name (ADR 0072)", async () => {
    const { api } = await startedApp();
    vi.mocked(api.extensionList).mockResolvedValue({
      on: true,
      extensions: [extensionFixture()],
      notice: null,
      profile: PROFILE,
      minLevel: "any",
    });
    vi.mocked(api.sentSummary).mockResolvedValueOnce({
      days: 90,
      most: 2000,
      hosts: [
        { host: "Claude Code", files: 3, extension: false },
        { host: "dead-links", files: 1, extension: true },
      ],
      requests: [],
    });
    await openSettingsAt("Privacy");
    await screen.findByText("3 files to Claude Code, 1 file given to Dead links");
  });

  it("lists every request to the internet with the host that answered and what it got (board 131)", async () => {
    const { api } = await startedApp();
    vi.mocked(api.sentSummary).mockResolvedValueOnce({
      days: 90,
      most: 2000,
      hosts: [],
      requests: [
        { atMs: 2, what: "model_download", host: "huggingface.co", via: "cdn-lfs.hf.co", got: "model.onnx" },
        { atMs: 1, what: "catalogue", host: "example.org", via: "", got: "unreachable" },
      ],
    });
    await openSettingsAt("Privacy");
    await screen.findByText(/in the last 90 days for no file of yours, the newest 2,000 at most:/);
    const table = await screen.findByRole("table", { name: "Requests to the internet" });
    const rows = within(table).getAllByRole("row").slice(1);
    expect(rows[0]?.textContent).toContain("A model's file");
    expect(rows[0]?.textContent).toContain("huggingface.co, answered by cdn-lfs.hf.co");
    expect(rows[0]?.textContent).toContain("model.onnx");
    expect(rows[1]?.textContent).toContain("The list of models");
    expect(rows[1]?.textContent).toContain("Not reached");
  });
});
