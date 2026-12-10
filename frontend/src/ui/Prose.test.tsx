import { render } from "@testing-library/preact";
import { describe, expect, it } from "vitest";
import { Prose } from "./Prose";

describe("Prose", () => {
  it("draws a paragraph or a block in body type by default", () => {
    const { container } = render(<Prose as="p">Found on pixiv</Prose>);
    const p = container.querySelector("p.ap-prose");
    expect(p?.textContent).toBe("Found on pixiv");
    expect(p?.classList.contains("ap-prose--reading")).toBe(false);
  });

  it("takes reading type and the muted colour", () => {
    const { container } = render(
      <Prose variant="reading" muted>
        <p>Long text</p>
      </Prose>,
    );
    const div = container.querySelector("div.ap-prose");
    expect(div?.classList.contains("ap-prose--reading")).toBe(true);
    expect(div?.classList.contains("ap-prose--muted")).toBe(true);
  });
});
