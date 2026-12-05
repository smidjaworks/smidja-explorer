import { afterEach, describe, expect, it, vi } from "vitest";
import { animationProps, animationsOn, isAnimated, watchMotion } from "./animations";
import { forgetFailedPictures } from "./picture";
import * as s from "./state";

/** Stands in for the system's reduced motion; returns the call that changes it. */
function motion(reduce: boolean): (next: boolean) => void {
  let matches = reduce;
  const heard = new Set<() => void>();
  const media = {
    get matches(): boolean {
      return matches;
    },
    addEventListener: (_: string, f: () => void): void => void heard.add(f),
    removeEventListener: (_: string, f: () => void): void => void heard.delete(f),
  };
  vi.stubGlobal("matchMedia", () => media);
  return (next) => {
    matches = next;
    heard.forEach((f) => f());
  };
}

/** The settings as Go sent them, with the switch as given; undefined is a Go side that never stored it. */
function withSetting(playAnimations: boolean | undefined): void {
  const settings = playAnimations === undefined ? {} : { playAnimations };
  s.info.value = { ...s.info.value, settings: { ...s.info.value?.settings, ...settings } } as typeof s.info.value;
}

const gif = { id: 7, animMs: 700, thumbV: "v1" };

describe("animations", () => {
  let stop = (): void => undefined;
  afterEach(() => {
    stop();
    vi.unstubAllGlobals();
    forgetFailedPictures();
    s.info.value = null;
  });

  it("takes a file with a length for animated", () => {
    expect(isAnimated({ animMs: 700 })).toBe(true);
    expect(isAnimated({ animMs: 0 })).toBe(false);
  });

  it("gives a tile its animation under the thumbnail's version, played by the cursor", () => {
    motion(false);
    stop = watchMotion();
    expect(animationProps(gif, false)).toMatchObject({ animation: "/anim/7?v=v1", playing: false });
    expect(animationProps(gif, true)).toMatchObject({ animation: "/anim/7?v=v1", playing: true });
    expect(animationProps({ ...gif, animMs: 0 }, true)).toEqual({});
  });

  it("is on until the setting is turned off", () => {
    expect(animationsOn()).toBe(true);
    withSetting(false);
    expect(animationsOn()).toBe(false);
    expect(animationProps(gif, true)).toEqual({});
    withSetting(true);
    expect(animationsOn()).toBe(true);
  });

  it("is off with the system's reduced motion, and follows it", () => {
    const change = motion(true);
    stop = watchMotion();
    expect(animationsOn()).toBe(false);
    expect(animationProps(gif, true)).toEqual({});
    change(false);
    expect(animationsOn()).toBe(true);
    change(true);
    expect(animationsOn()).toBe(false);
    change(false);
  });

  it("does not ask again for an animation that failed, until the folder is opened again", () => {
    motion(false);
    stop = watchMotion();
    animationProps(gif, false).onAnimationError?.();
    expect(animationProps(gif, false)).toEqual({});
    forgetFailedPictures();
    expect(animationProps(gif, false).animation).toBe("/anim/7?v=v1");
  });
});
