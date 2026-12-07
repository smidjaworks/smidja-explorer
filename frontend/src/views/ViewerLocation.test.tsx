// The Location part of the viewer's panel (board 149), drawn in the viewer
// over a fake API on file 260.

import { fireEvent, render, screen } from "@testing-library/preact";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { FileMetadata } from "../api";
import { freshApi } from "../test/app";
import { EIFFEL, photo } from "../test/metadata";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The viewer drawn on file 260, whose metadata is `data`. */
async function opened(data: FileMetadata) {
  const { api, fake } = await freshApi();
  fake.metadata.set(260, data);
  const s = await import("../state");
  const v = await import("../viewer");
  const m = await import("../metadata");
  const { Viewer } = await import("./Viewer");
  await s.openDir(5);
  v.open(260);
  render(<Viewer />);
  await screen.findByText("file_260.png", { selector: ".viewer__name" });
  await vi.waitFor(() => expect(m.shown.value?.file).toBe(260));
  return { api, fake, m };
}

afterEach(() => vi.restoreAllMocks());

describe("the location part", () => {
  it("shows a photo's place open at first: the names, the position and the altitude", async () => {
    await opened({ ...photo, place: EIFFEL, photo: true });
    expect(await screen.findByRole("button", { name: "Location" })).toBeTruthy();
    expect(screen.getByText("Champ de Mars")).toBeTruthy();
    expect(screen.getByText("Paris")).toBeTruthy();
    expect(screen.getByText("48.8583° N, 2.2945° E")).toBeTruthy();
    expect(screen.getByText("35 m")).toBeTruthy();
  });

  it("copies the coordinates, and folds to one line that is kept", async () => {
    const { api } = await opened({ ...photo, place: EIFFEL, photo: true });
    fireEvent.click(await screen.findByRole("button", { name: "Copy coordinates" }));
    expect(api.copyText).toHaveBeenCalledWith("48.85831, 2.29450");
    fireEvent.click(screen.getByRole("button", { name: "Location" }));
    await vi.waitFor(() => expect(screen.queryByText("Champ de Mars")).toBeNull());
    expect(api.savePanel).toHaveBeenCalledWith(expect.objectContaining({ location: false }));
    expect(screen.getByText("Paris, France", { selector: ".ap-heading__summary" })).toBeTruthy();
  });

  it("offers no copy for names without a position", async () => {
    await opened({ ...photo, place: { ...EIFFEL, hasPosition: false, hasAltitude: false }, photo: true });
    expect(await screen.findByText("Champ de Mars")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Copy coordinates" })).toBeNull();
    expect(screen.queryByText("Coordinates")).toBeNull();
  });

  it("is not there for a picture that is no photo, or a photo without a place", async () => {
    const { fake, m } = await opened({ ...photo, place: EIFFEL, photo: false });
    expect(screen.queryByRole("button", { name: "Location" })).toBeNull();
    fake.metadata.set(260, { ...photo, photo: true });
    m.read(260);
    await vi.waitFor(() => expect(m.shown.value?.data.photo).toBe(true));
    expect(screen.queryByRole("button", { name: "Location" })).toBeNull();
  });

  it("can be hidden in Settings like every part", async () => {
    const { m } = await opened({ ...photo, place: EIFFEL, photo: true });
    expect(await screen.findByRole("button", { name: "Location" })).toBeTruthy();
    m.change({ hidden: ["location"] });
    await vi.waitFor(() => expect(screen.queryByRole("button", { name: "Location" })).toBeNull());
  });
});
