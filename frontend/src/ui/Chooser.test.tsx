import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { Chooser, type ChooserItem, type ChooserProps, type ChooserWords } from "./Chooser";

const WORDS: ChooserWords = {
  path: "Where you are",
  list: "Folders and files",
  loading: "Loading",
  empty: "No files here",
  none: "Nothing matches",
  noneDetail: "Only names in hands and below are looked at.",
  failed: "Could not read this folder",
  failedDetail: "The disk D: is not connected.",
  retry: "Try again",
};

const ITEMS: readonly ChooserItem[] = [
  { key: "Refs/hands/grip", name: "grip studies", count: "48" },
  { key: "Refs/hands/poses", name: "poses", count: "230" },
  { key: ":1", name: "hand-study-01.jpg", kind: "file", src: "/thumb/1?v=a" },
  { key: ":2", name: "hand-study-02.jpg", kind: "file" },
  { key: ":3", name: "palm.png", kind: "file", detail: "archive" },
];

/** The mocks of what the chooser asks of its holder. */
function asks(): Required<Pick<ChooserProps, "onPick" | "onOpen" | "onUp" | "onChoose" | "onQuery" | "onMore">> {
  return {
    onPick: vi.fn<(key: string) => void>(),
    onOpen: vi.fn<(key: string) => void>(),
    onUp: vi.fn<() => void>(),
    onChoose: vi.fn<(key: string) => void>(),
    onQuery: vi.fn<(text: string) => void>(),
    onMore: vi.fn<() => void>(),
  };
}

const CRUMBS = ["Rule engine may see", "Refs", "hands"];

const row = (name: string | RegExp): HTMLElement => screen.getByRole("button", { name });

