// Settings as one tab with one pattern (boards 98, 102 and 103), over a
// fake API: the section list in groups with no Back bar, the sub-page of
// Models with its crumbs, Settings › Viewer and Settings › Sidebar with
// their parts in order, folds, hidden ones and defaults, and a sidebar
// heading's menu.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { settingsAt, startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The names of a list's rows, in order. */
const rowNames = (list: HTMLElement): string[] =>
  [...list.querySelectorAll(".ap-reorder__press .ap-row__label")].map((el) => el.textContent ?? "");

describe("the settings' tab (board 98)", () => {
  it("lists its sections in four groups, with no Back bar: it closes like a tab", async () => {
    const app = await startedApp();
    const tabs = await import("../tabs");
    tabs.start(app.boot.info.value);
    const { App } = await import("./App");
    render(<App />);
    tabs.openSettingsAt("viewer");
    const nav = within(await screen.findByRole("navigation", { name: "Sections of the settings" }));
    const groups = nav.getAllByRole("heading").map((h) => h.textContent);
    expect(groups).toEqual(["Library", "Models and work", "Data", "App"]);
    expect(nav.getByRole("button", { name: "Viewer" }).getAttribute("aria-current")).toBe("page");
    const tab = screen.getByRole("navigation", { name: "Sections of the settings" }).closest<HTMLElement>(".settings");
    expect(within(tab ?? document.body).queryByRole("button", { name: "Back" })).toBeNull();
    tabs.closeSettings();
    expect(tabs.activeTab()?.kind).toBe("folder");
  });

  it("opens Compare the taggers as a sub-page of Models, back by a crumb or Backspace", async () => {
    await startedApp();
    const tabs = await import("../tabs");
    const set = await import("../settings");
    const { App } = await import("./App");
    render(<App />);
    tabs.openCompare();
    const crumbs = within(await screen.findByRole("navigation", { name: "Where in the settings" }));
    expect(crumbs.getAllByRole("button").map((b) => b.textContent)).toEqual(["Settings", "Models", "Compare taggers"]);
    fireEvent.click(crumbs.getByRole("button", { name: "Models" }));
    expect(set.subpage.value).toBeNull();
    tabs.openCompare();
    await screen.findByRole("navigation", { name: "Where in the settings" });
    fireEvent.keyDown(window, { key: "Backspace" });
    expect(set.subpage.value).toBeNull();
    expect(set.section.value).toBe("models");
  });
});

describe("Settings › Viewer (board 102)", () => {
  it("lists the parts in order, each fold the viewer's own, and hides and shows one again at the end", async () => {
    const { api } = await settingsAt("Viewer");
    const list = await screen.findByRole("list", { name: "The panel's parts" });
    expect(rowNames(list)).toEqual([
      "File",
      "View",
      "Metadata",
      "Location",
      "Description",
      "Source",
      "Sequence",
      "Files in this group",
      "Tags",
      "Faces",
      "Collections",
      "Colours",
      "Note",
    ]);
    fireEvent.click(within(list).getByRole("button", { name: "How Source opens" }));
    fireEvent.click(await screen.findByRole("menuitemradio", { name: "Open at first" }));
    await vi.waitFor(() => expect(api.savePanel).toHaveBeenLastCalledWith(expect.objectContaining({ source: true })));
    fireEvent.click(within(list).getByRole("button", { name: "Hide File" }));
    await vi.waitFor(() => expect(rowNames(list)).not.toContain("File"));
    await vi.waitFor(() =>
      expect(api.savePanel).toHaveBeenLastCalledWith(expect.objectContaining({ hidden: ["file"] })),
    );
    fireEvent.click(screen.getByRole("checkbox", { name: "File" }));
    await vi.waitFor(() => expect(rowNames(list).at(-1)).toBe("File"));
    await vi.waitFor(() => expect(api.savePanel).toHaveBeenLastCalledWith(expect.objectContaining({ hidden: [] })));
  });

  it("turns the navigator, and puts everything back to the defaults", async () => {
    const { api } = await settingsAt("Viewer");
    const navigator = await screen.findByRole("switch", { name: /Show the navigator/ });
    fireEvent.click(navigator);
    await vi.waitFor(() => expect(navigator.getAttribute("aria-checked")).toBe("false"));
    fireEvent.click(screen.getByRole("button", { name: "Hide Tags" }));
    fireEvent.click(screen.getByRole("button", { name: "Back to the defaults" }));
    await vi.waitFor(() =>
      expect(api.savePanel).toHaveBeenLastCalledWith(
        expect.objectContaining({ order: [], hidden: [], navigator: true, file: true, source: false, tags: true }),
      ),
    );
  });
});

describe("Settings › Sidebar and a heading's menu (board 103)", () => {
  it("lists the sections in order, hides one with its cross, and folds one as its heading does", async () => {
    const { api } = await settingsAt("Sidebar");
    const list = await screen.findByRole("list", { name: "The sidebar's sections" });
    expect(rowNames(list)[0]).toBe("Pinned");
    expect(rowNames(list)).toHaveLength(12);
    expect(rowNames(list).slice(3, 5)).toEqual(["To sort out", "In the pictures"]);
    expect(within(list).getByText("While faces or descriptions are in use")).toBeTruthy();
    fireEvent.click(within(list).getByRole("button", { name: "Hide This PC" }));
    await vi.waitFor(() => expect(api.saveSidebarHidden).toHaveBeenLastCalledWith(["pc"]));
    expect(screen.getByRole("checkbox", { name: "This PC" })).toBeTruthy();
    fireEvent.click(within(list).getByRole("button", { name: "How Medium opens" }));
    fireEvent.click(await screen.findByRole("menuitemradio", { name: "Folded" }));
    await vi.waitFor(() => expect(api.saveFolded).toHaveBeenLastCalledWith(["medium"]));
  });

  it("moves, hides and shows a section from its heading's menu, and opens Settings › Sidebar", async () => {
    const { api } = await startedApp();
    const tabs = await import("../tabs");
    const set = await import("../settings");
    const { Sidebar } = await import("./Sidebar");
    render(<Sidebar />);
    const heading = await screen.findByRole("button", { name: "This PC" });
    fireEvent.contextMenu(heading, { clientX: 20, clientY: 40 });
    const menu = within(await screen.findByRole("menu", { name: "This PC" }));
    fireEvent.click(menu.getByRole("menuitem", { name: "Move up" }));
    await vi.waitFor(() => expect(api.saveSidebarOrder).toHaveBeenCalled());
    const order = api.saveSidebarOrder.mock.lastCall?.[0] ?? [];
    expect(order.indexOf("pc")).toBeLessThan(order.indexOf("library"));
    fireEvent.contextMenu(await screen.findByRole("button", { name: "This PC" }), { clientX: 20, clientY: 40 });
    fireEvent.click(within(await screen.findByRole("menu")).getByRole("menuitem", { name: "Hide This PC" }));
    await vi.waitFor(() => expect(screen.queryByRole("button", { name: "This PC" })).toBeNull());
    fireEvent.contextMenu(await screen.findByRole("button", { name: "Pinned" }), { clientX: 20, clientY: 40 });
    fireEvent.click(within(await screen.findByRole("menu")).getByRole("menuitem", { name: "Sidebar settings…" }));
    expect(tabs.activeTab()?.kind).toBe("settings");
    expect(set.section.value).toBe("sidebar");
  });
});
