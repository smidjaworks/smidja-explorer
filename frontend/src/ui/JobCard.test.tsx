import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { JobCard } from "./JobCard";

describe("JobCard", () => {
  it("names the work, says its state with a bar while it works, and has its own buttons", () => {
    const pause = vi.fn();
    const failed = vi.fn();
    const { container } = render(
      <JobCard
        name="Thumbnails and embedded metadata"
        state="working"
        status="Working"
        count="380 of 2,410"
        value={380}
        max={2410}
        now="Files found in D:\Refs"
        actions={[
          { label: "Pause", icon: "pause", onClick: pause },
          { label: "9 failed", variant: "danger", onClick: failed },
        ]}
      />,
    );
    expect(screen.getByRole("region", { name: "Thumbnails and embedded metadata" })).toBeTruthy();
    expect(container.querySelector(".ap-status--ok")?.textContent).toBe("Working");
    expect(container.querySelector(".ap-job__count")?.textContent).toBe("380 of 2,410");
    const bar = screen.getByRole("progressbar", { name: "Thumbnails and embedded metadata" });
    expect(bar.getAttribute("aria-valuenow")).toBe("380");
    expect(container.querySelector(".ap-progress--warn")).toBeNull();
    expect(screen.getByText("Files found in D:\\Refs")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Pause" }));
    fireEvent.click(screen.getByRole("button", { name: "9 failed" }));
    expect(pause).toHaveBeenCalledOnce();
    expect(failed).toHaveBeenCalledOnce();
    expect(screen.getByRole("button", { name: "9 failed" }).className).toContain("ap-btn--danger");
  });

  it("marks a card paused by the owner with the pause icon, a bar at the left and a warn bar, with since when", () => {
    const { container } = render(
      <JobCard
        name="Search index"
        state="paused"
        status="Paused by you"
        reason="since 11:02"
        value={0}
        max={380}
        actions={[
          { label: "Resume", icon: "play", pressed: true, title: "Lets it start again", onClick: () => undefined },
        ]}
      />,
    );
    expect(container.querySelector(".ap-job--paused")).toBeTruthy();
    expect(container.querySelector(".ap-status--warn.ap-status--icon")).toBeTruthy();
    expect(container.querySelector(".ap-status__detail")?.textContent).toBe("since 11:02");
    expect(container.querySelector(".ap-progress--warn")).toBeTruthy();
    const toggle = screen.getByRole("button", { name: "Resume" });
    expect(toggle.getAttribute("aria-pressed")).toBe("true");
    expect(toggle.getAttribute("title")).toBe("Lets it start again");
    expect(toggle.className).toContain("ap-btn--quiet");
  });

  it("leaves aria-pressed off a button that is not a toggle", () => {
    render(<JobCard name="Export" status="Working" actions={[{ label: "Open", onClick: () => undefined }]} />);
    expect(screen.getByRole("button", { name: "Open" }).hasAttribute("aria-pressed")).toBe(false);
  });

  it("draws no bar while idle or failed, says what failed under it, and keeps at most three buttons", () => {
    const { container, rerender } = render(
      <JobCard name="Library check" status="Passed" count="Last finished 09:13" value={3} max={9} />,
    );
    expect(screen.queryByRole("progressbar")).toBeNull();
    expect(container.querySelector(".ap-job__actions")).toBeNull();
    rerender(
      <JobCard
        name="Photo tags"
        state="failed"
        status="Stopped: the worker stopped"
        value={3}
        max={9}
        actions={["A", "B", "C", "D"].map((label) => ({ label, onClick: () => undefined }))}
      >
        The other models go on.
      </JobCard>,
    );
    expect(screen.queryByRole("progressbar")).toBeNull();
    expect(container.querySelector(".ap-job--failed .ap-status--danger")).toBeTruthy();
    expect(container.querySelector(".ap-job__body")?.textContent).toBe("The other models go on.");
    expect(screen.getAllByRole("button").map((b) => b.textContent)).toEqual(["A", "B", "C"]);
  });
});
