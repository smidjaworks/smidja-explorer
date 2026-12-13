import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { PageNav } from "./PageNav";

describe("PageNav", () => {
  it("goes to the article before or after, each named by its word and its title", () => {
    const onPrev = vi.fn<() => void>();
    const onNext = vi.fn<() => void>();
    render(
      <PageNav
        aria-label="Other articles"
        prev={{ label: "Previous", title: "Look-alike groups" }}
        next={{ label: "Next", title: "Missing files" }}
        onPrev={onPrev}
        onNext={onNext}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: /Previous.*Look-alike groups/ }));
    fireEvent.click(screen.getByRole("button", { name: /Next.*Missing files/ }));
    expect(onPrev).toHaveBeenCalledTimes(1);
    expect(onNext).toHaveBeenCalledTimes(1);
  });

  it("keeps an empty place at the first article", () => {
    render(<PageNav aria-label="Other articles" next={{ label: "Next", title: "Missing files" }} />);
    expect(screen.getAllByRole("button")).toHaveLength(1);
  });
});