describe("Chooser", () => {
  it("draws the path with its badge, the rows with their counts, thumbnails and details, and its note", () => {
    const { container } = render(
      <Chooser pick="file" crumbs={CRUMBS} badge="3 files" items={ITEMS} value=":2" words={WORDS} note="Only these." />,
    );
    expect(screen.getByRole("navigation", { name: "Where you are" }).textContent).toContain("3 files");
    expect(row(/grip studies/).textContent).toContain("48");
    expect(
      row(/hand-study-01/)
        .querySelector(".ap-chooser__thumb img")
        ?.getAttribute("src"),
    ).toBe("/thumb/1?v=a");
    expect(row(/hand-study-02/).querySelector(".ap-chooser__thumb img")).toBeNull();
    expect(row(/palm/).textContent).toContain("archive");
    expect(row(/hand-study-02/).getAttribute("aria-pressed")).toBe("true");
    expect(row(/hand-study-01/).getAttribute("aria-pressed")).toBe("false");
    expect(container.querySelector(".ap-chooser__note")?.textContent).toBe("Only these.");
    expect(screen.queryByRole("textbox")).toBeNull();
  });

  it("has one tab stop among its rows: the picked row, else the first", () => {
    const { container, rerender } = render(<Chooser pick="file" crumbs={CRUMBS} items={ITEMS} words={WORDS} />);
    const stops = (): string[] =>
      Array.from(container.querySelectorAll<HTMLElement>('.ap-chooser__row[tabindex="0"]')).map(
        (el) => el.dataset["key"] ?? "",
      );
    expect(stops()).toEqual(["Refs/hands/grip"]);
    rerender(<Chooser pick="file" crumbs={CRUMBS} items={ITEMS} value=":2" words={WORDS} />);
    expect(stops()).toEqual([":2"]);
  });

  it("picks on a click, opens a folder and chooses a file on a double click", () => {
    const on = asks();
    render(<Chooser pick="file" crumbs={CRUMBS} items={ITEMS} words={WORDS} {...on} />);
    fireEvent.click(row(/poses/));
    expect(on.onPick).toHaveBeenCalledWith("Refs/hands/poses");
    fireEvent.dblClick(row(/poses/));
    expect(on.onOpen).toHaveBeenCalledWith("Refs/hands/poses");
    fireEvent.dblClick(row(/hand-study-01/));
    expect(on.onChoose).toHaveBeenCalledWith(":1");
  });

  it("moves the pick with the arrows, the ends and the letters, and asks for more at the last row", () => {
    const on = asks();
    render(<Chooser pick="file" crumbs={CRUMBS} items={ITEMS} value="Refs/hands/poses" words={WORDS} {...on} />);
    const at = row(/poses/);
    fireEvent.keyDown(at, { key: "ArrowDown" });
    expect(on.onPick).toHaveBeenLastCalledWith(":1");
    fireEvent.keyDown(at, { key: "ArrowUp" });
    expect(on.onPick).toHaveBeenLastCalledWith("Refs/hands/grip");
    fireEvent.keyDown(at, { key: "Home" });
    expect(on.onPick).toHaveBeenLastCalledWith("Refs/hands/grip");
    expect(on.onMore).not.toHaveBeenCalled();
    fireEvent.keyDown(at, { key: "End" });
    expect(on.onPick).toHaveBeenLastCalledWith(":3");
    expect(on.onMore).toHaveBeenCalledTimes(1);
    fireEvent.keyDown(at, { key: "g" });
    expect(on.onPick).toHaveBeenLastCalledWith("Refs/hands/grip");
    fireEvent.keyDown(at, { key: "f", ctrlKey: true });
    expect(on.onPick).toHaveBeenCalledTimes(5);
  });

  it("moves the focus to the row the keys picked", () => {
    const on = asks();
    render(<Chooser pick="file" crumbs={CRUMBS} items={ITEMS} value="Refs/hands/poses" words={WORDS} {...on} />);
    row(/poses/).focus();
    fireEvent.keyDown(row(/poses/), { key: "ArrowDown" });
    expect(document.activeElement).toBe(row(/hand-study-01/));
  });

  it("opens a folder with Right, and with Enter when files are chosen; Enter on a file chooses it", () => {
    const on = asks();
    const { rerender } = render(
      <Chooser pick="file" crumbs={CRUMBS} items={ITEMS} value="Refs/hands/poses" words={WORDS} {...on} />,
    );
    fireEvent.keyDown(row(/poses/), { key: "ArrowRight" });
    fireEvent.keyDown(row(/poses/), { key: "Enter" });
    expect(on.onOpen).toHaveBeenCalledTimes(2);
    expect(on.onChoose).not.toHaveBeenCalled();
    rerender(<Chooser pick="file" crumbs={CRUMBS} items={ITEMS} value=":2" words={WORDS} {...on} />);
    fireEvent.keyDown(row(/hand-study-02/), { key: "ArrowRight" });
    expect(on.onOpen).toHaveBeenCalledTimes(2);
    fireEvent.keyDown(row(/hand-study-02/), { key: "Enter" });
    expect(on.onChoose).toHaveBeenCalledWith(":2");
  });

  it("chooses a folder with Enter when folders are chosen", () => {
    const on = asks();
    render(
      <Chooser pick="folder" crumbs={CRUMBS} items={ITEMS.slice(0, 2)} value="Refs/hands/grip" words={WORDS} {...on} />,
    );
    fireEvent.keyDown(row(/grip/), { key: "Enter" });
    expect(on.onChoose).toHaveBeenCalledWith("Refs/hands/grip");
    expect(on.onOpen).not.toHaveBeenCalled();
  });

  it("goes up with Left and Backspace, never above the top", () => {
    const on = asks();
    const { rerender } = render(<Chooser crumbs={CRUMBS} items={ITEMS.slice(0, 2)} words={WORDS} {...on} />);
    fireEvent.keyDown(row(/grip/), { key: "ArrowLeft" });
    fireEvent.keyDown(row(/grip/), { key: "Backspace" });
    expect(on.onUp).toHaveBeenCalledTimes(2);
    rerender(<Chooser crumbs={["Library"]} items={ITEMS.slice(0, 2)} words={WORDS} {...on} />);
    fireEvent.keyDown(row(/grip/), { key: "ArrowLeft" });
    expect(on.onUp).toHaveBeenCalledTimes(2);
  });

  it("goes to a crumb's folder", () => {
    const onNavigate = vi.fn<(index: number) => void>();
    render(<Chooser crumbs={CRUMBS} items={[]} words={WORDS} onNavigate={onNavigate} />);
    fireEvent.click(screen.getByRole("button", { name: "Refs" }));
    expect(onNavigate).toHaveBeenCalledWith(1);
  });

  it("finds: Ctrl+F goes to the field, Down from it to the rows, Escape clears its words and goes no further", () => {
    const on = asks();
    const outer = vi.fn<(event: KeyboardEvent) => void>();
    const { rerender } = render(
      <div onKeyDown={outer}>
        <Chooser crumbs={CRUMBS} items={ITEMS} findLabel="Find in hands" query="" words={WORDS} {...on} />
      </div>,
    );
    const find = screen.getByRole("textbox", { name: "Find in hands" });
    fireEvent.keyDown(row(/grip/), { key: "f", ctrlKey: true });
    expect(document.activeElement).toBe(find);
    fireEvent.input(find, { target: { value: "palm" } });
    expect(on.onQuery).toHaveBeenLastCalledWith("palm");
    fireEvent.keyDown(find, { key: "h" });
    fireEvent.keyDown(find, { key: "Backspace" });
    expect(on.onPick).not.toHaveBeenCalled();
    expect(on.onUp).not.toHaveBeenCalled();
    fireEvent.keyDown(find, { key: "Escape" });
    expect(outer).toHaveBeenCalledTimes(4); // without words, Escape goes on to the dialog
    rerender(
      <div onKeyDown={outer}>
        <Chooser crumbs={CRUMBS} items={ITEMS} findLabel="Find in hands" query="palm" words={WORDS} {...on} />
      </div>,
    );
    fireEvent.keyDown(find, { key: "Escape" });
    expect(on.onQuery).toHaveBeenLastCalledWith("");
    expect(outer).toHaveBeenCalledTimes(4);
    fireEvent.keyDown(find, { key: "ArrowDown" });
    expect(document.activeElement).toBe(row(/grip/));
  });

  it("says in place of the rows that nothing matches, that the folder is empty, or that it could not be read", () => {
    const onRetry = vi.fn<() => void>();
    const { rerender, container } = render(<Chooser crumbs={CRUMBS} items={[]} state="none" words={WORDS} />);
    expect(container.querySelector(".ap-chooser__list")?.className).toContain("is-state");
    expect(screen.getByText("Nothing matches")).toBeTruthy();
    expect(screen.getByText("Only names in hands and below are looked at.")).toBeTruthy();
    rerender(<Chooser pick="file" crumbs={CRUMBS} items={[]} words={WORDS} />);
    expect(screen.getByText("No files here")).toBeTruthy();
    rerender(<Chooser crumbs={CRUMBS} items={ITEMS} state="failed" words={WORDS} onRetry={onRetry} />);
    expect(screen.getByRole("alert").textContent).toContain("The disk D: is not connected.");
    expect(screen.queryByRole("button", { name: /grip/ })).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    expect(onRetry).toHaveBeenCalledTimes(1);
  });

  it("says nothing of the first read until it has taken a while", () => {
    vi.useFakeTimers();
    try {
      const { container } = render(<Chooser crumbs={CRUMBS} items={[]} state="loading" words={WORDS} />);
      expect(container.querySelector(".ap-chooser__list")?.getAttribute("aria-busy")).toBe("true");
      expect(screen.queryByText("Loading")).toBeNull();
    } finally {
      vi.useRealTimers();
    }
  });

  it("takes the keys on the box itself when it has no row: Left still goes up", () => {
    const on = asks();
    const { container } = render(<Chooser pick="file" crumbs={CRUMBS} items={[]} words={WORDS} {...on} />);
    const box = container.querySelector<HTMLElement>(".ap-chooser__list");
    expect(box?.tabIndex).toBe(-1);
    if (box) fireEvent.keyDown(box, { key: "ArrowLeft" });
    expect(on.onUp).toHaveBeenCalledTimes(1);
  });
});
