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

  it("lists the faces of a picture: a cut-out, the name over its note, and a button of its own", () => {
    const opened = vi.fn<(index: number) => void>();
    const acted = vi.fn<(index: number) => void>();
    const { container } = render(
      <RelationList
        items={[
          { name: "Mira Hoshi", detail: "You said so", picture: { src: "face-1.jpg" }, action: "Change" },
          { name: "No one you named", picture: { tone: "#7d6b5a" }, action: "This is" },
        ]}
        active={1}
        onOpen={opened}
        onAction={acted}
      />,
    );
    const rows = [...container.querySelectorAll("li")];
    expect(rows.map((r) => r.classList.contains("is-active"))).toEqual([false, true]);
    expect(rows[0]?.querySelector(".ap-cutout img")?.getAttribute("src")).toBe("face-1.jpg");
    expect(rows[0]?.querySelector(".ap-rel__text")?.textContent).toBe("Mira HoshiYou said so");
    expect(rows[1]?.querySelector(".ap-cutout img")).toBeNull();
    expect(rows[1]?.querySelector(".ap-rel__detail")).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Change" }));
    expect(acted).toHaveBeenCalledWith(0);
    expect(opened).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole("button", { name: "No one you named" }));
    expect(opened).toHaveBeenCalledWith(1);
  });

  it("tells the row the pointer or the focus is on, and when they leave the rows", () => {
    const active = vi.fn<(index: number | null) => void>();
    const { container } = render(
      <RelationList
        items={[{ name: "Mira Hoshi" }, { name: "Kei Arima?", action: "Confirm" }]}
        onOpen={vi.fn()}
        onActive={active}
      />,
    );
    const rows = [...container.querySelectorAll("li")];
    fireEvent.mouseEnter(rows[1] ?? document.body);
    expect(active).toHaveBeenLastCalledWith(1);
    fireEvent.focusIn(screen.getByRole("button", { name: "Mira Hoshi" }));
    expect(active).toHaveBeenLastCalledWith(0);
    fireEvent.focusOut(screen.getByRole("button", { name: "Mira Hoshi" }));
    expect(active).toHaveBeenLastCalledWith(null);
    fireEvent.mouseEnter(rows[0] ?? document.body);
    fireEvent.mouseLeave(container.querySelector("ul") ?? document.body);
    expect(active).toHaveBeenLastCalledWith(null);
  });

  it("draws its rows as words, not presses, when nothing opens", () => {
    render(<RelationList items={[{ name: "cosplay", count: "12" }]} />);
    expect(screen.queryByRole("button")).toBeNull();
    expect(screen.getByText("cosplay")).toBeTruthy();
  });

  it("says so in one line when it has no rows", () => {
    const { container } = render(<RelationList title="Appears with" items={[]} empty="No other character yet" />);
    expect(container.querySelector(".ap-rel__empty")?.textContent).toBe("No other character yet");
    expect(container.querySelector("ul")).toBeNull();
    expect(screen.queryByRole("button")).toBeNull();
  });

  it("puts a face's no beside its yes, each with its own press", () => {
    const yes = vi.fn<(index: number) => void>();
    const no = vi.fn<(index: number) => void>();
    render(
      <RelationList
        items={[{ name: "Kei Arima?", picture: { tone: "#9a8d7b" }, action: "Yes", decline: "Not Kei Arima" }]}
        onAction={yes}
        onDecline={no}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: "Not Kei Arima" }));
    expect(no).toHaveBeenCalledWith(0);
    expect(yes).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole("button", { name: "Yes" }));
    expect(yes).toHaveBeenCalledWith(0);
  });
});
