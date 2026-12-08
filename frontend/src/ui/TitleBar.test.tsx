import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { brandAt, TitleBar, type TitleBarProps } from "./TitleBar";
import { Wordmark } from "./Wordmark";

/** The bar with its labels and three spies, the props given over them. */
function drawn(props: Partial<TitleBarProps> = {}) {
  const calls = {
    onMinimise: vi.fn<() => void>(),
    onMaximise: vi.fn<() => void>(),
    onClose: vi.fn<() => void>(),
  };
  const view = render(
    <TitleBar
      minimiseLabel="Minimalizovat"
      maximiseLabel="Maximalizovat"
      restoreLabel="Obnovit"
      closeLabel="Zavřít"
      aria-label="Okno"
      {...calls}
      {...props}
    />,
  );
  return { ...view, ...calls };
}

describe("TitleBar", () => {
  it("names its three buttons as it is told and calls each one's handler", () => {
    const { onMinimise, onMaximise, onClose } = drawn();
    fireEvent.click(screen.getByRole("button", { name: "Minimalizovat" }));
    fireEvent.click(screen.getByRole("button", { name: "Maximalizovat" }));
    fireEvent.click(screen.getByRole("button", { name: "Zavřít" }));
    expect(onMinimise).toHaveBeenCalledOnce();
    expect(onMaximise).toHaveBeenCalledOnce();
    expect(onClose).toHaveBeenCalledOnce();
    expect(screen.getByRole("banner", { name: "Okno" })).toBeTruthy();
  });

  it("marks the buttons for Windows' own and the name and the empty part as the caption, nothing else", () => {
    const { container } = drawn({ children: <button type="button">Tools</button> });
    expect(screen.getByRole("button", { name: "Minimalizovat" }).classList.contains("ap-titlebar__btn--min")).toBe(
      true,
    );
    expect(screen.getByRole("button", { name: "Maximalizovat" }).classList.contains("ap-titlebar__btn--max")).toBe(
      true,
    );
    expect(screen.getByRole("button", { name: "Zavřít" }).classList.contains("ap-titlebar__btn--close")).toBe(true);
    expect(container.querySelector(".ap-titlebar__brand")).not.toBeNull();
    expect(container.querySelector(".ap-titlebar__drag")).not.toBeNull();
    const tools = screen.getByRole("button", { name: "Tools" });
    expect(tools.closest(".ap-titlebar__end")).not.toBeNull();
    expect(tools.closest(".ap-titlebar__drag, .ap-titlebar__brand")).toBeNull();
  });

  it("makes the middle button Restore, two boxes, while the window is maximised, calling the same handler", () => {
    const { onMaximise } = drawn({ maximised: true });
    expect(screen.queryByRole("button", { name: "Maximalizovat" })).toBeNull();
    const restore = screen.getByRole("button", { name: "Obnovit" });
    expect(restore.classList.contains("ap-titlebar__btn--max")).toBe(true);
    expect(restore.querySelectorAll("svg path")).toHaveLength(2);
    fireEvent.click(restore);
    expect(onMaximise).toHaveBeenCalledOnce();
  });

  it("shows the mark and the name by default", () => {
    const { container } = drawn();
    expect(container.querySelector(".ap-wordmark--xs .ap-wordmark__name")?.textContent).toBe("smidja explorer");
    expect(container.querySelector(".ap-wordmark__mark svg rect")).not.toBeNull();
  });

  it("shows the mark alone with the name as its tooltip and its accessible name", () => {
    const { container } = drawn({ brand: "mark" });
    expect(container.querySelector(".ap-wordmark__name")).toBeNull();
    expect(container.querySelector(".ap-wordmark")?.getAttribute("title")).toBe("smidja explorer");
    expect(screen.getByRole("img", { name: "smidja explorer" })).toBeTruthy();
  });

  it("shows neither with brand none, and leaves out the items' box when it has none", () => {
    const { container } = drawn({ brand: "none" });
    expect(container.querySelector(".ap-titlebar__brand")).toBeNull();
    expect(container.querySelector(".ap-titlebar__end")).toBeNull();
    expect(container.querySelector(".ap-titlebar__drag")).not.toBeNull();
  });

  it("drops the name in a window narrower than 1,000 px, keeping the mark", () => {
    expect(brandAt(1600)).toBe("name");
    expect(brandAt(1000)).toBe("name");
    expect(brandAt(999)).toBe("mark");
    expect(brandAt(800)).toBe("mark");
  });
});

describe("Wordmark", () => {
  it("draws the mark at xs beside the name, and the dark ground's mark without the paper tiles' edge", () => {
    const light = render(<Wordmark size="xs" />);
    expect(light.container.querySelector(".ap-wordmark--xs")).not.toBeNull();
    expect(light.container.querySelector("svg")?.getAttribute("shape-rendering")).toBe("crispEdges");
    const lightTiles = light.container.querySelectorAll("rect").length;
    light.unmount();
    const dark = render(<Wordmark ground="dark" name="Jiné jméno" title="Tip" />);
    expect(dark.container.querySelector(".ap-wordmark")?.className).toBe("ap-wordmark");
    expect(dark.container.querySelector(".ap-wordmark__name")?.textContent).toBe("Jiné jméno");
    expect(dark.container.querySelector(".ap-wordmark")?.getAttribute("title")).toBe("Tip");
    expect(dark.container.querySelectorAll("rect").length).toBeLessThan(lightTiles);
  });
});
