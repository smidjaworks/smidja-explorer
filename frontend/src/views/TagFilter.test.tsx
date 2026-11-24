// The tags of the open folder as they are drawn, over a fake API: "Tags in
// this view" in the sidebar, the filter chips, the details view's column,
// and a tag's menu with its description. Pictures (folder 4) is open.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { controlsOf } from "../test/fakeApi";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The app over a new fake disk, with two tags on files of Pictures. */
async function drawn() {
  vi.resetModules();
  const api = vi.mocked(await import("../api"));
  controlsOf(api).reset();
  await api.addNewTag([102, 103], "dusk");
  await api.addNewTag([103], "pose");
  const s = await import("../state");
  const tagging = await import("../tagging");
  const { App } = await import("./App");
  s.start();
  await tagging.readVocabulary();
  tagging.start();
  await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(4));
  render(<App />);
  return { api, s, tagging };
}

describe("the tags of the open folder", () => {
  it("are listed in the sidebar with their counts; a click filters, the chip's cross stops it", async () => {
    const { s } = await drawn();
    const side = within(await screen.findByRole("region", { name: "Tags in this view" }));
    const dusk = await side.findByRole("button", { name: /dusk/ });
    expect(dusk.textContent).toContain("2");
    fireEvent.click(dusk);
    await vi.waitFor(() => expect(s.ids.value).toEqual([103, 102]));
    fireEvent.click(await screen.findByRole("button", { name: 'Stop filtering by "dusk"' }));
    await vi.waitFor(() => expect(s.filter.value.tags).toEqual([]));
    await vi.waitFor(() => expect(s.ids.value.length).toBeGreaterThan(2));
  });

  it("show in the details view's column", async () => {
    const { s } = await drawn();
    s.setView("details");
    expect(await screen.findByRole("columnheader", { name: "Tags" })).toBeTruthy();
    const { DetailsRow } = await import("./Details");
    s.need([103]);
    await vi.waitFor(() => expect(s.row(103)).toBeDefined());
    const row = render(<DetailsRow item={103} selected={false} />);
    expect(row.getAllByText("dusk, pose").length).toBeGreaterThan(0);
  });

  it("have a menu that edits a description", async () => {
    const { api, tagging } = await drawn();
    const side = within(await screen.findByRole("region", { name: "Tags in this view" }));
    fireEvent.contextMenu(await side.findByRole("button", { name: /pose/ }), { clientX: 20, clientY: 300 });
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
