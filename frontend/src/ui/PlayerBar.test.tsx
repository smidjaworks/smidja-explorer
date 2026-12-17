// The player's bar: it shows what it is given and hands on what is asked.

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { PlayerBar, type PlayerBarProps } from "./PlayerBar";

function bar(more: Partial<PlayerBarProps> = {}) {
  const asked = {
    onToggle: vi.fn<() => void>(),
    onSeek: vi.fn<(to: number) => void>(),
    onStep: vi.fn<(by: -1 | 1) => void>(),
    onMute: vi.fn<() => void>(),
    onVolume: vi.fn<(to: number) => void>(),
    onFullScreen: vi.fn<() => void>(),
  };
  const labels = {
    play: "Play",
    pause: "Pause",
    mute: "Mute",
    unmute: "Sound on",
    fullScreen: "Full screen",
    leaveFullScreen: "Leave full screen",
    place: "Place",
    volume: "Volume",
  };
  render(
    <PlayerBar
      playing={false}
      at={12}
      length={84}
      atText="0:12"
      lengthText="1:24"
      placeText="0:12 of 1:24"
      volume={80}
      volumeText="80 %"
      muted={false}
      fullScreen={false}
      labels={labels}
      {...asked}
      {...more}
    />,
  );
  return asked;
}

const slider = (name: string): HTMLInputElement => screen.getByRole<HTMLInputElement>("slider", { name });

describe("PlayerBar", () => {
  it("says the place in words and hands on the place asked for", () => {
    const { onSeek } = bar();
    expect(slider("Place").getAttribute("aria-valuetext")).toBe("0:12 of 1:24");
    slider("Place").value = "40";
    fireEvent.input(slider("Place"));
    expect(onSeek).toHaveBeenCalledWith(40);
  });

  it("steps the place by an arrow on its slider, and plays by Space from a slider", () => {
    const { onStep, onToggle } = bar();
    fireEvent.keyDown(slider("Place"), { key: "ArrowRight" });
    fireEvent.keyDown(slider("Place"), { key: "ArrowLeft" });
    expect(onStep.mock.calls).toEqual([[1], [-1]]);
    fireEvent.keyDown(slider("Volume"), { key: "ArrowRight" });
    expect(onStep).toHaveBeenCalledTimes(2);
    fireEvent.keyDown(slider("Volume"), { key: " " });
    expect(onToggle).toHaveBeenCalledOnce();
  });

  it("gives the focus back when the pointer lets a slider go", () => {
    bar();
    slider("Place").focus();
    fireEvent.pointerUp(slider("Place"));
    expect(document.activeElement).toBe(document.body);
  });

  it("names its buttons by what they do now", () => {
    bar({ playing: true, muted: true, fullScreen: true });
    for (const name of ["Pause", "Sound on", "Leave full screen"])
      expect(screen.getByRole("button", { name })).toBeTruthy();
    expect(slider("Volume").value).toBe("0");
  });

  it("cannot be sought before the length is known", () => {
    bar({ length: 0, lengthText: "" });
    expect(slider("Place").disabled).toBe(true);
  });
});
