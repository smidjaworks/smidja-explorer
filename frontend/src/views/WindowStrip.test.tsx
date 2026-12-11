// The top of the window, one row of the mark, the tabs, the pills, Tools and the window's buttons (board 180), over a fake API.

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { controlsOf } from "../test/fakeApi";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

async function drawn() {
  vi.resetModules();
  const api = vi.mocked(await import("../api"));
  controlsOf(api).reset();
  const s = await import("../state");
  const tabs = await import("../tabs");
  const { WindowStrip } = await import("./WindowStrip");
  s.start(tabs.start);
  await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(4));
  render(<WindowStrip />);
  return { api, s, tabs };
}

describe("the strip at the top of the window", () => {
  it("names the open folder in its tab, and the settings in theirs", async () => {
    const { tabs } = await drawn();
    expect(screen.getByRole("tab", { name: "Pictures" })).toBeTruthy();
    tabs.openSettings();
    expect(await screen.findByRole("tab", { name: "Settings" })).toBeTruthy();
    expect(screen.getByRole("tab", { name: "Pictures" })).toBeTruthy();
  });

  it("opens a tab with its plus button and with Ctrl+T, and closes it with Ctrl+W", async () => {
    const { s } = await drawn();
    fireEvent.click(screen.getByRole("button", { name: "New tab" }));
    expect(await screen.findAllByRole("tab", { name: "Pictures" })).toHaveLength(2);
    fireEvent.keyDown(window, { key: "t", ctrlKey: true });
    expect(await screen.findAllByRole("tab", { name: "Pictures" })).toHaveLength(3);
    fireEvent.keyDown(window, { key: "w", ctrlKey: true });
    await vi.waitFor(() => expect(screen.getAllByRole("tab")).toHaveLength(2));
    await vi.waitFor(() => expect(s.busy.value).toBe(false));
  });

  it("leaves the tab keys alone while the keyboard help is open", async () => {
    await drawn();
    const help = await import("../keyhelp");
    help.show();
    fireEvent.keyDown(window, { key: "t", ctrlKey: true });
    expect(screen.getAllByRole("tab")).toHaveLength(1);
    help.hide();
    fireEvent.keyDown(window, { key: "t", ctrlKey: true });
    expect(await screen.findAllByRole("tab", { name: "Pictures" })).toHaveLength(2);
  });

  it("leaves the tab keys alone while any dialog is open, one no list names included", async () => {
    await drawn();
    const { Dialog } = await import("../ui");
    const question = render(<Dialog title="Any question" cancel="Cancel" />);
    fireEvent.keyDown(window, { key: "t", ctrlKey: true });
    expect(screen.getAllByRole("tab")).toHaveLength(1);
    question.unmount();
    fireEvent.keyDown(window, { key: "t", ctrlKey: true });
    expect(await screen.findAllByRole("tab", { name: "Pictures" })).toHaveLength(2);
  });

  it("closes the active tab with its close button, and shows another with a click", async () => {
    const { s, tabs } = await drawn();
    tabs.openSettings();
    await screen.findByRole("tab", { name: "Settings", selected: true });
    expect(screen.getAllByRole("button", { name: /^Close / })).toHaveLength(2);
    fireEvent.click(screen.getByRole("button", { name: "Close Settings" }));
    await vi.waitFor(() => expect(screen.getAllByRole("tab")).toHaveLength(1));
    tabs.openSettings();
    await screen.findByRole("tab", { name: "Settings", selected: true });
    fireEvent.click(await screen.findByRole("tab", { name: "Pictures" }));
    await vi.waitFor(() => expect(tabs.activeTab()?.kind).toBe("folder"));
    await vi.waitFor(() => expect(s.busy.value).toBe(false));
  });

  it("closes a tab that is not the active one with a middle click, leaving the active one", async () => {
    const { tabs } = await drawn();
    tabs.openSettings();
    await screen.findByRole("tab", { name: "Settings", selected: true });
    const pictures = screen.getByRole("tab", { name: "Pictures" });
    fireEvent(pictures, new MouseEvent("auxclick", { button: 1, bubbles: true, cancelable: true }));
    await vi.waitFor(() => expect(screen.getAllByRole("tab")).toHaveLength(1));
    expect(tabs.activeTab()?.kind).toBe("settings");
  });

  it("has the window's three buttons, marked for the system", async () => {
    const { api } = await drawn();
    const min = screen.getByRole("button", { name: "Minimise" });
    const max = screen.getByRole("button", { name: "Maximise" });
    const close = screen.getByRole("button", { name: "Close" });
    expect(min.classList.contains("ap-titlebar__btn--min")).toBe(true);
    expect(max.classList.contains("ap-titlebar__btn--max")).toBe(true);
    expect(close.classList.contains("ap-titlebar__btn--close")).toBe(true);
    fireEvent.click(min);
    fireEvent.click(max);
    fireEvent.click(close);
    expect(api.minimiseWindow).toHaveBeenCalledOnce();
    expect(api.toggleMaximiseWindow).toHaveBeenCalledOnce();
    expect(api.closeWindow).toHaveBeenCalledOnce();
  });

  it("puts the mark, the tabs, the pills and Tools in one row, the mark named for the app and no name beside it (board 180)", async () => {
    await drawn();
    const bar = screen.getByRole("banner", { name: "Window" });
    expect(bar.classList.contains("ap-titlebar--tabs")).toBe(true);
    expect(bar.contains(screen.getByRole("tablist"))).toBe(true);
    expect(bar.contains(screen.getByRole("button", { name: "New tab" }))).toBe(true);
    expect(bar.contains(screen.getByRole("button", { name: "Tools" }))).toBe(true);
    const mark = screen.getByRole("img", { name: "smidja explorer" });
    expect(bar.contains(mark)).toBe(true);
    expect(mark.closest("[title]")?.getAttribute("title")).toBe("smidja explorer");
    expect(bar.querySelector(".ap-wordmark__name")).toBeNull();
    expect(document.querySelector(".tab-row")).toBeNull();
  });

  it("keeps the empty part that drags after the tabs, however many there are, and the pills and Tools in their own area", async () => {
    const { tabs } = await drawn();
    for (let i = 0; i < 14; i++) tabs.newTab();
    await vi.waitFor(() => expect(screen.getAllByRole("tab")).toHaveLength(15));
    const bar = screen.getByRole("banner", { name: "Window" });
    const parts = [...bar.children].map((el) => el.className);
    expect(parts).toEqual([
      "ap-titlebar__brand ap-titlebar__brand--mark",
      "ap-titlebar__tabs",
      "ap-titlebar__drag",
      "ap-titlebar__end",
      "ap-titlebar__buttons",
    ]);
    const end = bar.querySelector(".ap-titlebar__end");
    expect(end?.firstElementChild?.className).toBe("ap-titlebar__fill");
    expect(end?.contains(screen.getByRole("button", { name: "Tools" }))).toBe(true);
  });

  it("names the maximise button Restore while the window is maximised", async () => {
    const { api } = await drawn();
    api.isWindowMaximised.mockResolvedValue(true);
    window.dispatchEvent(new Event("resize"));
    const restore = await screen.findByRole("button", { name: "Restore" });
    expect(restore.querySelectorAll("svg path")).toHaveLength(2);
    api.isWindowMaximised.mockResolvedValue(false);
    window.dispatchEvent(new Event("resize"));
    const maximise = await screen.findByRole("button", { name: "Maximise" });
    expect(maximise.querySelectorAll("svg path")).toHaveLength(1);
  });

  it("reads the window's state again after its maximise button, without waiting for a resize", async () => {
    const { api } = await drawn();
    api.isWindowMaximised.mockResolvedValue(true);
    fireEvent.click(screen.getByRole("button", { name: "Maximise" }));
    expect(await screen.findByRole("button", { name: "Restore" })).toBeTruthy();
    expect(api.toggleMaximiseWindow).toHaveBeenCalledOnce();
  });

  it("lists every tool in the Tools menu with its key, and opens the one chosen (board 130)", async () => {
    await drawn();
    fireEvent.click(screen.getByRole("button", { name: "Tools" }));
    const menu = await screen.findByRole("menu", { name: "Open a tool" });
    const items = [...menu.querySelectorAll('[role="menuitem"]')].map((i) => i.textContent);
    expect(items).toEqual([
      "ReviewCtrl Shift R",
      "DescriptionsCtrl Shift D",
      "Tag managerCtrl Shift T",
      "DuplicatesCtrl Shift U",
      "Look-alikes",
      "People",
      "Sequences",
      "Batches",
      "QueueCtrl J",
      "HistoryCtrl H",
      "File log",
      "Missing files",
      "ExtensionsCtrl Shift X",
      "Models",
      "SettingsCtrl ,",
      "Keyboard shortcuts?",
    ]);
    fireEvent.click(screen.getByRole("menuitem", { name: /Duplicates/ }));
    expect(await screen.findByRole("tab", { name: "Duplicates" })).toBeTruthy();
  });

  it("opens the keyboard help from the Tools menu", async () => {
    await drawn();
    const help = await import("../keyhelp");
    fireEvent.click(screen.getByRole("button", { name: "Tools" }));
    fireEvent.click(await screen.findByRole("menuitem", { name: /Keyboard shortcuts/ }));
    expect(help.open.value).toBe(true);
    help.hide();
  });

  it("opens Review with Ctrl+Shift+R and History with Ctrl+H (board 130)", async () => {
    await drawn();
    fireEvent.keyDown(window, { key: "R", ctrlKey: true, shiftKey: true });
    expect(await screen.findByRole("tab", { name: "Review" })).toBeTruthy();
    fireEvent.keyDown(window, { key: "h", ctrlKey: true });
    expect(await screen.findByRole("tab", { name: "History" })).toBeTruthy();
  });

  it("opens Extensions with Ctrl+Shift+X and from Tools, once (board 223)", async () => {
    const { tabs } = await drawn();
    fireEvent.keyDown(window, { key: "X", ctrlKey: true, shiftKey: true });
    expect(await screen.findByRole("tab", { name: "Extensions", selected: true })).toBeTruthy();
    tabs.openSettings();
    fireEvent.click(screen.getByRole("button", { name: "Tools" }));
    fireEvent.click(await screen.findByRole("menuitem", { name: /^Extensions/ }));
    expect(await screen.findByRole("tab", { name: "Extensions", selected: true })).toBeTruthy();
    expect(screen.getAllByRole("tab", { name: "Extensions" })).toHaveLength(1);
  });
});
