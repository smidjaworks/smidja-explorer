import { render } from "@testing-library/preact";
import { describe, expect, it } from "vitest";
import { MediumBadge } from "./MediumBadge";

describe("MediumBadge", () => {
  it("is filled when confirmed, its tooltip the medium and the state", () => {
    const { container } = render(<MediumBadge stateLabel="confirmed">Photo</MediumBadge>);
    const badge = container.querySelector(".ap-medium");
    expect(badge?.classList.contains("ap-medium--suggested")).toBe(false);
    expect(badge?.getAttribute("title")).toBe("Photo, confirmed");
  });

  it("is dashed when suggested, with its confidence", () => {
    const { container } = render(
      <MediumBadge state="suggested" confidence="81%" stateLabel="suggested">
        Art
      </MediumBadge>,
    );
    expect(container.querySelector(".ap-medium--suggested")).not.toBeNull();
    expect(container.querySelector(".ap-medium__conf")?.textContent).toBe("81%");
  });

  it("shows no confidence when confirmed, and takes a tooltip of its own", () => {
    const { container } = render(
      <MediumBadge confidence="81%" title="Art, by you">
        Art
      </MediumBadge>,
    );
    expect(container.querySelector(".ap-medium__conf")).toBeNull();
    expect(container.querySelector(".ap-medium")?.getAttribute("title")).toBe("Art, by you");
  });
});
