// The metadata part of the viewer's panel (board 31), drawn in the viewer
// over a fake API on file 260, a PNG of Art.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { FileMetadata } from "../api";
import { freshApi } from "../test/app";
import { NO_PLACE, field, photo } from "../test/metadata";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The viewer drawn on file 260, whose metadata is `data`, with the part open: it is folded at first (board 88). */
async function opened(data?: FileMetadata) {
  const { api, fake } = await freshApi();
  if (data) fake.metadata.set(260, data);
  const s = await import("../state");
  const v = await import("../viewer");
  const m = await import("../metadata");
  const { Viewer } = await import("./Viewer");
  m.takePanel({ ...m.panel.value, metadata: true });
  await s.openDir(5);
  v.open(260);
  const view = render(<Viewer />);
  await screen.findByText("file_260.png", { selector: ".viewer__name" });
  return { api, fake, m, view };
}

const empty = { parts: [], keywords: [], other: [], place: NO_PLACE, photo: false };

/** Makes every element report more lines than it shows while clamped. */
function measure(): void {
  vi.spyOn(HTMLElement.prototype, "scrollHeight", "get").mockReturnValue(120);
  vi.spyOn(HTMLElement.prototype, "clientHeight", "get").mockImplementation(function (this: HTMLElement) {
    return this.classList.contains("is-clamped") ? 60 : 120;
  });
}

afterEach(() => vi.restoreAllMocks());

describe("the metadata part", () => {
  it("says the file carries none", async () => {
    await opened();
    expect(await screen.findByText("This file carries no metadata.")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Copy all" })).toBeNull();
  });

  it("says when a file not read yet will be read, and shows its metadata once its thumbnail is made", async () => {
    const { fake, m } = await opened({ state: "not_read", ...empty });
    expect(await screen.findByText("Read when the thumbnail is made.")).toBeTruthy();
    fake.metadata.set(260, photo);
    m.thumbsReady([260], false);
    expect(await screen.findByText("Canon EOS R6")).toBeTruthy();
  });

  it("is not there for a file that is no image", async () => {
    const { m } = await opened({ state: "not_image", ...empty });
    await vi.waitFor(() => expect(m.shown.value?.data.state).toBe("not_image"));
    expect(screen.queryByRole("button", { name: "Metadata" })).toBeNull();
  });

  it("shows the parts, the keywords as chips, and the other fields folded", async () => {
    await opened(photo);
    expect(await screen.findByText("Camera (EXIF)")).toBeTruthy();
    expect(screen.getByText("Description and rights (XMP)")).toBeTruthy();
    expect(screen.getByText("1/250 s · f/4 · ISO 400 · 50 mm")).toBeTruthy();
    expect(screen.getByText("48.1486° N, 17.1077° W")).toBeTruthy();
    expect(screen.getByText("studio light").classList.contains("is-muted")).toBe(true);
    expect(screen.queryByText("Orientation (EXIF)")).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Other fields (1)" }));
    expect(await screen.findByText("Orientation (EXIF)")).toBeTruthy();
  });

  it("copies all, and keeps the part folded once folded", async () => {
    const { api } = await opened(photo);
    fireEvent.click(await screen.findByRole("button", { name: "Copy all" }));
    expect(api.copyText).toHaveBeenCalledWith(expect.stringMatching(/^Camera: Canon EOS R6\n/));
    fireEvent.click(screen.getByRole("button", { name: "Metadata" }));
    await vi.waitFor(() => expect(screen.queryByText("Canon EOS R6")).toBeNull());
    expect(api.savePanel).toHaveBeenCalledWith(expect.objectContaining({ metadata: false }));
    expect(screen.getByText(/^Camera \(EXIF\)/, { selector: ".ap-heading__summary" })).toBeTruthy();
  });

  it("clamps text in the file to three lines, with Show all and its own Copy", async () => {
    measure();
    const prompt = "full body, long coat, winter street,\nsoft rim light\nSteps: 30";
    const png = field({ origin: "png", name: "parameters", text: prompt });
    const { api } = await opened({
      state: "found",
      parts: [{ code: "text", fields: [png] }],
      keywords: [],
      other: [],
      place: NO_PLACE,
      photo: false,
    });
    const value = await screen.findByText((_, el) => el?.textContent === prompt && el.tagName === "SPAN");
    expect(value.classList.contains("is-clamped")).toBe(true);
    expect(value.closest("dd")?.classList.contains("ap-mono")).toBe(true);
    const block = value.closest(".viewer__meta-long");
    if (!(block instanceof HTMLElement)) throw new Error("no block");
    fireEvent.click(within(block).getByRole("button", { name: "Copy" }));
    expect(api.copyText).toHaveBeenCalledWith(prompt);
    fireEvent.click(within(block).getByRole("button", { name: "Show all" }));
    expect(value.classList.contains("is-clamped")).toBe(false);
  });
});
