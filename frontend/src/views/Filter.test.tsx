// The filter as it is drawn, over a fake API: the field and the kinds in the
// toolbar, and what the folder shows when nothing is left. Pictures is open
// (the files 101 to 103, the folders Art and Empty).

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";
import { chooseIn, isChecked } from "../test/toolbar";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The app's modules over a new fake disk, with the first folder open, on a clock a test can move past the typing's wait. */
async function started() {
  const { api, s } = await startedApp();
  vi.useFakeTimers({ shouldAdvanceTime: true });
  return { api, s };
}

/** Lets the wait for the typing to stop pass. */
async function typingStopped(): Promise<void> {
  const { FILTER_MS } = await import("../filtering");
  await vi.advanceTimersByTimeAsync(FILTER_MS);
}

const field = (): Promise<HTMLElement> => screen.findByRole("textbox", { name: "Filter by name" });

describe("the filter in the toolbar", () => {
  it("narrows the folder as a name is typed", async () => {
    const { s } = await started();
    const { Toolbar } = await import("./Toolbar");
    render(<Toolbar />);
    fireEvent.input(await field(), { target: { value: "103" } });
    await typingStopped();
    await vi.waitFor(() => expect(s.ids.value).toEqual([103]));
  });

  it("takes the cursor when the keys ask for it; Escape empties it, and a second Escape leaves it", async () => {
    const { s } = await started();
    const filtering = await import("../filtering");
    const { Toolbar } = await import("./Toolbar");
    render(<Toolbar />);
    const input = await field();
    filtering.focusFilter();
    await vi.waitFor(() => expect(document.activeElement).toBe(input));
    fireEvent.input(input, { target: { value: "103" } });
    await typingStopped();
    await vi.waitFor(() => expect(s.ids.value).toEqual([103]));
    fireEvent.keyDown(input, { key: "Escape" });
    await vi.waitFor(() => expect(s.ids.value.length).toBe(3));
    expect(document.activeElement).toBe(input);
    fireEvent.input(input, { target: { value: "" } }); // the field's text, as the signal now has it
    fireEvent.keyDown(input, { key: "Escape" });
    expect(document.activeElement).not.toBe(input);
  });

  it("narrows by the kind that is chosen", async () => {
    const { s } = await started();
    const filtering = await import("../filtering");
    const { Toolbar } = await import("./Toolbar");
    render(<Toolbar />);
    await chooseIn("Filter", "Video");
    await vi.waitFor(() => expect(filtering.filter.value.kind).toBe("video"));
    await vi.waitFor(() => expect(s.ids.value).toEqual([]));
  });

  it("offers media only, remembered by the folder and shown again when it is opened again", async () => {
    const { s, api } = await started();
    const filtering = await import("../filtering");
    const { Toolbar } = await import("./Toolbar");
    render(<Toolbar />);
    await chooseIn("Filter", "Media");
    await vi.waitFor(() => expect(api.setShows).toHaveBeenCalledWith(4, "media"));
    await s.openDir(5);
    expect(filtering.filter.value.kind).toBe("all");
    await s.openDir(4);
    expect(filtering.filter.value.kind).toBe("media");
    expect(await isChecked("Filter", "Media")).toBe(true);
  });
});

describe("a folder with everything filtered out", () => {
  it("says so, and shows everything again from its button", async () => {
    const { s } = await started();
    const filtering = await import("../filtering");
    const { Folder } = await import("./Folder");
    render(<Folder />);
    filtering.setFilterText("no such name");
    await typingStopped();
    await screen.findByText("Nothing matches these filters");
    fireEvent.click(screen.getByRole("button", { name: "Clear filters" }));
    await vi.waitFor(() => expect(s.ids.value.length).toBe(3));
    expect(screen.queryByText("Nothing matches these filters")).toBeNull();
  });

  it("is not what an empty folder shows", async () => {
    const { s } = await started();
    const { Folder } = await import("./Folder");
    render(<Folder />);
    await s.openDir(6);
    await screen.findByText("This folder is empty");
    screen.getByText(
      "Files you add here appear by themselves. Drop files here from Explorer to copy them in; hold Shift to move them.",
    );
    expect(screen.queryByText("Nothing matches these filters")).toBeNull();
    expect(screen.queryByRole("button", { name: "Clear filters" })).toBeNull();
  });
});

describe("the address field", () => {
  it("keeps a typed path when the folder is read again, and follows another folder", async () => {
    const { fake, s } = await startedApp();
    const { Toolbar } = await import("./Toolbar");
    render(<Toolbar />);
    const input = await screen.findByRole<HTMLInputElement>("textbox", { name: "Folder path" });
    fireEvent.input(input, { target: { value: "D:\\" } });
    fake.addFile(4, 150);
    s.changedOnDisk([4]);
    await vi.waitFor(() => expect(s.ids.value).toContain(150));
    expect(input.value).toBe("D:\\");
    await s.openDir(7);
    await vi.waitFor(() => expect(input.value).toBe("C:\\Users\\me\\Downloads"));
  });
});
