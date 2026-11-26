import { render, screen } from "@testing-library/preact";
import { describe, expect, it } from "vitest";
import { Heading } from "./Heading";

describe("Heading", () => {
  it("draws the title as a heading, and the words, count and line given", () => {
    const { container } = render(
      <Heading title="26 Nov 2026, 14:02 to 14:12" meta="Pixiv · Refs\Armor" count="37 files">
        A line under it
      </Heading>,
    );
    expect(screen.getByRole("heading", { level: 2, name: "26 Nov 2026, 14:02 to 14:12" })).toBeTruthy();
    expect(container.querySelector(".ap-heading__meta")?.textContent).toBe("Pixiv · Refs\\Armor");
    expect(container.querySelector(".ap-heading__count")?.textContent).toBe("37 files");
    expect(container.querySelector(".ap-heading__body")?.textContent).toBe("A line under it");
  });

  it("leaves out what is not given", () => {
    const { container } = render(<Heading title="3 copies of the same picture" />);
    expect(container.querySelector(".ap-heading__meta")).toBeNull();
    expect(container.querySelector(".ap-heading__count")).toBeNull();
    expect(container.querySelector(".ap-heading__body")).toBeNull();
  });
});
