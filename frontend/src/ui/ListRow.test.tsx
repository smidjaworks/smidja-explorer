import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { Field } from "./Field";
import { ListRow } from "./ListRow";

describe("ListRow", () => {
  it("draws a cell per value, numbers in count type when asked", () => {
    render(<ListRow cells={["a.png", { text: "3.1 MB", mono: true }, 12]} />);
    const cells = screen.getAllByRole("cell");
    expect(cells.map((c) => c.textContent)).toEqual(["a.png", "3.1 MB", "12"]);
    expect(cells[1]?.className).toBe("ap-mono");
    expect(screen.queryByRole("button")).toBeNull();
  });

  it("draws grid cells in a grid", () => {
    render(<ListRow grid cells={["a.png", "3.1 MB"]} />);
    expect(screen.getAllByRole("gridcell")).toHaveLength(2);
    expect(screen.queryByRole("cell")).toBeNull();
  });

  it("marks the selected row", () => {
    render(<ListRow selected cells={["a.png"]} />);
    const row = screen.getByRole("row");
    expect(row.getAttribute("aria-selected")).toBe("true");
    expect(row.className).toContain("is-selected");
  });

  it("holds a Field in its name cell, the row being renamed, typing into it", () => {
    const onChange = vi.fn<(text: string) => void>();
    render(
      <ListRow
        selected
        cells={[{ text: <Field aria-label="New name" value="a" onChange={onChange} /> }, "3.1 MB", "Today"]}
      />,
    );
    const [name, size] = screen.getAllByRole("cell");
    const field = screen.getByRole("textbox", { name: "New name" });
    expect(name?.contains(field)).toBe(true);
    expect(size?.textContent).toBe("3.1 MB");
    fireEvent.input(field, { target: { value: "b" } });
    expect(onChange).toHaveBeenLastCalledWith("b");
  });

  it("draws the header's cells as column headers, plain text without onClick", () => {
    render(<ListRow header cells={["Name", "Size"]} />);
    expect(screen.getAllByRole("columnheader").map((c) => c.textContent)).toEqual(["Name", "Size"]);
    expect(screen.queryByRole("button")).toBeNull();
  });

  it("makes a header cell with onClick a button that calls it", () => {
    const byName = vi.fn<() => void>();
    const bySize = vi.fn<() => void>();
    render(<ListRow header cells={[{ text: "Name", onClick: byName }, "Kind", { text: "Size", onClick: bySize }]} />);
    expect(screen.getAllByRole("button").map((b) => b.textContent)).toEqual(["Name", "Size"]);
    fireEvent.click(screen.getByRole("button", { name: "Size" }));
    expect(bySize).toHaveBeenCalledTimes(1);
    expect(byName).not.toHaveBeenCalled();
  });

  it("says which column the table is sorted by, and which way", () => {
    render(<ListRow header cells={[{ text: "Name", sort: "descending", onClick: () => undefined }, "Size"]} />);
    const [name, size] = screen.getAllByRole("columnheader");
    expect(name?.getAttribute("aria-sort")).toBe("descending");
    expect(size?.hasAttribute("aria-sort")).toBe(false);
  });

  it("gives a row that must stand out its tone's bar, and a cell its tone's colour", () => {
    render(
      <ListRow tone="danger" cells={["a.png", { text: "Failed", tone: "danger" }, { text: "Done", tone: "ok" }]} />,
    );
    expect(screen.getByRole("row").className).toContain("ap-lrow--danger");
    const cells = screen.getAllByRole("cell");
    expect(cells[1]?.className).toBe("ap-lrow__cell--danger");
    expect(cells[2]?.className).toBe("ap-lrow__cell--ok");
    expect(cells[0]?.hasAttribute("class")).toBe(false);
  });

  it("gives the header no tone", () => {
    render(<ListRow header tone="warn" cells={["Name"]} />);
    expect(screen.getByRole("row").className).not.toContain("ap-lrow--warn");
  });

  it("makes a body cell's words a press of their own, its clicks and keys kept from the row", () => {
    const press = vi.fn();
    const row = vi.fn();
    const keys = vi.fn();
    render(
      <div onKeyDown={keys}>
        <ListRow
          cells={["miku", { text: "38", mono: true, align: "end", onClick: press, pressLabel: "Review 38" }]}
          onClick={row}
          onDblClick={row}
        />
      </div>,
    );
    const button = screen.getByRole("button", { name: "Review 38" });
    expect(button.getAttribute("title")).toBe("Review 38");
    fireEvent.click(button);
    fireEvent.dblClick(button);
    fireEvent.keyDown(button, { key: "Enter" });
    fireEvent.keyDown(button, { key: " " });
    expect(press).toHaveBeenCalledTimes(1);
    expect(row).not.toHaveBeenCalled();
    expect(keys).not.toHaveBeenCalled();
  });

  it("wraps a body row's sentences, never the header", () => {
    render(
      <>
        <ListRow header wrap cells={["What"]} />
        <ListRow wrap cells={["Colours"]} />
      </>,
    );
    const [head, body] = screen.getAllByRole("row");
    expect(head?.className).not.toContain("ap-lrow--wrap");
    expect(body?.className).toContain("ap-lrow--wrap");
  });

  it("draws a row of two lines, its cell with lines: 2 running onto the second, never the header", () => {
    render(
      <>
        <ListRow header lines={2} cells={["Name", "Description"]} />
        <ListRow lines={2} cells={["a.png", { text: "A knight at dusk", lines: 2 }]} />
        <ListRow cells={["b.png", { text: "One line", lines: 2 }]} />
      </>,
    );
    const [head, two, one] = screen.getAllByRole("row");
    expect(head?.className).not.toContain("ap-lrow--two");
    expect(two?.className).toContain("ap-lrow--two");
    expect(one?.className).not.toContain("ap-lrow--two");
    const cells = screen.getAllByRole("cell");
    expect(cells[1]?.className).toBe("ap-lrow__cell--two");
    expect(cells[0]?.hasAttribute("class")).toBe(false);
    expect(cells[3]?.hasAttribute("class")).toBe(false);
  });

  it("sets a cell at the end of its column, the header's arrow before its words there", () => {
    render(
      <>
        <ListRow header cells={["Name", { text: "Files", align: "end", sort: "descending" }]} />
        <ListRow cells={["a.png", { text: 12, mono: true, align: "end" }]} />
      </>,
    );
    const files = screen.getAllByRole("columnheader")[1];
    expect(files?.className).toBe("is-end");
    expect(files?.firstElementChild?.getAttribute("class")).toBe("ap-icon ap-lrow__dir is-down");
    expect(screen.getAllByRole("cell")[1]?.className).toBe("ap-mono is-end");
  });

  it("puts the arrow after the words of a column at the start, up for ascending", () => {
    render(<ListRow header cells={[{ text: "Name", sort: "ascending", onClick: () => undefined }]} />);
    const button = screen.getByRole("button", { name: "Name" });
    expect(button.lastElementChild?.getAttribute("class")).toBe("ap-icon ap-lrow__dir");
  });

  it("takes a drop given drop: the outline while over, Explorer's attributes, the drag's handlers; a header never", () => {
    const onDragOver = vi.fn<(event: DragEvent) => void>();
    const files = { "data-file-drop-target": "", "data-drop-tag": "12" };
    const { rerender } = render(<ListRow cells={["Yae Miko"]} drop={{ files, onDragOver }} />);
    const row = screen.getByRole("row");
    expect(row.className).toContain("ap-drop");
    expect(row.className).not.toContain("is-over");
    expect(row.getAttribute("data-drop-tag")).toBe("12");
    fireEvent.dragOver(row);
    expect(onDragOver).toHaveBeenCalledOnce();
    rerender(<ListRow cells={["Yae Miko"]} drop={{ over: true }} />);
    expect(screen.getByRole("row").className).toContain("is-over");
    rerender(<ListRow header cells={["Tag"]} drop={{ over: true, files }} />);
    expect(screen.getByRole("row").className).not.toContain("ap-drop");
    expect(screen.getByRole("row").hasAttribute("data-drop-tag")).toBe(false);
  });
});
