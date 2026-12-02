import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { RelationList } from "./RelationList";

describe("RelationList", () => {
  it("lists a row per tag, each a button with its name, word and count", () => {
    const opened = vi.fn<(index: number) => void>();
    const { container } = render(
      <RelationList
        title="Drawn by"
        items={[
          { name: "xyz", count: "34" },
          { name: "mira cos", count: "2", detail: "artist" },
        ]}
        onOpen={opened}
      />,
    );
    expect(container.querySelector(".ap-rel__title")?.textContent).toBe("Drawn by");
    const rows = screen.getAllByRole("button");
    expect(rows.map((r) => r.textContent)).toEqual(["xyz34", "mira cosartist2"]);
    fireEvent.click(rows[1] ?? document.body);
    expect(opened).toHaveBeenCalledWith(1);
  });

  it("shows the rest behind its last line", () => {
    const more = vi.fn<() => void>();
    render(<RelationList items={[{ name: "xyz", count: "34" }]} moreLabel="and 14 more" onMore={more} />);
    fireEvent.click(screen.getByRole("button", { name: "and 14 more" }));
    expect(more).toHaveBeenCalledTimes(1);
  });

  it("says so in one line when it has no rows", () => {
    const { container } = render(<RelationList title="Appears with" items={[]} empty="No other character yet" />);
    expect(container.querySelector(".ap-rel__empty")?.textContent).toBe("No other character yet");
    expect(container.querySelector("ul")).toBeNull();
    expect(screen.queryByRole("button")).toBeNull();
  });
});
