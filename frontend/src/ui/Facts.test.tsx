import { render } from "@testing-library/preact";
import { describe, expect, it } from "vitest";
import { Facts, factTracks } from "./Facts";

describe("Facts", () => {
  it("writes each fact as a label over its value and a note under it", () => {
    const { container } = render(
      <Facts
        items={[
          { label: "Waiting", value: "12,480", mono: true },
          { label: "Worker", value: "Ready", tone: "ok", note: "CUDA, 12 GB" },
        ]}
      />,
    );
    const list = container.querySelector("dl.ap-facts");
    const facts = [...(list?.querySelectorAll(".ap-fact") ?? [])];
    expect(facts.map((f) => f.querySelector("dt")?.textContent)).toEqual(["Waiting", "Worker"]);
    expect(facts[0]?.querySelector("dd")?.className).toBe("ap-mono");
    const values = [...(facts[1]?.querySelectorAll("dd") ?? [])];
    expect(values.map((d) => [d.className, d.textContent])).toEqual([
      ["ap-fact__value--ok", "Ready"],
      ["ap-fact__note", "CUDA, 12 GB"],
    ]);
    expect(list?.getAttribute("style")).toBeNull();
  });

  it("lays the facts in at most the columns asked, fewer where a column would be narrower than column-xs", () => {
    expect(factTracks(4)).toBe(
      "repeat(auto-fit, minmax(max(var(--column-xs), calc((100% - 3 * var(--space-2)) / 4)), 1fr))",
    );
  });
});
