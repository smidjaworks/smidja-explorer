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

  it("draws a large card with what it asks for, and the mark at 64", () => {
    const { container } = render(
      <ExtensionCard
        name="Source lookup"
        size="lg"
        asks={[{ icon: "cloud", label: "Reaches saucenao.com" }, { label: "Adds tags" }]}
        onOpen={() => {}}
      />,
    );
    expect(container.querySelector(".ap-extcard")?.className).toContain("ap-extcard--lg");
    expect(container.querySelectorAll(".ap-extcard__asks li")).toHaveLength(2);
    expect(container.querySelector<HTMLElement>(".ap-exticon")?.style.width).toBe("64px");
  });

  it("gives a list row its own switch, a press apart from the row's", () => {
    const onChange = vi.fn();
    const onOpen = vi.fn();
    const { container } = render(
      <ExtensionCard
        name="Tag translator"
        publisher="Kana Works"
        version="1.2.0"
        layout="list"
        toggle={{ checked: false, label: "Tag translator on", onChange }}
        muted
        onOpen={onOpen}
      />,
    );
    expect(container.querySelector(".ap-extcard")?.className).toContain("ap-extcard--list");
    expect(screen.getByRole("article").textContent).toContain("Kana Works · 1.2.0");
    fireEvent.click(screen.getByRole("switch", { name: "Tag translator on" }));
    expect(onChange).toHaveBeenCalledWith(true);
    expect(onOpen).not.toHaveBeenCalled();
  });
});
