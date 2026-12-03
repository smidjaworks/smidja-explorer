import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { DownloadRow } from "./DownloadRow";

describe("DownloadRow", () => {
  it("draws the bar and Pause while it downloads, and pauses", () => {
    const onPause = vi.fn();
    const { container } = render(
      <DownloadRow
        name="PixAI tagger v0.9"
        detail="1.27 GB"
        state="downloading"
        status="Downloading"
        value={41}
        progress="520 MB of 1.27 GB"
        pauseLabel="Pause"
        onPause={onPause}
        resumeLabel="Resume"
      />,
    );
    const bar = screen.getByRole("progressbar", { name: "520 MB of 1.27 GB" });
    expect(bar.getAttribute("aria-valuenow")).toBe("41");
    expect(container.querySelector(".ap-download__detail")?.textContent).toBe("1.27 GB");
    expect(container.querySelector(".ap-status--idle")?.textContent).toBe("Downloading");
    expect(screen.queryByRole("button", { name: "Resume" })).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Pause" }));
    expect(onPause).toHaveBeenCalledOnce();
  });

  it("turns warn and offers Resume while paused", () => {
    const onResume = vi.fn();
    const { container } = render(
      <DownloadRow
        name="JoyTag"
        state="paused"
        status="Paused"
        value={63}
        pauseLabel="Pause"
        resumeLabel="Resume"
        onResume={onResume}
      />,
    );
    expect(container.querySelector(".ap-progress--warn")).not.toBeNull();
    expect(container.querySelector(".ap-status--warn")?.textContent).toBe("Paused");
    expect(screen.queryByRole("button", { name: "Pause" })).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Resume" }));
    expect(onResume).toHaveBeenCalledOnce();
  });

  it("has no bar when failed or done, says why in a line, and offers its one button", () => {
    const onAction = vi.fn();
    const { container } = render(
      <DownloadRow
        name="WD EVA02-Large v3"
        state="failed"
        status="Failed check"
        value={100}
        action="Try again"
        onAction={onAction}
      >
        The file is not the one the catalogue names.
      </DownloadRow>,
    );
    expect(screen.queryByRole("progressbar")).toBeNull();
    expect(container.querySelector(".ap-status--danger")?.textContent).toBe("Failed check");
    expect(container.querySelector(".ap-download__body")?.textContent).toBe(
      "The file is not the one the catalogue names.",
    );
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    expect(onAction).toHaveBeenCalledOnce();
  });

  it("leaves out what is not given", () => {
    const { container } = render(<DownloadRow name="GPU pack" state="done" />);
    expect(container.querySelector(".ap-download__detail")).toBeNull();
    expect(container.querySelector(".ap-status")).toBeNull();
    expect(container.querySelector(".ap-download__actions")).toBeNull();
    expect(container.querySelector(".ap-download__body")).toBeNull();
  });

  it("sets a mark beside the name, apart from the state", () => {
    const { container, rerender } = render(
      <DownloadRow name="SigLIP 2 so400m" mark="Recommended" state="done" status="Active" />,
    );
    const mark = container.querySelector(".ap-download__mark");
    expect(mark?.textContent).toBe("Recommended");
    expect(mark?.previousElementSibling?.textContent).toBe("SigLIP 2 so400m");
    expect(container.querySelector(".ap-status--ok")?.textContent).toBe("Active");
    rerender(<DownloadRow name="SigLIP 2 base" mark="" status="Not installed" />);
    expect(container.querySelector(".ap-download__mark")).toBeNull();
  });

  it("stands on the panel's ground on a raised card, on the raised one otherwise", () => {
    const { container, rerender } = render(<DownloadRow name="JoyTag" ground="panel" />);
    expect(container.querySelector(".ap-download--panel")).not.toBeNull();
    rerender(<DownloadRow name="JoyTag" />);
    expect(container.querySelector(".ap-download--panel")).toBeNull();
  });
});
