import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { ExtensionCard } from "./ExtensionCard";

describe("ExtensionCard", () => {
  it("opens its page by the name, and its one quiet button is a press of its own", () => {
    const onOpen = vi.fn();
    const onAction = vi.fn();
    render(
      <ExtensionCard
        name="Dead link checker"
        publisher="smidja"
        source="smidja marketplace"
        summary="Checks the addresses your pictures were saved from."
        icon="external"
        level="reviewed"
        levelLabel="Reviewed"
        levelDetail="0.2.0"
        action="Install"
        onAction={onAction}
        onOpen={onOpen}
      />,
    );
    const card = screen.getByRole("article", { name: "Dead link checker" });
    expect(card.textContent).toContain("smidja · smidja marketplace");
    expect(card.textContent).toContain("Reviewed");
    fireEvent.click(screen.getByRole("button", { name: "Dead link checker" }));
    expect(onOpen).toHaveBeenCalledTimes(1);
    fireEvent.click(screen.getByRole("button", { name: "Install" }));
    expect(onAction).toHaveBeenCalledTimes(1);
    expect(onOpen).toHaveBeenCalledTimes(1);
  });

  it("shows at most one state, and a row in one line", () => {
    const { container } = render(
      <ExtensionCard
        name="Rule engine"
        layout="row"
        state="update"
        stateLabel="0.4.0 to review"
        muted
        onOpen={() => {}}
      />,
    );
    const card = container.querySelector(".ap-extcard");
    expect(card?.className).toContain("ap-extcard--row");
    expect(card?.className).toContain("is-muted");
    expect(container.querySelectorAll(".ap-status")).toHaveLength(1);
    expect(screen.getByText("0.4.0 to review")).toBeTruthy();
    expect(container.querySelector(".ap-trust")).toBeNull();
  });
});
