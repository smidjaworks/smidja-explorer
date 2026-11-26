import { fireEvent, render, screen } from "@testing-library/preact";
import { useState } from "preact/hooks";
import type { JSX } from "preact";
import { describe, expect, it } from "vitest";
import { SectionLabel } from "./SectionLabel";

/** A group of a sidebar that keeps its fold, as the sidebar does. */
function Group(): JSX.Element {
  const [open, setOpen] = useState<boolean>(true);
  return (
    <>
      <SectionLabel title="Sites" open={open} onToggle={setOpen} toggleLabel={open ? "Hide sites" : "Show sites"} />
      {open ? <p>Pixiv</p> : null}
    </>
  );
}

describe("SectionLabel", () => {
  it("is a heading alone without onToggle", () => {
    render(<SectionLabel title="Tags in the results" />);
    expect(screen.getByRole("heading", { level: 2, name: "Tags in the results" })).toBeTruthy();
    expect(screen.queryByRole("button")).toBeNull();
  });

  it("folds and opens its group from the button, which says what a press does and whether it is open", () => {
    render(<Group />);
    const hide = screen.getByRole("button", { name: "Hide sites" });
    expect(hide.getAttribute("aria-expanded")).toBe("true");
    expect(screen.getByText("Pixiv")).toBeTruthy();
    fireEvent.click(hide);
    const show = screen.getByRole("button", { name: "Show sites" });
    expect(show.getAttribute("aria-expanded")).toBe("false");
    expect(show.getAttribute("title")).toBe("Show sites");
    expect(screen.queryByText("Pixiv")).toBeNull();
    fireEvent.click(show);
    expect(screen.getByText("Pixiv")).toBeTruthy();
  });

  it("names the button by the title when no label is given", () => {
    render(<SectionLabel title="Batches" open={false} onToggle={() => undefined} />);
    expect(screen.getByRole("button", { name: "Batches" }).getAttribute("aria-expanded")).toBe("false");
  });
});
