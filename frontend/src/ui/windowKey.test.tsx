// useWindowKey: the handler hears the window's keys while mounted, and not after.

import { fireEvent, render } from "@testing-library/preact";
import type { JSX } from "preact";
import { describe, expect, it, vi } from "vitest";
import { useWindowKey } from "./windowKey";

interface ListenerProps {
  onKey: (event: KeyboardEvent) => void;
}

/** A component that only listens. */
function Listener({ onKey }: ListenerProps): JSX.Element {
  useWindowKey(onKey);
  return <span />;
}

describe("useWindowKey", () => {
  it("hears the window's keys while mounted and stops after", () => {
    const heard = vi.fn();
    const { rerender } = render(<Listener onKey={(e) => heard(e.key)} />);
    fireEvent.keyDown(window, { key: "a" });
    expect(heard).toHaveBeenCalledWith("a");
    rerender(<span />);
    fireEvent.keyDown(window, { key: "b" });
    expect(heard.mock.calls).toEqual([["a"]]);
  });

  it("calls the newest handler after the component is drawn again", () => {
    const first = vi.fn();
    const second = vi.fn();
    const { rerender } = render(<Listener onKey={first} />);
    rerender(<Listener onKey={second} />);
    fireEvent.keyDown(window, { key: "x" });
    expect(first).not.toHaveBeenCalled();
    expect(second).toHaveBeenCalledTimes(1);
  });
});
