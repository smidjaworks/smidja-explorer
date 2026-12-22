// A video in the viewer (board 256): nothing plays until it is asked to, the
// keys and the bar act on it, and one the web engine cannot play says so.

import { act, fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { freshApi } from "../test/app";
import { layoutEachTest } from "../test/layout";
import { film, videoEachTest, videoShown } from "../test/video";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The viewer drawn on file 260, a video. */
async function opened(row: { ms: number; undrawn: string } = { ms: 84_000, undrawn: "" }) {
  const { api, fake } = await freshApi();
  fake.videos.set(260, row);
  const s = await import("../state");
  const v = await import("../viewer");
  const player = await import("../player");
  const { Viewer } = await import("./Viewer");
  await s.openDir(5);
  v.open(260);
  render(<Viewer />);
  await screen.findByText("film_260.mp4", { selector: ".viewer__name" });
  return { api, v, player };
}

const stage = (): HTMLElement => {
  const el = document.querySelector<HTMLElement>(".viewer__frame");
  if (!el) throw new Error("no stage");
  return el;
};
const key = (name: string, more: KeyboardEventInit = {}): boolean =>
  fireEvent.keyDown(document.body, { key: name, ...more });
const button = (name: string | RegExp): HTMLElement => within(stage()).getByRole("button", { name });

describe("a video in the viewer", () => {
  layoutEachTest();
  videoEachTest();

  it("shows its still and Play, and plays nothing by itself", async () => {
    await opened();
    expect(videoShown().getAttribute("poster")).toBe("/thumb/260?v=v1&s=l");
    expect(videoShown().getAttribute("src")).toBe("/file/260");
    fireEvent.loadedMetadata(videoShown());
    expect(videoShown().paused).toBe(true);
    fireEvent.click(button("Play"));
    expect(videoShown().paused).toBe(false);
    expect(within(stage()).queryByRole("button", { name: "Play" })).toBeNull();
    const file = within(screen.getByRole("region", { name: "File" }));
    expect(file.getByText("1:24")).toBeTruthy();
  });

  it("plays and pauses by Space and a click on the picture, seeks with Shift and an arrow, and pages with the arrow alone", async () => {
    const { v, player } = await opened();
    fireEvent.loadedMetadata(videoShown());
    key(" ");
    expect(player.playing.value).toBe(true);
    key("ArrowRight", { shiftKey: true });
    key("ArrowRight", { shiftKey: true });
    key("ArrowLeft", { shiftKey: true });
    expect(videoShown().currentTime).toBe(5);
    fireEvent.click(videoShown());
    expect(player.playing.value).toBe(false);
    const before = v.at.value;
    key("ArrowRight");
    expect(v.at.value).toBe((before ?? 0) + 1);
  });

  it("falls silent when it is left, and goes on from the same place when it is opened again", async () => {
    const { v, player } = await opened();
    const first = videoShown();
    fireEvent.loadedMetadata(first);
    key(" ");
    act(() => player.seek(30));
    act(() => v.close());
    expect(first.paused).toBe(true);
    expect(first.hasAttribute("src")).toBe(false);
    act(() => v.open(260));
    fireEvent.loadedMetadata(videoShown());
    expect(videoShown().currentTime).toBe(30);
    expect(player.playing.value).toBe(false);
  });

  it("stores the sound's level once it stands, and M turns the sound off and on", async () => {
    const { api } = await opened();
    const boot = await import("../boot");
    boot.info.value = await api.boot();
    key("m");
    expect(videoShown().muted).toBe(true);
    const volume = screen.getByRole<HTMLInputElement>("slider", { name: "Volume" });
    volume.value = "40";
    fireEvent.input(volume);
    expect([videoShown().volume, videoShown().muted]).toEqual([0.4, false]);
    await vi.waitFor(() => expect(api.saveSettings).toHaveBeenCalledWith(expect.objectContaining({ videoVolume: 40 })));
  });

  it("pauses when the window is hidden", async () => {
    const { player } = await opened();
    key(" ");
    vi.spyOn(document, "hidden", "get").mockReturnValue(true);
    act(() => void document.dispatchEvent(new Event("visibilitychange")));
    expect(player.playing.value).toBe(false);
  });

  it("offers Open with the default program for one with no picture, and plays the next one all the same", async () => {
    const { api, v } = await opened();
    film.width = 0;
    fireEvent.loadedMetadata(videoShown());
    expect(await within(stage()).findByText("This video does not play here")).toBeTruthy();
    fireEvent.click(button("Open with the default program"));
    await vi.waitFor(() => expect(api.openExternal).toHaveBeenCalledWith(260));
    expect(document.querySelector("video")).toBeNull();
    act(() => v.step(1));
    expect(within(stage()).queryByText("This video does not play here")).toBeNull();
  });

  it("offers Try again for a file that is gone", async () => {
    const { api } = await opened();
    api.pictureFailure.mockResolvedValue("gone");
    fireEvent.error(videoShown());
    fireEvent.click(await within(stage()).findByRole("button", { name: "Try again" }));
    expect(videoShown().getAttribute("src")).toBe("/file/260");
  });

  it("plays without a thumbnail, as without ffmpeg", async () => {
    await opened({ ms: 0, undrawn: "no_tool" });
    expect(videoShown().hasAttribute("poster")).toBe(false);
    fireEvent.loadedMetadata(videoShown());
    expect(button("Play")).toBeTruthy();
    expect(within(stage()).getByText("1:24")).toBeTruthy();
  });

  it("has its bar over the picture as full screen opens, until all is still, and after a key", async () => {
    const { v } = await opened();
    vi.useFakeTimers();
    act(() => v.setFullScreen(true));
    expect(document.querySelector(".viewer__overlay-player .ap-player--floating")).toBeTruthy();
    act(() => {
      vi.advanceTimersByTime(2100);
    });
    expect(document.querySelector(".ap-player")).toBeNull();
    key(" ");
    expect(document.querySelector(".viewer__overlay-player .ap-player--floating")).toBeTruthy();
  });

  it("offers no turn, zoom or Find similar, by the bar or by a key", async () => {
    const { api } = await opened();
    expect(screen.queryByRole("radiogroup", { name: "Size of the picture" })).toBeNull();
    expect(screen.queryByRole("button", { name: "Find similar" })).toBeNull();
    key(".");
    key("h");
    await Promise.resolve();
    expect(api.setTurn).not.toHaveBeenCalled();
    expect(document.querySelector(".viewer__changes")).toBeNull();
  });
});
