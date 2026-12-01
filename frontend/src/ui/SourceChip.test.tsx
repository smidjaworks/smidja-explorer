import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { SourceChip } from "./SourceChip";

describe("SourceChip", () => {
  it("says the source, its detail and its score, with the source's icon", () => {
    const { container } = render(
      <SourceChip
        source="description"
        label="Image model"
        detail="SigLIP 2"
        score="92%"
        title="Matched the description"
      />,
    );
    const chip = container.querySelector(".ap-source--description");
    expect(chip?.tagName).toBe("SPAN");
    expect(chip?.getAttribute("title")).toBe("Matched the description");
    expect(container.querySelector(".ap-source__label")?.textContent).toBe("Image model");
    expect(container.querySelector(".ap-source__detail")?.textContent).toBe("SigLIP 2");
    expect(container.querySelector(".ap-source__score")?.textContent).toBe("92%");
    expect(chip?.querySelector("svg")).not.toBeNull();
  });

  it("leaves out what is not given", () => {
    const { container } = render(<SourceChip source="filename" label="File name" />);
    expect(container.querySelector(".ap-source__detail")).toBeNull();
    expect(container.querySelector(".ap-source__score")).toBeNull();
  });

  it("is a button with onClick", () => {
    const onClick = vi.fn<() => void>();
    render(<SourceChip source="tagger" label="Tagger" detail="WD" onClick={onClick} />);
    fireEvent.click(screen.getByRole("button", { name: /Tagger/ }));
    expect(onClick).toHaveBeenCalledOnce();
  });
});
