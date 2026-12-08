// The sites and batches of the library as they are drawn (board 36), over a
// fake API: in the sidebar while a library folder is open, a muted line
// outside the library, a click
// that filters, the menu of a batch, and the heading with its label.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";
import { batchOf } from "../test/fakeSources";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const pixivBatch = batchOf({ id: 7, site: "pixiv", siteName: "Pixiv", files: 37 });
const plainBatch = batchOf({ id: 8, label: "Hands, lighting study", files: 58 });

/** The app over a new fake disk with Pictures (4) a library folder, two sites and two batches. */
async function drawn(library = true) {
  const { api, fake, s } = await startedApp(async () => {
    const controls = (await import("../test/fakeApi")).controlsOf(await import("../api"));
    if (library) controls.libraryFolder(4);
    controls.sources.sites = [
      { site: "pixiv", name: "Pixiv", files: 41208 },
      { site: "-", name: "", files: 61032 },
    ];
    controls.sources.batches = [pixivBatch, plainBatch];
  });
  const sources = await import("../sources");
  await sources.load();
  const { App } = await import("./App");
  render(<App />);
  return { api, fake, s, sources };
}

describe("the sites and batches in the sidebar", () => {
  it("list the sites with their counts, Not known last, and a click filters across the library", async () => {
    const { api } = await drawn();
    const filtering = await import("../filtering");
    const sites = within(await screen.findByRole("region", { name: "Sites" }));
    const rows = sites
      .getAllByRole("button")
      .filter((b) => b.classList.contains("ap-row") || b.classList.contains("ap-reorder__press"));
    expect(rows.map((r) => r.textContent)).toEqual(["Pixiv41,208", "Not known61,032"]);
    const unknown = sites.getByRole("button", { name: /Not known/ });
    fireEvent.click(unknown);
    await vi.waitFor(() => expect(api.filesIn).toHaveBeenLastCalledWith(4, expect.objectContaining({ site: "-" })));
    expect(unknown.getAttribute("aria-current")).toBe("page");
    fireEvent.click(await screen.findByRole("button", { name: 'Stop filtering by the site "Not known"' }));
    await vi.waitFor(() => expect(filtering.filter.value.site).toBe(""));
  });

  it("list the batches by label, or by start and site, with the span and folder in the tooltip", async () => {
    await drawn();
    const batches = within(await screen.findByRole("region", { name: "Batches" }));
    const labelled = batches.getByRole("button", { name: /Hands, lighting study/ });
    expect(labelled.textContent).toContain("58");
    const pixiv = batches.getByRole("button", { name: /Pixiv/ });
    expect(pixiv.getAttribute("title")).toContain("Pixiv · Pictures\\Art");
  });

  it("show a batch's heading on a click, whose label is saved and cleared", async () => {
    const { api } = await drawn();
    const filtering = await import("../filtering");
    const batches = within(await screen.findByRole("region", { name: "Batches" }));
    fireEvent.click(batches.getByRole("button", { name: /Pixiv/ }));
    await vi.waitFor(() => expect(filtering.filter.value.batch).toBe(7));
    const head = within(await screen.findByRole("region", { name: /Pixiv/ }));
    expect(head.getByText("37 files")).toBeTruthy();
    const field = head.getByRole("textbox", { name: "Label" });
    fireEvent.input(field, { target: { value: "Armor references" } });
    fireEvent.click(head.getByRole("button", { name: "Save label" }));
    await vi.waitFor(() => expect(api.setBatchLabel).toHaveBeenCalledWith(7, "Armor references"));
    expect(await batches.findByRole("button", { name: /Armor references/ })).toBeTruthy();

    fireEvent.contextMenu(batches.getByRole("button", { name: /Armor references/ }), { clientX: 10, clientY: 200 });
    fireEvent.click(await screen.findByRole("menuitem", { name: "Clear the label" }));
    await vi.waitFor(() => expect(api.setBatchLabel).toHaveBeenLastCalledWith(7, ""));
  });

  it("have a menu whose Rename puts the cursor in the label", async () => {
    await drawn();
    const filtering = await import("../filtering");
    const batches = within(await screen.findByRole("region", { name: "Batches" }));
    fireEvent.contextMenu(batches.getByRole("button", { name: /Hands/ }), { clientX: 10, clientY: 200 });
    const menu = within(await screen.findByRole("menu"));
    expect(menu.getByRole("menuitem", { name: "Clear the label" }).getAttribute("aria-disabled")).not.toBe("true");
    fireEvent.click(menu.getByRole("menuitem", { name: "Rename the label" }));
    await vi.waitFor(() => expect(filtering.filter.value.batch).toBe(8));
    const field = await screen.findByRole("textbox", { name: "Label" });
    await vi.waitFor(() => expect(document.activeElement).toBe(field));
  });

  it("put the cursor in the label only when Rename asked, not each time a heading appears", async () => {
    await drawn();
    const filtering = await import("../filtering");
    const batches = within(await screen.findByRole("region", { name: "Batches" }));
    fireEvent.contextMenu(batches.getByRole("button", { name: /Hands/ }), { clientX: 10, clientY: 200 });
    fireEvent.click(await screen.findByRole("menuitem", { name: "Rename the label" }));
    const field = await screen.findByRole("textbox", { name: "Label" });
    await vi.waitFor(() => expect(document.activeElement).toBe(field));
    fireEvent.click(batches.getByRole("button", { name: /Hands/ }));
    await vi.waitFor(() => expect(screen.queryByRole("textbox", { name: "Label" })).toBeNull());
    fireEvent.click(batches.getByRole("button", { name: /Pixiv/ }));
    await vi.waitFor(() => expect(filtering.filter.value.batch).toBe(7));
    const again = await screen.findByRole("textbox", { name: "Label" });
    await new Promise((done) => setTimeout(done, 20));
    expect(document.activeElement).not.toBe(again);
  });

  it("say, while a folder outside the library is open, to open a library folder, and list no rows", async () => {
    await drawn(false);
    await screen.findByRole("navigation", { name: "Folders" });
    const sites = within(await screen.findByRole("region", { name: "Sites" }));
    expect(sites.getByText("Open a library folder to see the sites its files came from.")).toBeTruthy();
    expect(sites.queryByRole("button", { name: /Pixiv/ })).toBeNull();
    const batches = within(screen.getByRole("region", { name: "Batches" }));
    expect(batches.getByText("Open a library folder to see its batches.")).toBeTruthy();
    expect(batches.queryByRole("button", { name: /All batches/ })).toBeNull();
  });

  it("take the sites of counts.changed", async () => {
    const { fake } = await drawn();
    (await import("../app")).listenToChanges();
    await screen.findByRole("region", { name: "Sites" });
    fake.countsChanged({ sites: [{ site: "twitter", name: "Twitter/X", files: 3 }] });
    expect(await screen.findByRole("button", { name: /Twitter\/X/ })).toBeTruthy();
  });
});
