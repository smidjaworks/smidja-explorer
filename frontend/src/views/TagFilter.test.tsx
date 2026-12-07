// The tags of the open folder as they are drawn, over a fake API: "Tags in
// this view" in the sidebar, the filter chips, the details view's column,
// and a tag's menu with its description. Pictures (folder 4) is open.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The app over a new fake disk, with two tags on files of Pictures. */
async function drawn() {
  const { api, s } = await startedApp(async (fake) => {
    await fake.addNewTag([102, 103], "dusk");
    await fake.addNewTag([103], "pose");
  });
  const tagging = await import("../tagging");
  const { App } = await import("./App");
  await tagging.readVocabulary();
  tagging.start();
  render(<App />);
  return { api, s, tagging };
}

describe("the tags of the open folder", () => {
  it("are listed in the sidebar with one count and the split in the tooltip; a click filters, the chip's cross stops it", async () => {
    const { s } = await drawn();
    const filtering = await import("../filtering");
    const side = within(await screen.findByRole("region", { name: "Tags in this view" }));
    const dusk = await side.findByRole("button", { name: /^dusk/ });
    expect(dusk.textContent).toBe("dusk2");
    expect(dusk.getAttribute("title")).toBe("General · 2 files here confirmed, 0 only suggested");
    fireEvent.click(dusk);
    await vi.waitFor(() => expect(s.ids.value).toEqual([103, 102]));
    expect(filtering.filter.value.withSuggested).toEqual([1]);
    await vi.waitFor(() =>
      expect(side.getByRole("button", { name: /^dusk/ }).getAttribute("aria-pressed")).toBe("true"),
    );
    expect(await screen.findByText("dusk, confirmed or suggested")).toBeTruthy();
    fireEvent.click(await screen.findByRole("button", { name: 'Stop filtering by "dusk"' }));
    await vi.waitFor(() => expect(filtering.filter.value.tags).toEqual([]));
    await vi.waitFor(() => expect(s.ids.value.length).toBeGreaterThan(2));
  });

  it("send a tag clicked as suggested too; the chip's menu narrows it to confirmed only", async () => {
    const { api, s } = await drawn();
    const filtering = await import("../filtering");
    const side = within(await screen.findByRole("region", { name: "Tags in this view" }));
    fireEvent.click(await side.findByRole("button", { name: /^pose/ }));
    await vi.waitFor(() => expect(s.ids.value).toEqual([103]));
    expect(vi.mocked(api.filesIn).mock.lastCall?.[1]).toMatchObject({ allTags: [], suggestedTags: [2] });
    fireEvent.click(await screen.findByRole("button", { name: "More for pose" }));
    fireEvent.click(await screen.findByRole("menuitemradio", { name: "Confirmed only" }));
    await vi.waitFor(() => expect(filtering.filter.value.withSuggested).toEqual([]));
    await vi.waitFor(() =>
      expect(vi.mocked(api.filesIn).mock.lastCall?.[1]).toMatchObject({ allTags: [2], suggestedTags: [] }),
    );
    expect(screen.queryByText("pose, confirmed or suggested")).toBeNull();
  });

  it("show the 10 most used, then Show all and Show fewer", async () => {
    const { api, tagging } = await drawn();
    const many = await Promise.all(Array.from({ length: 12 }, (_, i) => api.addNewTag([102], `tone ${i}`)));
    await tagging.readVocabulary();
    tagging.inView.value = many.map((m) => ({ tag: m.id, kind: "general", count: 1, suggested: 0 }));
    const side = within(await screen.findByRole("region", { name: "Tags in this view" }));
    await vi.waitFor(() => expect(side.getAllByRole("button", { name: /^tone/ }).length).toBe(10));
    fireEvent.click(side.getByRole("button", { name: "Show all 12" }));
    expect(side.getAllByRole("button", { name: /^tone/ }).length).toBe(12);
    fireEvent.click(side.getByRole("button", { name: "Show fewer" }));
    expect(side.getAllByRole("button", { name: /^tone/ }).length).toBe(10);
  });

  it("show in the details view's column", async () => {
    await drawn();
    const rows = await import("../rows");
    const viewmode = await import("../viewmode");
    viewmode.setView("details");
    expect(await screen.findByRole("columnheader", { name: "Tags" })).toBeTruthy();
    const { DetailsRow } = await import("./Details");
    rows.need([103]);
    await vi.waitFor(() => expect(rows.row(103)).toBeDefined());
    const row = render(<DetailsRow item={103} selected={false} editing={false} />);
    expect(row.getAllByText("dusk, pose").length).toBeGreaterThan(0);
  });

  it("have a menu that edits a description", async () => {
    const { api, tagging } = await drawn();
    const side = within(await screen.findByRole("region", { name: "Tags in this view" }));
    fireEvent.contextMenu(await side.findByRole("button", { name: /^pose/ }), { clientX: 20, clientY: 300 });
    fireEvent.click(await screen.findByRole("menuitem", { name: "Edit description" }));
    const dialog = within(await screen.findByRole("dialog", { name: 'Describe "pose"' }));
    fireEvent.input(dialog.getByRole("textbox", { name: "Description" }), {
      target: { value: "How the figure stands." },
    });
    fireEvent.click(dialog.getByRole("button", { name: "Save" }));
    await vi.waitFor(() => expect(tagging.describing.value).toBeNull());
    expect(api.setTagDescription).toHaveBeenCalledWith(2, "How the figure stands.");
    expect(tagging.tagById(2)?.description).toBe("How the figure stands.");
  });
});
