import { render } from "@testing-library/preact";
import { describe, expect, it } from "vitest";
import { Progress } from "./Progress";

describe("Progress", () => {
  it("draws how far a job is", () => {
    const { container } = render(<Progress value={25} label="Checking 25 of 100" />);
    const bar = container.querySelector('[role="progressbar"]');
    expect(bar?.getAttribute("aria-valuenow")).toBe("25");
    expect(container.querySelector(".ap-progress--going")).toBeNull();
  });

  it("moves with no value, a job whose length is not known", () => {
    const { container } = render(<Progress label="Checking links" />);
    const bar = container.querySelector('[role="progressbar"]');
    expect(container.querySelector(".ap-progress--going")).not.toBeNull();
    expect(bar?.hasAttribute("aria-valuenow")).toBe(false);
    expect(bar?.getAttribute("aria-busy")).toBe("true");
  });
});
