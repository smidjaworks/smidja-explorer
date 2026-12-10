import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { drawBlocks, testHost } from "../../test/blockhost";
import { ViewBlocks } from "./ViewBlocks";
import { ViewFrame } from "./ViewFrame";
import type { Block, BlockType, View } from "./types";

const VIEW: View = {
  id: "matches",
  title: "3 matches",
  blocks: [{ type: "status", tone: "success", text: "Source saved" }],
};

describe("ViewFrame", () => {
  it("draws the view in the frame, with the head's menu in the app's words", () => {
    const onMenu = vi.fn<(value: string) => void>();
    render(
      <ViewFrame
        name="Source lookup"
        title="Source lookup"
        icon="search"
        view={VIEW}
        status={{ state: "ready" }}
        host={testHost()}
        onRetry={() => undefined}
        onMenu={onMenu}
      />,
    );
    expect(screen.getByRole("heading", { level: 3 }).textContent).toBe("Source lookup3 matches");
    expect(screen.getByText("Source saved")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "More for Source lookup" }));
    fireEvent.click(screen.getByRole("menuitem", { name: "Open log" }));
    expect(onMenu).toHaveBeenCalledWith("log");
  });

  it("counts the names the view's check found in the library as known tags", () => {
    const view: View = { ...VIEW, blocks: [{ type: "tags", names: ["dog"] }], knownTags: ["dog"] };
    const host = testHost();
    render(
      <ViewFrame name="N" title="T" view={view} status={{ state: "ready" }} host={host} onRetry={() => undefined} />,
    );
    fireEvent.click(screen.getByRole("button", { name: /dog/ }));
    expect(host.openTag).toHaveBeenCalledWith("dog");
  });

  it("says a failure in its words with Try again, and Start again for a tool the app starts", () => {
    const onRetry = vi.fn<() => void>();
    const onStart = vi.fn<() => void>();
    const { rerender } = render(
      <ViewFrame
        name="Source lookup"
        title="Source lookup"
        status={{ state: "failed", reason: "Took longer than 5 seconds." }}
        host={testHost()}
        onRetry={onRetry}
      />,
    );
    expect(screen.getByRole("alert").textContent).toContain("Source lookup could not answer");
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    expect(onRetry).toHaveBeenCalledOnce();
    rerender(
      <ViewFrame
        name="Source lookup"
        title="Source lookup"
        status={{ state: "unreachable", canStart: true }}
        host={testHost()}
        onRetry={onRetry}
        onStart={onStart}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: "Start again" }));
    expect(onStart).toHaveBeenCalledOnce();
  });

  it("gives what a tool needs as commands to copy; no From of its own (the dialog's foot says it)", () => {
    const host = testHost("viewer");
    render(
      <ViewFrame
        name="Tagger"
        title="Tagger"
        status={{ state: "needs", message: "Pillow is missing.", how: ["pip install pillow", "pip install numpy"] }}
        host={host}
        onRetry={() => undefined}
      />,
    );
    expect(screen.getByText("Pillow is missing.")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Copy" }));
    expect(host.copy).toHaveBeenCalledWith("pip install pillow\npip install numpy");
    expect(screen.queryByText("From Tagger")).toBeNull();
  });

  it("stands on a raised panel with a level 2 heading in a tab", () => {
    const { container } = render(
      <ViewFrame
        name="Batches"
        title="Batches"
        view={VIEW}
        status={{ state: "loading" }}
        host={testHost("tab")}
        onRetry={() => undefined}
      />,
    );
    expect(container.querySelector(".ap-bframe--panel")).not.toBeNull();
    expect(screen.getByRole("heading", { level: 2 })).toBeTruthy();
    expect(container.querySelector(".is-waiting")?.textContent).toContain("Source saved");
  });
});

describe("BlockView", () => {
  it("draws a type it does not know as the notice that the extension needs a newer app", () => {
    const unknown: { type: string } = { type: "graph" };
    const blocks: unknown[] = [unknown];
    const { container } = drawBlocks(blocks.filter((b): b is Block => typeof b === "object" && b !== null));
    expect(container.textContent).toBe("This extension needs a newer smidja explorer.");
  });

  it("keys blocks by id, so a patch that replaces one keeps the others' state", () => {
    const host = testHost();
    const first: Block[] = [
      { type: "text", id: "a", text: "one" },
      { type: "snippet", id: "b", text: "abc" },
    ];
    const { container, rerender } = render(<ViewBlocks blocks={first} host={host} />);
    fireEvent.click(screen.getByRole("button", { name: "Copy" }));
    rerender(<ViewBlocks blocks={[{ type: "text", id: "a", text: "two" }, first[1]!]} host={host} />);
    expect(container.textContent).toContain("two");
    expect(screen.getByRole("button").textContent).toContain("Copied");
  });

  it("names every block type of the schema", () => {
    const types: Record<BlockType, true> = {
      heading: true,
      text: true,
      snippet: true,
      fields: true,
      facts: true,
      status: true,
      notice: true,
      progress: true,
      empty: true,
      list: true,
      table: true,
      form: true,
      actions: true,
      section: true,
      card: true,
      image: true,
      chart: true,
      canvas: true,
      files: true,
      tags: true,
      swatches: true,
    };
    expect(Object.keys(types)).toHaveLength(21);
  });
});
