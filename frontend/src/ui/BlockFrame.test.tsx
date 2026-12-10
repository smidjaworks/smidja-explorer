import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { BlockFrame } from "./BlockFrame";
import { ExtensionIcon } from "./ExtensionIcon";

describe("BlockFrame", () => {
  it("heads the view with the mark, the place's title as a heading and the view's title in mute", () => {
    render(
      <BlockFrame title="Source lookup" viewTitle="3 matches" icon="search" loadingLabel="Loading">
        <p>blocks</p>
      </BlockFrame>,
    );
    const heading = screen.getByRole("heading", { level: 3 });
    expect(heading.textContent).toBe("Source lookup3 matches");
    expect(heading.querySelector(".ap-bframe__view")?.textContent).toBe("3 matches");
    expect(screen.getByRole("region", { name: "Source lookup" }).querySelector(".ap-bframe__body")?.textContent).toBe(
      "blocks",
    );
  });

  it("is a level 2 heading on a raised panel in a tab", () => {
    const { container } = render(<BlockFrame title="Batches" level={2} panel loadingLabel="Loading" />);
    expect(screen.getByRole("heading", { level: 2 })).toBeTruthy();
    expect(container.querySelector(".ap-bframe--panel")).not.toBeNull();
    expect(container.querySelector(".ap-bframe__title--l2")).not.toBeNull();
  });

  it("keeps the last view dimmed while a refresh loads, and draws three bars for a first load", () => {
    const { container, rerender } = render(
      <BlockFrame title="Source lookup" state="loading" loadingLabel="Loading">
        <p>last</p>
      </BlockFrame>,
    );
    expect(container.querySelector(".ap-bframe__body.is-waiting")?.textContent).toBe("last");
    expect(container.querySelector(".ap-bframe__wait")?.textContent).toBe("Loading");
    expect(container.querySelector("section")?.getAttribute("aria-busy")).toBe("true");
    rerender(<BlockFrame title="Source lookup" state="loading" loadingLabel="Loading" />);
    expect(container.querySelectorAll(".ap-bframe__skeleton span")).toHaveLength(3);
    expect(screen.getByRole("status", { name: "Loading" })).toBeTruthy();
  });

  it("draws a failed state in danger with the reason and its one button, as an alert", () => {
    const onAction = vi.fn<() => void>();
    const { container } = render(
      <BlockFrame
        title="Source lookup"
        state="failed"
        stateTitle="Source lookup could not answer"
        reason="Took longer than 5 seconds."
        action="Try again"
        onAction={onAction}
        loadingLabel="Loading"
      >
        <p>not shown</p>
      </BlockFrame>,
    );
    expect(container.querySelector(".ap-bframe__state--danger")).not.toBeNull();
    expect(screen.getByRole("alert").textContent).toContain("Took longer than 5 seconds.");
    expect(container.textContent).not.toContain("not shown");
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    expect(onAction).toHaveBeenCalledOnce();
  });

  it("gives each other state its tone, and what to run as a snippet to copy", () => {
    const onCopy = vi.fn<() => void>();
    const { container, rerender } = render(
      <BlockFrame
        title="Tagger"
        state="needs"
        stateTitle="Needs something to run"
        needs='pip install "pillow>=10"'
        copyLabel="Copy"
        copiedLabel="Copied"
        onCopy={onCopy}
        loadingLabel="Loading"
      />,
    );
    expect(container.querySelector(".ap-bframe__state--warn")).not.toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Copy" }));
    expect(onCopy).toHaveBeenCalledOnce();
    rerender(<BlockFrame title="Tagger" state="off" stateTitle="Tagger is switched off" loadingLabel="Loading" />);
    expect(container.querySelector(".ap-bframe__state--idle")).not.toBeNull();
    rerender(<BlockFrame title="Tagger" state="unreachable" stateTitle="Not reachable" loadingLabel="Loading" />);
    expect(container.querySelector(".ap-bframe__state--warn")).not.toBeNull();
  });

  it("folds as a part of the viewer's panel does: folded, only the head with its summary", () => {
    const onToggle = vi.fn<(open: boolean) => void>();
    const { container } = render(
      <BlockFrame
        title="Source lookup"
        defaultOpen={false}
        summary="Not asked yet"
        onToggle={onToggle}
        loadingLabel="Loading"
      >
        <p>blocks</p>
      </BlockFrame>,
    );
    const fold = screen.getByRole("button", { name: /Source lookup/ });
    expect(fold.getAttribute("aria-expanded")).toBe("false");
    expect(screen.getByRole("heading", { level: 3 }).contains(fold)).toBe(true);
    expect(container.textContent).toContain("Not asked yet");
    expect(container.textContent).not.toContain("blocks");
    fireEvent.click(fold);
    expect(onToggle).toHaveBeenCalledWith(true);
    expect(container.textContent).toContain("blocks");
  });

  it("opens its menu from the head and says the dialog's attribution under the body", () => {
    const onMenu = vi.fn<(value: string) => void>();
    render(
      <BlockFrame
        title="New rule"
        from="From Rule engine"
        menu={[{ value: "refresh", label: "Refresh" }]}
        menuLabel="More for Rule engine"
        onMenu={onMenu}
        loadingLabel="Loading"
      />,
    );
    expect(screen.getByText("From Rule engine").className).toBe("ap-bframe__from");
    fireEvent.click(screen.getByRole("button", { name: "More for Rule engine" }));
    fireEvent.click(screen.getByRole("menuitem", { name: "Refresh" }));
    expect(onMenu).toHaveBeenCalledWith("refresh");
  });
});

describe("ExtensionIcon", () => {
  it("is the system's icon, decorative beside the name, on a tile from 24 px", () => {
    const { container, rerender } = render(<ExtensionIcon name="search" />);
    const mark = container.querySelector(".ap-exticon");
    expect(mark?.getAttribute("aria-hidden")).toBe("true");
    expect(mark?.classList.contains("ap-exticon--tile")).toBe(false);
    rerender(<ExtensionIcon size={32} label="Source lookup" />);
    expect(screen.getByRole("img", { name: "Source lookup" }).classList.contains("ap-exticon--tile")).toBe(true);
  });

  it("draws the extension's picture, and falls back to the icon when it does not load", () => {
    const { container } = render(<ExtensionIcon src="/ext/lookup/icon.svg" size={24} />);
    const img = container.querySelector("img");
    expect(img?.getAttribute("src")).toBe("/ext/lookup/icon.svg");
    expect(container.querySelector(".ap-exticon--pic")).not.toBeNull();
    fireEvent.error(img!);
    expect(container.querySelector("img")).toBeNull();
    expect(container.querySelector(".ap-icon")).not.toBeNull();
  });

  it("tries a new picture again after one failed", () => {
    const { container, rerender } = render(<ExtensionIcon src="/ext/a/icon.svg" size={24} />);
    fireEvent.error(container.querySelector("img")!);
    rerender(<ExtensionIcon src="/ext/b/icon.svg" size={24} />);
    expect(container.querySelector("img")?.getAttribute("src")).toBe("/ext/b/icon.svg");
  });
});
