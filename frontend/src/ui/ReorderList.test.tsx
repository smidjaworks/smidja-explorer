import { createEvent, fireEvent, render, screen } from "@testing-library/preact";
import type { JSX } from "preact";
import { useState } from "preact/hooks";
import { describe, expect, it, vi } from "vitest";
import { droppedAt, ReorderList, type ReorderItem } from "./ReorderList";

const tags: readonly ReorderItem<string>[] = [
  { key: "yae", label: "Yae Miko", icon: "mask", count: "1,947" },
  { key: "zer", label: "zeronis", icon: "pencil" },
  { key: "cos", label: "cosplay", icon: "target" },
];

const HINT = "Drag, or Ctrl+Shift+Up and Down, to order";

export interface OrderedProps {
  onMove?: (key: string, to: number) => void;
}

/** A list that keeps its order, as a screen does. */
function Ordered({ onMove }: OrderedProps): JSX.Element {
  const [items, setItems] = useState(tags);
  const move = (key: string, to: number): void => {
    onMove?.(key, to);
    const rest = items.filter((i) => i.key !== key);
    const item = items.find((i) => i.key === key);
    if (item) setItems([...rest.slice(0, to), item, ...rest.slice(to)]);
  };
  return <ReorderList items={items} onMove={move} moveHint={HINT} aria-label="Shown first" />;
}

const press = (name: string): HTMLElement => screen.getByRole("button", { name: new RegExp(name) });
const labels = (): (string | null)[] =>
  Array.from(document.querySelectorAll(".ap-reorder__press .ap-row__label")).map((e) => e.textContent);

/** A drag event over a row 32px tall at the top of the page, at `y`. */
function dragAt(type: "dragOver" | "drop", el: Element, y: number): void {
  el.getBoundingClientRect = () => ({ top: 0, bottom: 32, height: 32, left: 0, right: 100, width: 100 }) as DOMRect;
  const event = createEvent[type](el);
  Object.defineProperty(event, "clientY", { value: y });
  fireEvent(el, event);
}

