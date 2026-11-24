// The filter as it is drawn, over a fake API: the field and the kinds in the
// toolbar, and what the folder shows when nothing is left. Pictures is open
// (the files 101 to 103, the folders Art and Empty).

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { controlsOf } from "../test/fakeApi";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The app's modules over a new fake disk, with the first folder open. */
async function started() {
  vi.resetModules();
  const api = vi.mocked(await import("../api"));
  controlsOf(api).reset();
  const s = await import("../state");
  s.start();
  await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(4));
  return { api, s };
}

const field = (): Promise<HTMLElement> => screen.findByRole("textbox", { name: "Filter by name" });

describe("the filter in the toolbar", () => {
  it("narrows the folder as a name is typed", async () => {
    const { s } = await started();
    const { Toolbar } = await import("./Toolbar");
    render(<Toolbar />);
    fireEvent.input(await field(), { target: { value: "103" } });
    await vi.waitFor(() => expect(s.ids.value).toEqual([103]));
  });

  it("takes the cursor when the keys ask for it, and Escape empties and leaves it", async () => {
    const { s } = await started();
    const { Toolbar } = await import("./Toolbar");
    render(<Toolbar />);
    const input = await field();
    s.focusFilter();
    await vi.waitFor(() => expect(document.activeElement).toBe(input));
    fireEvent.input(input, { target: { value: "103" } });
    await vi.waitFor(() => expect(s.ids.value).toEqual([103]));
    fireEvent.keyDown(input, { key: "Escape" });
    await vi.waitFor(() => expect(s.ids.value.length).toBe(3));
    expect(document.activeElement).not.toBe(input);
  });

  it("narrows by the kind that is chosen", async () => {
    const { s } = await started();
    const { Toolbar } = await import("./Toolbar");
    render(<Toolbar />);
    fireEvent.click(await screen.findByRole("button", { name: "Video" }));
    await vi.waitFor(() => expect(s.filter.value.kind).toBe("video"));
    await vi.waitFor(() => expect(s.ids.value).toEqual([]));
  });
});

describe("a folder with everything filtered out", () => {
  it("says so, and shows everything again from its button", async () => {
    const { s } = await started();
    const { Folder } = await import("./Folder");
    render(<Folder />);
    s.setFilterText("no such name");
    fireEvent.click(await screen.findByRole("button", { name: "Clear filters" }));
    await vi.waitFor(() => expect(s.ids.value.length).toBe(3));
    expect(screen.queryByText("Nothing matches these filters")).toBeNull();
  });

  it("is not what an empty folder shows", async () => {
    const { s } = await started();
    const { Folder } = await import("./Folder");
    render(<Folder />);
    await s.openDir(6);
    await screen.findByText("This folder is empty");
  });
});
