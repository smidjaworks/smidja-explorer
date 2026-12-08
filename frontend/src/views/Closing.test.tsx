// The app in the tray (board 33) over a fake API: the tray's text sent at
// Boot, the questions Go asks before the window goes or the app ends, Ctrl+Q,
// "Show what failed", and the two rows of Settings › Window and tray.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { transferOf } from "../test/fakeApi";
import { exchangeOf } from "../test/fakeExchange";
import { openSettingsAt, startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The started app with the tray's part listening, as app.tsx starts it, and the questions drawn. */
async function drawn(atBoot: string[] = []) {
  const started = await startedApp(async () => undefined);
  const { api, fake } = started;
  fake.askAtBoot(atBoot);
  const closing = await import("../closing");
  closing.listen();
  closing.booted(await api.boot());
  const { CloseDialog, QuitDialog } = await import("./ClosingDialogs");
  render(
    <>
      <CloseDialog />
      <QuitDialog />
    </>,
  );
  return { ...started, closing };
}

describe("the tray's text", () => {
  it("is sent at Boot from the catalogue, the counts left for Go", async () => {
    const { api } = await drawn();
    await vi.waitFor(() => expect(api.setTray).toHaveBeenCalled());
    const text = api.setTray.mock.calls[0]?.[0];
    expect(text).toMatchObject({
      locale: "en",
      title: "smidja explorer",
      open: "Open smidja explorer",
      showFailed: "Show what failed",
      pause: "Pause background work",
      resume: "Resume background work",
      quit: "Quit",
    });
    expect(text?.lines?.["failed"]).toEqual({ one: "{count} file failed", other: "{count} files failed" });
    expect(text?.lines?.["held.game"]).toEqual({ other: "Held: a full-screen program is in front" });
    expect(Object.keys(text?.lines ?? {})).toHaveLength(10);
  });
});

describe("the first close", () => {
  it("keeps the app running with Keep running, and remembers Don't ask again", async () => {
    const { api, fake } = await drawn();
    fake.ask("ask_close");
    expect(await screen.findByRole("dialog", { name: "smidja explorer keeps running in the tray" })).toBeTruthy();
    fireEvent.click(screen.getByRole("checkbox", { name: "Don't ask again" }));
    fireEvent.click(screen.getByRole("button", { name: "Keep running" }));
    await vi.waitFor(() => expect(api.answerClose).toHaveBeenCalledWith(true, true));
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("keeps running on Enter and on Escape, and quits with Quit instead", async () => {
    const { api, fake } = await drawn();
    fake.ask("ask_close");
    fireEvent.keyDown(await screen.findByRole("checkbox", { name: "Don't ask again" }), { key: "Enter" });
    await vi.waitFor(() => expect(api.answerClose).toHaveBeenLastCalledWith(true, false));
    fake.ask("ask_close");
    fireEvent(await screen.findByRole("dialog"), new Event("cancel", { cancelable: true }));
    await vi.waitFor(() => expect(api.answerClose).toHaveBeenCalledTimes(2));
    expect(api.answerClose).toHaveBeenLastCalledWith(true, false);
    fake.ask("ask_close");
    fireEvent.click(await screen.findByRole("button", { name: "Quit instead" }));
    await vi.waitFor(() => expect(api.answerClose).toHaveBeenLastCalledWith(false, false));
  });
});

describe("quitting while a copy runs", () => {
  it("names how far the copy is; Keep running leaves it, Quit ends the app", async () => {
    const { api, fake } = await drawn();
    const transfers = await import("../transfers");
    transfers.take(transferOf({ id: 1, phase: "running", op: "copy", files: 140, filesDone: 62 }));
    fake.ask("ask_quit");
    expect(await screen.findByRole("dialog", { name: "Quit while 62 of 140 files are being copied?" })).toBeTruthy();
    expect(screen.getByText(/The copy stops after the file it is on/)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Keep running" }));
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(api.quitNow).not.toHaveBeenCalled();
    fake.ask("ask_quit");
    fireEvent.click(await screen.findByRole("button", { name: "Quit" }));
    await vi.waitFor(() => expect(api.quitNow).toHaveBeenCalled());
  });

  it("names an export that runs and how far it is", async () => {
    const { api, fake } = await drawn();
    const ex = await import("../exchange");
    ex.take(exchangeOf({ id: 4, rev: 1, kind: "export", state: "writing", done: 50, total: 200 }));
    fake.ask("ask_quit");
    expect(
      await screen.findByRole("dialog", { name: "Quit while the library is being exported (25% done)?" }),
    ).toBeTruthy();
    expect(screen.getByText(/The export stops and leaves no file/)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Keep running" }));
    expect(api.quitNow).not.toHaveBeenCalled();
    ex.now.value = null;
  });

  it("quits without a question when the copy ended before it was asked", async () => {
    const { api } = await drawn(["ask_quit"]);
    await vi.waitFor(() => expect(api.quitNow).toHaveBeenCalled());
    expect(screen.queryByRole("dialog")).toBeNull();
  });
});

describe("the queue from the tray", () => {
  it("opens the queue asked for before Boot, and tells Go it was seen", async () => {
    const { api } = await drawn(["show_queue"]);
    const tabs = await import("../tabs");
    await vi.waitFor(() => expect(tabs.activeTab()?.kind).toBe("queue"));
    expect(api.queueSeen).toHaveBeenCalled();
  });
});

describe("Ctrl+Q", () => {
  it("asks Go to quit, from the strip's keys", async () => {
    const { api } = await drawn();
    const { WindowStrip } = await import("./WindowStrip");
    render(<WindowStrip />);
    fireEvent.keyDown(window, { key: "q", ctrlKey: true });
    await vi.waitFor(() => expect(api.quit).toHaveBeenCalled());
  });
});

describe("Settings, window and tray (board 162)", () => {
  it("keeps running in the tray until Quit is chosen", async () => {
    const { api } = await startedApp();
    await openSettingsAt("Window and tray");
    const group = await screen.findByRole("radiogroup", { name: "When the window is closed" });
    const choice = (name: string): HTMLElement => within(group).getByRole("radio", { name });
    expect(choice("Keep running in the tray").getAttribute("aria-checked")).toBe("true");
    fireEvent.click(choice("Quit"));
    await vi.waitFor(() =>
      expect(api.saveSettings).toHaveBeenLastCalledWith(expect.objectContaining({ closeAction: "quit" })),
    );
    await vi.waitFor(() => expect(choice("Quit").getAttribute("aria-checked")).toBe("true"));
  });

  it("starts with Windows only once ticked, through its own call", async () => {
    const { api } = await startedApp();
    await openSettingsAt("Window and tray");
    const box = await screen.findByRole("checkbox", { name: "Start with Windows, in the tray" });
    expect(box instanceof HTMLInputElement && box.checked).toBe(false);
    fireEvent.click(box);
    await vi.waitFor(() => expect(api.setStartWithWindows).toHaveBeenCalledWith(true));
    await vi.waitFor(() => expect(box instanceof HTMLInputElement && box.checked).toBe(true));
    expect(api.saveSettings).not.toHaveBeenCalled();
  });
});
