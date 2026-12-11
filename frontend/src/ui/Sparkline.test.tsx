import { render, screen } from "@testing-library/preact";
import { describe, expect, it } from "vitest";
import { Sparkline } from "./Sparkline";

describe("Sparkline", () => {
  it("draws a line with a dot on the last value, named by its label and its tooltip", () => {
    const { container } = render(
      <Sparkline values={[10, 20, 15]} title="10 to 20 ms" aria-label="Thumbnail: 10 to 20 ms" />,
    );
    const svg = screen.getByRole("img", { name: "Thumbnail: 10 to 20 ms" });
    expect(svg.getAttribute("width")).toBe("96");
    expect(svg.querySelector("title")?.textContent).toBe("10 to 20 ms");
    expect(container.querySelector(".ap-spark__line")?.getAttribute("points")?.split(" ")).toHaveLength(3);
    expect(container.querySelector(".ap-spark__dot")).not.toBeNull();
  });

  it("draws a bar per value from the foot given, and a limit with the tone past it", () => {
    const { container } = render(
      <Sparkline kind="bars" min={0} limit={250} tone="warn" values={[100, 300]} aria-label="Queries" />,
    );
    expect(container.querySelectorAll(".ap-spark__bar")).toHaveLength(2);
    expect(container.querySelector(".ap-spark__limit")).not.toBeNull();
    expect(container.querySelector("svg")?.getAttribute("class")).toBe("ap-spark ap-spark--warn");
  });

  it("with nothing measured draws the dashed empty line", () => {
    const { container } = render(<Sparkline values={[]} aria-label="Not measured yet" />);
    expect(container.querySelector(".ap-spark--empty")?.getAttribute("aria-label")).toBe("Not measured yet");
    expect(container.querySelector("svg")).toBeNull();
  });

  it("keeps its size while empty: px, which Preact does not add to a number", () => {
    const { container } = render(<Sparkline values={[]} width={120} height={24} aria-label="Not measured yet" />);
    const empty = container.querySelector<HTMLElement>(".ap-spark--empty");
    expect([empty?.style.width, empty?.style.height]).toEqual(["120px", "24px"]);
  });
});
