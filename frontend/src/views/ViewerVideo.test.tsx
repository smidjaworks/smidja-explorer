// A video in the viewer until the app plays one (board 254): its still, or
// why there is none, and nothing of what is done to a picture.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { freshApi } from "../test/app";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The viewer drawn on file 260, a video. */
async function opened(film: { ms: number; undrawn: string }) {
  const { api, fake } = await freshApi();
  fake.videos.set(260, film);
  const s = await import("../state");
  const v = await import("../viewer");
  const { Viewer } = await import("./Viewer");
  await s.openDir(5);
  v.open(260);
  render(<Viewer />);
  await screen.findByText("film_260.mp4", { selector: ".viewer__name" });
  return { api, v };
}

const stage = (): HTMLElement => {
  const el = document.querySelector<HTMLElement>(".viewer__frame");
  if (!el) throw new Error("no stage");
  return el;
};

describe("a video in the viewer", () => {
  layoutEachTest();

  it("shows its large still over Open with the default program, and its length in File", async () => {
    const { api } = await opened({ ms: 84_000, undrawn: "" });
    expect(screen.getByAltText("film_260.mp4, a frame").getAttribute("src")).toBe("/thumb/260?v=v1&s=l");
    fireEvent.click(within(stage()).getByRole("button", { name: "Open with the default program" }));
    await vi.waitFor(() => expect(api.openExternal).toHaveBeenCalledWith(260));
    const file = within(screen.getByRole("region", { name: "File" }));
    expect(file.getByText("1:24")).toBeTruthy();
    expect(file.getByText("MP4 video")).toBeTruthy();
  });

  it("offers no turn, zoom or Find similar, by the bar or by a key", async () => {
    const { api } = await opened({ ms: 84_000, undrawn: "" });
    expect(screen.queryByRole("radiogroup", { name: "Size of the picture" })).toBeNull();
    expect(screen.queryByRole("button", { name: "Find similar" })).toBeNull();
    expect(screen.queryByRole("switch", { name: "Grey" })).toBeNull();
    fireEvent.keyDown(window, { key: "." });
    fireEvent.keyDown(window, { key: "h" });
    await Promise.resolve();
    expect(api.setTurn).not.toHaveBeenCalled();
    expect(document.querySelector(".viewer__changes")).toBeNull();
  });

  it.each([
    ["no_tool", "No picture of this video", "Open the settings"],
    ["", "No picture yet", "Open with the default program"],
    ["unreadable", "This video cannot be read", "Open with the default program"],
    ["none", "No picture in this file", "Open with the default program"],
  ])("says why it has no picture: %s", async (undrawn, title, action) => {
    await opened({ ms: 0, undrawn });
    const still = document.querySelector(".viewer__video img");
    if (still) fireEvent.error(still);
    expect(await within(stage()).findByText(title)).toBeTruthy();
    expect(within(stage()).getByRole("button", { name: action })).toBeTruthy();
  });
});
