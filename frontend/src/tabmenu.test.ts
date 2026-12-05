// The menu of a tab (board 148) over a fake API: which commands are greyed,
// and what each does to the tabs.

import { describe, expect, it, vi } from "vitest";
import { controlsOf, pathOf } from "./test/fakeApi";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

/** The app started with three folder tabs, the middle one shown; their ids in order. */
async function started() {
  vi.resetModules();
  controlsOf(vi.mocked(await import("./api"))).reset();
  const s = await import("./state");
  const tabs = await import("./tabs");
  const tm = await import("./tabmenu");
  s.start(tabs.start);
  await vi.waitFor(() => expect(s.location.value).not.toBeNull());
  await tabs.openFolder(pathOf(5), "Art");
  await tabs.openFolder(pathOf(7), "Downloads");
  const [first = 0, middle = 0, last = 0] = tabs.tabs.value.map((t) => t.id);
  await tabs.activate(middle);
  return { tabs, tm, first, middle, last };
}

/** The commands that can run now. */
const usable = (list: readonly { command: string; disabled: boolean }[]): string[] =>
  list.filter((e) => !e.disabled).map((e) => e.command);

describe("a tab's menu", () => {
  it("offers the pin first, then the closes, in one order", async () => {
    const { tm, middle } = await started();
    expect(tm.entries(middle).map((e) => e.command)).toEqual([
      "pin",
      "close",
      "closeOthers",
      "closeLeft",
      "closeRight",
    ]);
    expect(usable(tm.entries(middle))).toHaveLength(5);
  });

  it("greys a side with no tab to close", async () => {
    const { tm, first, last } = await started();
    expect(usable(tm.entries(first))).toEqual(["pin", "close", "closeOthers", "closeRight"]);
    expect(usable(tm.entries(last))).toEqual(["pin", "close", "closeOthers", "closeLeft"]);
  });

  it("offers Unpin on a pinned tab and greys its Close; a pinned neighbour is not a tab to close", async () => {
    const { tm, first, middle } = await started();
    tm.run("pin", first);
    expect(usable(tm.entries(first))).toEqual(["unpin", "closeOthers", "closeRight"]);
    expect(usable(tm.entries(middle))).toEqual(["pin", "close", "closeOthers", "closeRight"]);
    tm.run("unpin", first);
    expect(usable(tm.entries(first))).toContain("close");
  });

  it("runs each command on the tab it was opened on", async () => {
    const { tabs, tm, first, middle, last } = await started();
    tm.run("closeRight", middle);
    expect(tabs.tabs.value.map((t) => t.id)).toEqual([first, middle]);
    tm.run("closeLeft", middle);
    expect(tabs.tabs.value.map((t) => t.id)).toEqual([middle]);
    expect(usable(tm.entries(middle))).toEqual(["pin", "close"]);
    expect(tabs.tabs.value.map((t) => t.id)).not.toContain(last);
    tm.run("close", middle);
    expect(tabs.tabs.value).toHaveLength(1);
    expect(tabs.tabs.value[0]?.id).not.toBe(middle);
  });

  it("opens at a point on a tab, and closes", async () => {
    const { tm, middle } = await started();
    tm.open({ id: middle }, { x: 3, y: 4 });
    expect(tm.menu.value).toEqual({ id: middle, at: { x: 3, y: 4 } });
    tm.close();
    expect(tm.menu.value).toBeNull();
  });
});