describe("ReorderList", () => {
  it("drops a row on a line counting the place it leaves", () => {
    expect(droppedAt(0, 3)).toBe(2);
    expect(droppedAt(3, 1)).toBe(1);
  });

  it("draws each row as one press, with its icon, label and count, the hint under the list as its description", () => {
    render(<Ordered />);
    expect(screen.getByRole("list", { name: "Shown first" })).toBeTruthy();
    expect(labels()).toEqual(["Yae Miko", "zeronis", "cosplay"]);
    expect(screen.getByText("1,947").className).toContain("ap-row__count");
    const hint = screen.getByText(HINT);
    expect(press("zeronis").getAttribute("aria-describedby")).toBe(hint.id);
  });

  it("draws a person's face in place of the icon, round at the icon's size", () => {
    const people: readonly ReorderItem<string>[] = [
      {
        key: "mira",
        label: "Mira Hoshi",
        icon: "user",
        face: { src: "/thumb/7?v=1", place: { width: 64, height: 48, left: -20, top: -8 } },
      },
      { key: "jun", label: "Jun Park", icon: "user" },
    ];
    const { container } = render(<ReorderList items={people} aria-label="People" />);
    const rows = container.querySelectorAll(".ap-reorder__press");
    const cut = rows[0]?.querySelector<HTMLElement>(".ap-cutout--round");
    expect(cut?.style.width).toBe("16px");
    expect(cut?.querySelector("img")?.getAttribute("src")).toBe("/thumb/7?v=1");
    expect(rows[0]?.querySelector(".ap-icon")).toBeNull();
    expect(rows[1]?.querySelector(".ap-cutout")).toBeNull();
    expect(rows[1]?.querySelector(".ap-icon")).not.toBeNull();
  });

  it("draws a row's own control after its press and before its cross, outside the press", () => {
    const onRemove = vi.fn();
    const onPress = vi.fn();
    const items: readonly ReorderItem<string>[] = [{ key: "src", label: "Source", end: <button>Folded</button> }];
    render(
      <ReorderList
        items={items}
        onPress={onPress}
        onRemove={onRemove}
        removeLabel={(n) => `Hide ${n}`}
        aria-label="Parts"
      />,
    );
    const end = screen.getByRole("button", { name: "Folded" });
    expect(end.parentElement?.className).toBe("ap-reorder__end");
    expect(end.parentElement?.previousElementSibling?.className).toContain("ap-reorder__press");
    expect(end.parentElement?.nextElementSibling?.getAttribute("aria-label")).toBe("Hide Source");
    fireEvent.click(end);
    expect(onPress).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole("button", { name: "Hide Source" }));
    expect(onRemove).toHaveBeenCalledWith("src");
  });

  it("moves the focused row with Ctrl+Shift+Up and Down, the focus going with it, held at the ends", () => {
    const onMove = vi.fn();
    render(<Ordered onMove={onMove} />);
    press("Yae Miko").focus();
    fireEvent.keyDown(press("Yae Miko"), { key: "ArrowDown", ctrlKey: true, shiftKey: true });
    expect(onMove).toHaveBeenLastCalledWith("yae", 1);
    expect(labels()).toEqual(["zeronis", "Yae Miko", "cosplay"]);
    expect(document.activeElement).toBe(press("Yae Miko"));
    fireEvent.keyDown(press("zeronis"), { key: "ArrowUp", ctrlKey: true, shiftKey: true });
    fireEvent.keyDown(press("cosplay"), { key: "ArrowDown", ctrlKey: true, shiftKey: true });
    expect(onMove).toHaveBeenCalledTimes(1);
  });

  it("leaves the focus where it went when the screen refused a move, drawn again with a new list", () => {
    const onMove = vi.fn();
    const { rerender } = render(<ReorderList items={tags} onMove={onMove} aria-label="Shown first" />);
    press("Yae Miko").focus();
    fireEvent.keyDown(press("Yae Miko"), { key: "ArrowDown", ctrlKey: true, shiftKey: true });
    expect(onMove).toHaveBeenCalledWith("yae", 1);
    rerender(<ReorderList items={[...tags]} onMove={onMove} aria-label="Shown first" />);
    press("cosplay").focus();
    rerender(<ReorderList items={[...tags]} onMove={onMove} aria-label="Shown first" />);
    expect(document.activeElement).toBe(press("cosplay"));
  });

  it("leaves plain arrows and other keys to the screen", () => {
    const onMove = vi.fn();
    const onKeyDown = vi.fn();
    render(<ReorderList items={tags} onMove={onMove} onKeyDown={onKeyDown} aria-label="Pins" />);
    fireEvent.keyDown(press("zeronis"), { key: "ArrowDown" });
    fireEvent.keyDown(press("zeronis"), { key: "F2" });
    expect(onMove).not.toHaveBeenCalled();
    expect(onKeyDown.mock.calls.map((c: unknown[]) => c[0])).toEqual(["zer", "zer"]);
  });

  it("shows the drop line where a dragged row would go and moves it there on the drop", () => {
    const onMove = vi.fn();
    render(<ReorderList items={tags} onMove={onMove} aria-label="Shown first" />);
    const rows = screen.getAllByRole("listitem");
    const [first, second, third] = rows;
    if (!first || !second || !third) throw new Error("three rows");
    fireEvent.dragStart(third);
    expect(third.className).toContain("is-dragged");
    dragAt("dragOver", second, 4); // top half: before zeronis
    const items = screen.getAllByRole("listitem", { hidden: true });
    expect(items[1]?.className).toBe("ap-drop-line");
    dragAt("dragOver", first, 30); // bottom half: after Yae Miko, the same line
    expect(document.querySelectorAll(".ap-drop-line")).toHaveLength(1);
    dragAt("drop", first, 30);
    expect(onMove).toHaveBeenCalledWith("cos", 1);
    expect(document.querySelector(".ap-drop-line")).toBeNull();
    expect(document.querySelector(".is-dragged")).toBeNull();
  });

  it("moves a row dragged down to the place before the line, and clears on the end of a drag", () => {
    const onMove = vi.fn();
    render(<ReorderList items={tags} onMove={onMove} aria-label="Shown first" />);
    const [first, , third] = screen.getAllByRole("listitem");
    if (!first || !third) throw new Error("rows");
    fireEvent.dragStart(first);
    dragAt("dragOver", third, 30);
    dragAt("drop", third, 30);
    expect(onMove).toHaveBeenCalledWith("yae", 2);
    fireEvent.dragStart(first);
    dragAt("dragOver", third, 4);
    fireEvent.dragEnd(first);
    expect(document.querySelector(".ap-drop-line")).toBeNull();
  });

  it("ignores a drag that did not start in the list, drawing the line the screen keeps", () => {
    const onMove = vi.fn();
    const { rerender } = render(<ReorderList items={tags} onMove={onMove} aria-label="Pins" />);
    const [first] = screen.getAllByRole("listitem");
    if (!first) throw new Error("row");
    dragAt("dragOver", first, 4);
    expect(document.querySelector(".ap-drop-line")).toBeNull();
    rerender(<ReorderList items={tags} onMove={onMove} dropAt={3} aria-label="Pins" />);
    expect(document.querySelector(".ap-reorder__list")?.lastElementChild?.className).toBe("ap-drop-line");
  });

  it("names each cross by its row and hands the key over", () => {
    const onRemove = vi.fn();
    render(
      <ReorderList
        items={tags}
        onRemove={onRemove}
        removeLabel={(name) => `Stop showing ${name} first`}
        aria-label="Shown first"
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: "Stop showing zeronis first" }));
    expect(onRemove).toHaveBeenCalledWith("zer");
  });

  it("says its empty line with no rows, and no hint", () => {
    render(<ReorderList items={[]} moveHint={HINT} empty="None chosen yet." aria-label="Shown first" />);
    expect(screen.getByText("None chosen yet.")).toBeTruthy();
    expect(screen.queryByRole("list")).toBeNull();
    expect(screen.queryByText(HINT)).toBeNull();
  });

  it("presses, opens a menu and a middle click on a row, and draws the screen's field in place of one", () => {
    const onPress = vi.fn();
    const onMenu = vi.fn();
    const onMiddle = vi.fn();
    render(
      <ReorderList
        items={[
          { key: 1, label: "Art", current: true, tint: "warm" },
          { key: 2, label: "Poses" },
        ]}
        onPress={onPress}
        onContextMenu={onMenu}
        onMiddleClick={onMiddle}
        editing={{ key: 2, field: <input aria-label="Name" /> }}
        aria-label="Pins"
      />,
    );
    const art = press("Art");
    expect(art.getAttribute("aria-current")).toBe("page");
    expect(art.className).toContain("ap-reorder__press--warm");
    fireEvent.click(art);
    fireEvent.contextMenu(art);
    fireEvent(art, new MouseEvent("auxclick", { bubbles: true, button: 1 }));
    expect(onPress.mock.calls[0]?.[0]).toBe(1);
    expect(onMenu.mock.calls[0]?.[0]).toBe(1);
    expect(onMiddle).toHaveBeenCalledWith(1);
    expect(screen.getByRole("textbox", { name: "Name" })).toBeTruthy();
  });

  it("draws a pressed row as current with aria-pressed, and an alert count as a Badge", () => {
    const rows: ReorderItem<string>[] = [
      { key: "a", label: "Pixiv", pressed: true },
      { key: "b", label: "Missing files", count: "3", alert: true },
    ];
    render(<ReorderList items={rows} onMove={vi.fn()} aria-label="Rows" />);
    expect(press("Pixiv").getAttribute("aria-pressed")).toBe("true");
    expect(press("Pixiv").className).toContain("is-current");
    expect(screen.getByText("3").className).toContain("ap-badge--alert");
  });

  it("does not drag its rows without onMove", () => {
    render(<ReorderList items={tags} aria-label="Most used" />);
    const row = press("zeronis").closest("li");
    expect(row?.getAttribute("draggable")).not.toBe("true");
    expect(row?.className).toContain("is-fixed");
  });

  it("gives a row's own drop what is not a row of the list, and keeps a row dragged within for the order", () => {
    const onDrop = vi.fn();
    const onMove = vi.fn();
    const rows: ReorderItem<string>[] = tags.map((t) => ({
      ...t,
      drop: { over: t.key === "cos", onDragOver: vi.fn(), onDrop },
    }));
    render(<ReorderList items={rows} onMove={onMove} aria-label="Collections" />);
    const cos = press("cosplay").closest("li");
    expect(cos?.className).toContain("is-over");
    if (!cos) throw new Error("no row");
    dragAt("drop", cos, 10);
    expect(onDrop).toHaveBeenCalledTimes(1);
    const yae = press("Yae Miko").closest("li");
    if (!yae) throw new Error("no row");
    fireEvent.dragStart(yae);
    dragAt("dragOver", cos, 30);
    dragAt("drop", cos, 30);
    expect(onMove).toHaveBeenCalledWith("yae", 2);
    expect(onDrop).toHaveBeenCalledTimes(1);
  });
});
