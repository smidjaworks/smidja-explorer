import { act, render, screen } from "@testing-library/preact";
import type { JSX } from "preact";
import { afterEach, describe, expect, it } from "vitest";
import { fakeLayout, type FakeLayout } from "../test/layout";
import { useNarrow } from "./useNarrow";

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
