// The places shown in their frames (boards 196, 197): a viewer's part stays
// while the next file's row is on its way and is asked about it once its
// kind is known, Start again asks again only when the tool started and a
// refusal shows in the frame, Switch on asks once, and a place is asked
// again when its extension becomes callable.

import { act, fireEvent, render, screen } from "@testing-library/preact";
import type { JSX } from "preact";
import { beforeEach, describe, expect, it, vi } from "vitest";
import * as api from "../api";
import type { Extension, ExtensionShown } from "../api";
import { list, refused } from "../extensionlist";
import { resetShown, shownFor } from "../extensionshown";
import * as meta from "../metadata";
import { extensionFixture } from "../test/fakeExtensions";
import { ExtensionShownFrame } from "./ExtensionShownFrame";
import { ViewerExtensions } from "./ViewerExtensions";

vi.mock("../api", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../api")>();
  return {
    ...actual,
    rows: vi.fn(() => Promise.resolve([])),
    showExtensionPlace: vi.fn(),
    closeExtensionDialog: vi.fn(() => Promise.resolve()),
    reachExtension: vi.fn(() => Promise.resolve()),
    switchExtension: vi.fn(() => Promise.resolve()),
  };
});
vi.mock("../notice", () => ({ say: vi.fn() }));

const VIEWER = { id: "source", in: "viewer", title: { en: "Source" }, kinds: ["image"] };
const TAB = { id: "map", in: "tab", title: { en: "Map" }, kinds: [] };

const answer = (over: Partial<ExtensionShown>): { done: Promise<ExtensionShown>; cancel: () => void } => ({
  done: Promise.resolve({
    shown: "",
    view: null,
    held: false,
    outside: false,
    failure: "",
    code: "",
    message: "",
    misfit: false,
    missingComponent: "",
    missingEntry: "",
    ...over,
  }),
  cancel: vi.fn(),
});

function given(over: Partial<Extension>): Extension {
  const e = extensionFixture({ granted: ["ui.viewer", "ui.tab"], places: [VIEWER, TAB], ...over });
  list.value = { on: true, extensions: [e], notice: null, profile: [], minLevel: "any" };
  return e;
}

describe("an extension's place in its frame", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    resetShown();
    meta.takePanel({ ...meta.panel.value, extensions: [] });
    vi.mocked(api.showExtensionPlace).mockImplementation(() => answer({ shown: "v", view: { id: "v", blocks: [] } }));
  });

  it("keeps a viewer's part while the next file's row is on its way, asking it about the new file once its kind is known", async () => {
    given({});
    meta.takePanel({ ...meta.panel.value, extensions: ["dead-links/source"] });
    const { rerender } = render(<ViewerExtensions id={7} kind="image" />);
    await act(() => Promise.resolve());
    rerender(<ViewerExtensions id={8} kind="" />);
    await act(() => Promise.resolve());
    expect(screen.getByText("Source")).toBeTruthy();
    const whys = (): unknown[] => vi.mocked(api.showExtensionPlace).mock.calls.map((c) => [c[0].why, c[0].file]);
    expect(whys()).toEqual([["shown", 7]]);
    rerender(<ViewerExtensions id={8} kind="image" />);
    await act(() => Promise.resolve());
    expect(whys()).toEqual([
      ["shown", 7],
      ["file", 8],
    ]);
  });

  it("asks again after Start again only when the tool started; a refusal shows in the frame, not in Settings", async () => {
    vi.mocked(api.showExtensionPlace).mockImplementation(() => answer({ failure: "refused" }));
    const e = given({ run: { ...extensionFixture({}).run, runtime: "node" } });
    const shown = shownFor("tab", e, TAB);
    shown.show("shown");
    render(<ExtensionShownFrame shown={shown} e={e} title="Map" />);
    vi.mocked(api.reachExtension).mockRejectedValueOnce(
      new Error("no", { cause: { code: "refused", reason: "extension_start", message: "" } }),
    );
    await act(() => Promise.resolve());
    const start = await screen.findByRole("button", { name: "Start again" });
    fireEvent.click(start);
    fireEvent.click(start); // a second press while the first runs does nothing
    await act(() => new Promise((r) => setTimeout(r, 0)));
    expect(api.reachExtension).toHaveBeenCalledOnce();
    expect(api.showExtensionPlace).toHaveBeenCalledTimes(1);
    expect(screen.getByText(/could not answer/)).toBeTruthy();
    expect(refused.value).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    await act(() => new Promise((r) => setTimeout(r, 0)));
    fireEvent.click(screen.getByRole("button", { name: "Start again" }));
    await act(() => new Promise((r) => setTimeout(r, 0)));
    expect(api.showExtensionPlace).toHaveBeenCalledTimes(3);
  });

  it("asks a place shown before again when its extension becomes callable, not a folded part", async () => {
    const on = given({});
    const shown = shownFor("tab", on, TAB);
    shown.show("shown");
    const { rerender } = render(<ExtensionShownFrame shown={shown} e={on} title="Map" />);
    await act(() => new Promise((r) => setTimeout(r, 0)));
    rerender(<ExtensionShownFrame shown={shown} e={given({ on: false })} title="Map" />);
    rerender(<ExtensionShownFrame shown={shown} e={given({ on: true })} title="Map" />);
    await act(() => new Promise((r) => setTimeout(r, 0)));
    expect(vi.mocked(api.showExtensionPlace).mock.calls.map((c) => c[0].why)).toEqual(["shown", "again"]);
    const part = shownFor("viewer", on, VIEWER);
    part.show("shown", 7);
    const folded = (e: Extension): JSX.Element => (
      <ExtensionShownFrame shown={part} e={e} title="Source" open={false} onToggle={() => undefined} />
    );
    const again = render(folded(given({ on: false })));
    again.rerender(folded(given({ on: true })));
    await act(() => new Promise((r) => setTimeout(r, 0)));
    expect(api.showExtensionPlace).toHaveBeenCalledTimes(3);
  });

  it("asks once after Switch on", async () => {
    vi.mocked(api.showExtensionPlace).mockImplementationOnce(() => ({
      done: Promise.reject(new Error("off", { cause: { code: "refused", reason: "extension_off", message: "" } })),
      cancel: vi.fn(),
    }));
    const off = given({ on: false });
    const shown = shownFor("tab", off, TAB);
    shown.show("shown");
    const { rerender } = render(<ExtensionShownFrame shown={shown} e={off} title="Map" />);
    await act(() => new Promise((r) => setTimeout(r, 0)));
    fireEvent.click(screen.getByRole("button", { name: "Switch on" }));
    await act(() => new Promise((r) => setTimeout(r, 0)));
    expect(api.switchExtension).toHaveBeenCalledWith("dead-links", true);
    rerender(<ExtensionShownFrame shown={shown} e={given({ on: true })} title="Map" />);
    await act(() => new Promise((r) => setTimeout(r, 0)));
    expect(api.showExtensionPlace).toHaveBeenCalledTimes(2);
  });
});
