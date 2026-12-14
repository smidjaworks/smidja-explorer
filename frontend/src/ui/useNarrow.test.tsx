import { act, render, screen } from "@testing-library/preact";
import type { JSX } from "preact";
import { afterEach, describe, expect, it, vi } from "vitest";
import { fakeLayout, type FakeLayout } from "../test/layout";
import { useNarrow, useWidth, useWindowFrom } from "./useNarrow";

/** Says whether its box is narrow. */
function Probe(): JSX.Element {
  const [ref, narrow] = useNarrow<HTMLDivElement>(720);
  return <div ref={ref}>{narrow ? "narrow" : "wide"}</div>;
}

describe("useNarrow", () => {
  let layout: FakeLayout | undefined;
  afterEach(() => layout?.restore());

  it("follows the element's width across the line", () => {
    layout = fakeLayout({ width: 1000, height: 400 });
    render(<Probe />);
    expect(screen.getByText("wide")).toBeTruthy();
    act(() => layout?.resize({ width: 600, height: 400 }));
    expect(screen.getByText("narrow")).toBeTruthy();
    act(() => layout?.resize({ width: 720, height: 400 }));
    expect(screen.getByText("wide")).toBeTruthy();
  });
});

/** Says its box's width. */
function WidthProbe(): JSX.Element {
  const [ref, width] = useWidth<HTMLDivElement>();
  return <div ref={ref}>{`width ${width}`}</div>;
}

/** Says whether the window is broad. */
function WindowProbe(): JSX.Element {
  return <div>{useWindowFrom(2400) ? "broad" : "not broad"}</div>;
}

describe("useWidth", () => {
  let layout: FakeLayout | undefined;
  afterEach(() => layout?.restore());

  it("follows the element's width", () => {
    layout = fakeLayout({ width: 1000, height: 400 });
    render(<WidthProbe />);
    expect(screen.getByText("width 1000")).toBeTruthy();
    act(() => layout?.resize({ width: 640, height: 400 }));
    expect(screen.getByText("width 640")).toBeTruthy();
  });
});

describe("useWindowFrom", () => {
  afterEach(() => vi.unstubAllGlobals());

  it("follows the media query of the width", () => {
    let matches = false;
    const listeners = new Set<() => void>();
    vi.stubGlobal("matchMedia", (query: string) => ({
      get matches() {
        return query === "(min-width: 2400px)" && matches;
      },
      addEventListener: (_: string, fn: () => void) => listeners.add(fn),
      removeEventListener: (_: string, fn: () => void) => listeners.delete(fn),
    }));
    render(<WindowProbe />);
    expect(screen.getByText("not broad")).toBeTruthy();
    matches = true;
    act(() => listeners.forEach((fn) => fn()));
    expect(screen.getByText("broad")).toBeTruthy();
  });

  it("is false where there is no window to ask", () => {
    vi.stubGlobal("matchMedia", undefined);
    render(<WindowProbe />);
    expect(screen.getByText("not broad")).toBeTruthy();
  });
});
