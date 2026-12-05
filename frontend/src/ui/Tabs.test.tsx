import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { Tabs, type TabDrop } from "./Tabs";

describe("Tabs", () => {
  it("moves between tabs with the arrow keys and reports a click", () => {
    const onChange = vi.fn();
    render(
      <Tabs
        items={[
          { value: 1, label: "Refs" },
          { value: 2, label: "Downloads" },
        ]}
        value={1}
        onChange={onChange}
      />,
    );
    const [refs, downloads] = screen.getAllByRole("tab");
    refs?.focus();
    fireEvent.keyDown(refs ?? document.body, { key: "ArrowRight" });
    expect(document.activeElement).toBe(downloads);
    fireEvent.click(downloads ?? document.body);
    expect(onChange).toHaveBeenCalledWith(2);
  });

  describe("closing", () => {
    const items = [
      { value: 1, label: "Refs" },
      { value: 2, label: "Poses" },
      { value: 3, label: "Review" },
    ];

    it("gives every tab its close button, named by the tab, right after its name in the Tab order", () => {
      render(<Tabs items={items} value={1} onClose={vi.fn()} closeLabel={(name) => `Close ${name}`} />);
      const closes = screen.getAllByRole("button", { name: /^Close / });
      expect(closes.map((x) => x.getAttribute("aria-label"))).toEqual(["Close Refs", "Close Poses", "Close Review"]);
      const [refs, poses] = screen.getAllByRole("tab");
      expect(refs?.nextElementSibling).toBe(closes[0]);
      expect(poses?.nextElementSibling).toBe(closes[1]);
      expect(closes.every((x) => x.tabIndex === 0 && x.title === x.getAttribute("aria-label"))).toBe(true);
    });

    it("keeps the close and plus buttons out of the tab list, which owns the tabs alone", () => {
      const { container } = render(
        <Tabs
          items={items}
          value={1}
          onClose={vi.fn()}
          closeLabel={(name) => `Close ${name}`}
          onNew={vi.fn()}
          newLabel="New tab"
          aria-label="Open folders"
        />,
      );
      const list = screen.getByRole("tablist", { name: "Open folders" });
      expect(list.children.length).toBe(0);
      const owned = (list.getAttribute("aria-owns") ?? "").split(" ").map((id) => document.getElementById(id));
      expect(owned).toEqual(screen.getAllByRole("tab"));
      expect(container.querySelector('[role="tablist"] button')).toBeNull();
      expect(screen.getByRole("button", { name: "New tab" }).closest('[role="tablist"]')).toBeNull();
    });

    it("closes the tab whose button is clicked, the active one or another", () => {
      const onClose = vi.fn<(value: number) => void>();
      render(<Tabs items={items} value={1} onClose={onClose} closeLabel={(name) => `Close ${name}`} />);
      const closes = screen.getAllByRole("button", { name: /^Close / });
      fireEvent.click(closes[2] ?? document.body);
      fireEvent.click(closes[0] ?? document.body);
      expect(onClose.mock.calls).toEqual([[3], [1]]);
    });

    it("closes any tab on a middle click, the active one too, without the scroll", () => {
      const onClose = vi.fn<(value: number) => void>();
      const onChange = vi.fn<(value: number) => void>();
      render(
        <Tabs items={items} value={1} onChange={onChange} onClose={onClose} closeLabel={(name) => `Close ${name}`} />,
      );
      const [refs, poses] = screen.getAllByRole("tab");
      const press = new MouseEvent("mousedown", { button: 1, bubbles: true, cancelable: true });
      poses?.dispatchEvent(press);
      expect(press.defaultPrevented).toBe(true);
      const click = new MouseEvent("auxclick", { button: 1, bubbles: true, cancelable: true });
      poses?.dispatchEvent(click);
      expect(click.defaultPrevented).toBe(true);
      fireEvent(refs ?? document.body, new MouseEvent("auxclick", { button: 1, bubbles: true }));
      expect(onClose.mock.calls).toEqual([[2], [1]]);
      expect(onChange).not.toHaveBeenCalled();
    });

    it("leaves the right button and the left press alone", () => {
      const onClose = vi.fn<(value: number) => void>();
      render(<Tabs items={items} value={1} onClose={onClose} closeLabel={(name) => `Close ${name}`} />);
      const [, poses] = screen.getAllByRole("tab");
      const press = new MouseEvent("mousedown", { button: 0, bubbles: true, cancelable: true });
      poses?.dispatchEvent(press);
      expect(press.defaultPrevented).toBe(false);
      fireEvent(poses ?? document.body, new MouseEvent("auxclick", { button: 2, bubbles: true }));
      expect(onClose).not.toHaveBeenCalled();
    });

    it("has no close button and closes nothing without onClose", () => {
      render(<Tabs items={items} value={1} />);
      expect(screen.queryAllByRole("button", { name: /^Close / }).length).toBe(0);
      const [refs] = screen.getAllByRole("tab");
      const click = new MouseEvent("auxclick", { button: 1, bubbles: true, cancelable: true });
      refs?.dispatchEvent(click);
      expect(click.defaultPrevented).toBe(false);
    });
  });

  describe("a pinned tab", () => {
    const items = [
      { value: 1, label: "Refs", pinned: true },
      { value: 2, label: "Poses" },
    ];

    it("has the pin, its own name for a screen reader, and no close button", () => {
      render(
        <Tabs
          items={items}
          value={2}
          onClose={vi.fn()}
          closeLabel={(name) => `Close ${name}`}
          pinnedLabel={(name) => `${name}, pinned`}
        />,
      );
      const [refs, poses] = screen.getAllByRole("tab");
      expect(refs?.getAttribute("aria-label")).toBe("Refs, pinned");
      expect(refs?.querySelector(".ap-tab__pin")).not.toBeNull();
      expect(refs?.parentElement?.className).toBe("ap-tab is-pinned");
      expect(poses?.hasAttribute("aria-label")).toBe(false);
      expect(poses?.querySelector(".ap-tab__pin")).toBeNull();
      const closes = screen.getAllByRole("button", { name: /^Close / });
      expect(closes.map((x) => x.getAttribute("aria-label"))).toEqual(["Close Poses"]);
    });

    it("is not closed by a middle click, and still keeps the scroll from starting", () => {
      const onClose = vi.fn<(value: number) => void>();
      render(<Tabs items={items} value={2} onClose={onClose} closeLabel={(name) => `Close ${name}`} />);
      const [refs, poses] = screen.getAllByRole("tab");
      const press = new MouseEvent("mousedown", { button: 1, bubbles: true, cancelable: true });
      refs?.dispatchEvent(press);
      expect(press.defaultPrevented).toBe(true);
      fireEvent(refs ?? document.body, new MouseEvent("auxclick", { button: 1, bubbles: true }));
      expect(onClose).not.toHaveBeenCalled();
      fireEvent(poses ?? document.body, new MouseEvent("auxclick", { button: 1, bubbles: true }));
      expect(onClose.mock.calls).toEqual([[2]]);
    });

    it("is reached by the arrow keys like any tab", () => {
      render(<Tabs items={items} value={2} />);
      const [refs, poses] = screen.getAllByRole("tab");
      poses?.focus();
      fireEvent.keyDown(poses ?? document.body, { key: "ArrowLeft" });
      expect(document.activeElement).toBe(refs);
    });
  });

  describe("a tab's menu", () => {
    const items = [
      { value: 1, label: "Refs" },
      { value: 2, label: "Poses" },
    ];

    it("is asked for at the pointer by a right click, which the window's own menu does not follow", () => {
      const onMenu = vi.fn<(value: number, at: { x: number; y: number }) => void>();
      const onChange = vi.fn<(value: number) => void>();
      render(<Tabs items={items} value={1} onChange={onChange} onMenu={onMenu} />);
      const [, poses] = screen.getAllByRole("tab");
      const click = new MouseEvent("contextmenu", { clientX: 40, clientY: 12, bubbles: true, cancelable: true });
      poses?.dispatchEvent(click);
      expect(click.defaultPrevented).toBe(true);
      expect(onMenu.mock.calls.map(([value, at]) => [value, at])).toEqual([[2, { x: 40, y: 12 }]]);
      expect(onChange).not.toHaveBeenCalled();
    });

    it("is asked for at the tab's middle by the menu key and by Shift+F10", () => {
      const onMenu = vi.fn<(value: number, at: { x: number; y: number }) => void>();
      render(<Tabs items={items} value={1} onMenu={onMenu} />);
      const [refs, poses] = screen.getAllByRole("tab");
      if (refs) refs.getBoundingClientRect = () => new DOMRect(10, 20, 100, 30);
      fireEvent.keyDown(refs ?? document.body, { key: "ContextMenu" });
      fireEvent.keyDown(poses ?? document.body, { key: "F10", shiftKey: true });
      fireEvent.keyDown(poses ?? document.body, { key: "F10" });
      expect(onMenu.mock.calls.map(([value, at]) => [value, at])).toEqual([
        [1, { x: 60, y: 35 }],
        [2, { x: 0, y: 0 }],
      ]);
    });

    it("is not asked for without onMenu: the right click is left alone", () => {
      render(<Tabs items={items} value={1} />);
      const [refs] = screen.getAllByRole("tab");
      const click = new MouseEvent("contextmenu", { bubbles: true, cancelable: true });
      refs?.dispatchEvent(click);
      expect(click.defaultPrevented).toBe(false);
    });
  });

  it("marks a tab that takes drops and hands it the drag", () => {
    const drop: TabDrop = {
      attributes: { "data-file-drop-target": "", "data-drop-path": "C:\\Art" },
      onDragOver: vi.fn(),
      onDragLeave: vi.fn(),
      onDrop: vi.fn(),
    };
    render(
      <Tabs
        items={[
          { value: 1, label: "Art", drop },
          { value: 2, label: "Settings" },
        ]}
        value={2}
      />,
    );
    const [art, settings] = screen.getAllByRole("presentation");
    expect(art?.getAttribute("data-drop-path")).toBe("C:\\Art");
    expect(settings?.hasAttribute("data-file-drop-target")).toBe(false);
    fireEvent.dragOver(art ?? document.body);
    fireEvent.drop(art ?? document.body);
    expect(drop.onDragOver).toHaveBeenCalled();
    expect(drop.onDrop).toHaveBeenCalled();
  });

  it("draws a tab with something over it as a drop target, and no other", () => {
    const drop: TabDrop = { attributes: {}, over: true, onDragOver: vi.fn(), onDragLeave: vi.fn(), onDrop: vi.fn() };
    render(
      <Tabs
        items={[
          { value: 1, label: "Art", drop },
          { value: 2, label: "Settings" },
        ]}
        value={2}
      />,
    );
    const [art, settings] = screen.getAllByRole("presentation");
    expect(art?.className).toBe("ap-tab ap-drop is-over");
    expect(settings?.className).toBe("ap-tab is-active");
  });

  it("shrinks to the strip with fit shrink, each label whole as its tooltip", () => {
    const items = [
      { value: 1, label: "environments (all of them)" },
      { value: 2, label: "Review" },
    ];
    const { container, rerender } = render(<Tabs items={items} value={1} />);
    expect(container.querySelector(".ap-tabs")?.className).toBe("ap-tabs");
    expect(screen.getAllByRole("tab")[0]?.getAttribute("title")).toBeNull();
    rerender(<Tabs items={items} value={1} fit="shrink" />);
    expect(container.querySelector(".ap-tabs")?.className).toBe("ap-tabs ap-tabs--shrink");
    expect(screen.getAllByRole("tab").map((tab) => tab.getAttribute("title"))).toEqual([
      "environments (all of them)",
      "Review",
    ]);
  });
});
