import { render, screen } from "@testing-library/preact";
import { describe, expect, it } from "vitest";
import { Button } from "./Button";
import { Card } from "./Card";

describe("Card", () => {
  it("holds a flush level 3 title, what it holds, then its actions", () => {
    const { container } = render(
      <Card title="Graphics card" note="Suggested to keep" actions={<Button size="sm">Check again</Button>}>
        <span>NVIDIA GeForce RTX 4070</span>
      </Card>,
    );
    const card = container.querySelector(".ap-card");
    const [head, body, foot] = [...(card?.children ?? [])];
    expect(head?.className).toContain("ap-heading--l3");
    expect(head?.className).toContain("ap-heading--flush");
    expect(screen.getByRole("heading", { level: 3 }).textContent).toBe("Graphics card");
    expect(head?.textContent).toContain("Suggested to keep");
    expect(body?.textContent).toBe("NVIDIA GeForce RTX 4070");
    expect(foot?.className).toBe("ap-card__actions");
    expect(foot?.textContent).toBe("Check again");
  });

  it("is named by its label when it has no title, and has no foot without actions", () => {
    render(
      <Card aria-label="A copy">
        <span>2.4 MB</span>
      </Card>,
    );
    const card = screen.getByRole("region", { name: "A copy" });
    expect(card.querySelector(".ap-heading")).toBeNull();
    expect(card.querySelector(".ap-card__actions")).toBeNull();
  });
});
