// The status bar under every tab and the Queue's sections (board 110), over
// a fake API: the segments, a press that opens the Queue at its section,
// Ctrl+J, and Ctrl+Up and Ctrl+Down between the sections.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { controlsOf } from "../test/fakeApi";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The strip, the queue and the status bar, with the tabs, the state and the background work started. */
async function drawn() {
  vi.resetModules();
  const api = vi.mocked(await import("../api"));
  const fake = controlsOf(api);
  fake.reset();
  const s = await import("../state");
  const tabs = await import("../tabs");
  const jobs = await import("../jobs");
  s.start(tabs.start);
  jobs.start();
  (await import("../queuelines")).start();
  await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(4));
  const { WindowStrip } = await import("./WindowStrip");
  const { Queue } = await import("./Queue");
  const { WindowStatus } = await import("./WindowStatus");
  render(
    <>
      <WindowStrip />
      <Queue />
      <WindowStatus />
    </>,
  );
  return { api, fake, s, tabs };
}

/** The status bar. */
const bar = () => within(screen.getByRole("contentinfo", { name: "Status bar" }));

/** The row of the list marked current. */
const currentRow = (): string | null =>
  screen.getByRole("navigation", { name: "Queue sections" }).querySelector('[aria-current="page"]')?.textContent ??
  null;

describe("the status bar", () => {
  it("says the light work, the worker and the files that failed, with the folder's counts on Browse", async () => {
    const { fake } = await drawn();
    fake.lines(2, [{ kind: "thumbnail", state: "working", done: 380, total: 412, failed: 3 }]);
    expect(await bar().findByRole("button", { name: /Thumbnails and embedded metadata\s*380 of 412/ })).toBeTruthy();
    expect(bar().getByRole("button", { name: /Image engine/ })).toBeTruthy();
    expect(bar().getByRole("button", { name: /3 failed/ })).toBeTruthy();
    expect(bar().getByText(/files?$/)).toBeTruthy();
  });

  it("opens the Queue at a segment's section, its row current, and leaves the folder's counts out there", async () => {
    const { fake, tabs } = await drawn();
    fake.lines(2, [{ kind: "thumbnail", state: "idle", failed: 2 }]);
    fireEvent.click(await bar().findByRole("button", { name: /2 failed/ }));
    await vi.waitFor(() => expect(tabs.queueShown()).toBe(true));
    expect(currentRow()).toContain("Could not be processed");
    expect(
      screen.getByRole("contentinfo", { name: "Status bar" }).querySelector(".ap-statusbar__start")?.textContent,
    ).toBe("");
  });
});

describe("model work given a rest (board 184)", () => {
  it("says until when in the status bar, the Queue's banner and the image engine's facts; Start again restarts", async () => {
    const { api, fake, tabs } = await drawn();
    const { formatTime } = await import("../i18n");
    const until = Date.now() + 15 * 60_000;
    const time = formatTime(until);
    fake.modelsRest(until, 30 * 60_000);
    const engine = await bar().findByRole("button", { name: new RegExp(`model work rests until ${time}`) });
    fireEvent.click(engine);
    await vi.waitFor(() => expect(tabs.queueShown()).toBe(true));
    const banner = screen.getByText(`Model work rests until ${time}`).closest<HTMLElement>(".ap-banner");
    if (!banner) throw new Error("no banner");
    expect(banner.textContent).toContain("stopped 3 times in a few minutes");
    expect(screen.getByText("Ready, model work resting")).toBeTruthy();
    expect(
      screen.getByText(new RegExp(`Resting until ${time}, after 3 stops.*next rest would be 30 min`)),
    ).toBeTruthy();
    fireEvent.click(within(banner).getByRole("button", { name: "Start again" }));
    expect(api.restartWorker).toHaveBeenCalled();
  });

  it("says nothing of a rest that is over", async () => {
    const { fake } = await drawn();
    fake.modelsRest(Date.now() - 1000, 30 * 60_000);
    await vi.waitFor(() => expect(bar().getByRole("button", { name: /Image engine/ })).toBeTruthy());
    expect(bar().queryByRole("button", { name: /model work rests/ })).toBeNull();
  });
});

describe("the Queue's sections", () => {
  it("opens with Ctrl+J and steps through its sections with Ctrl+Down and Ctrl+Up", async () => {
    const { tabs } = await drawn();
    fireEvent.keyDown(window, { key: "j", ctrlKey: true });
    await vi.waitFor(() => expect(tabs.queueShown()).toBe(true));
    const nav = await import("../queuenav");
    nav.reset();
    fireEvent.keyDown(window, { key: "ArrowDown", ctrlKey: true });
    await vi.waitFor(() => expect(currentRow()).toContain("Now"));
    fireEvent.keyDown(window, { key: "ArrowUp", ctrlKey: true });
    await vi.waitFor(() => expect(currentRow()).toContain("Summary"));
  });

  it("jumps to a section from its row", async () => {
    const { tabs } = await drawn();
    tabs.openQueue();
    await vi.waitFor(() => expect(tabs.queueShown()).toBe(true));
    fireEvent.click(await screen.findByRole("button", { name: /Recent activity/ }));
    await vi.waitFor(() => expect(currentRow()).toContain("Recent activity"));
  });
});
