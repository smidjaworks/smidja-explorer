import { act, fireEvent, render, screen } from "@testing-library/preact";
import type { JSX } from "preact";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { Button } from "./Button";
import { GridTile } from "./GridTile";
import { nothingPointed, playDelay } from "./tileplays";

describe("GridTile", () => {
  it("draws the picture and says when it did not load", () => {
    const failed = vi.fn<() => void>();
    const { container } = render(<GridTile src="/thumb/1" onPictureError={failed} />);
    const img = container.querySelector("img");
    expect(img?.getAttribute("src")).toBe("/thumb/1");
    if (img) fireEvent.error(img);
    expect(failed).toHaveBeenCalledTimes(1);
  });

  it("draws the type in place of a picture for a file that has none", () => {
    const { container } = render(<GridTile kind="PDF" src="/thumb/1" />);
    expect(container.querySelector("img")).toBeNull();
    expect(container.textContent).toBe("PDF");
  });

  it("draws the system's icon above the type, and says when the icon did not load", () => {
    const failed = vi.fn<() => void>();
    const { container } = render(<GridTile kind="PSD" icon="/icon/psd?s=48" src="/thumb/1" onIconError={failed} />);
    const imgs = container.querySelectorAll("img");
    expect(imgs.length).toBe(1);
    expect(imgs[0]?.getAttribute("src")).toBe("/icon/psd?s=48");
    expect(imgs[0]?.classList.contains("ap-tile__icon")).toBe(true);
    expect(container.textContent).toBe("PSD");
    expect(container.querySelector(".ap-tile--kind")).not.toBeNull();
    if (imgs[0]) fireEvent.error(imgs[0]);
    expect(failed).toHaveBeenCalledTimes(1);
  });

  it("is a flat tile of its kind with an icon alone", () => {
    const { container } = render(<GridTile icon="/icon/zip?s=16" height={28} tone="#123456" />);
    expect(container.querySelector(".ap-tile--kind")).not.toBeNull();
    expect(container.querySelector<HTMLElement>(".ap-tile__img")?.style.background).toBe("");
  });

  it("leaves the icon out of a tile that failed", () => {
    const { container } = render(<GridTile state="error" reason="Damaged" icon="/icon/psd?s=48" />);
    expect(container.querySelector("img")).toBeNull();
  });

  describe("gone", () => {
    it("keeps the picture, marked gone and not cut, with where it went at the top left", () => {
      const { container } = render(<GridTile src="/thumb/1" state="gone" reason="In the recycle bin" name="a.jpg" />);
      const tile = container.querySelector(".ap-tile");
      expect(tile?.classList.contains("ap-tile--gone")).toBe(true);
      expect(tile?.classList.contains("ap-tile--cut")).toBe(false);
      expect(container.querySelector(".ap-tile__img img")?.getAttribute("src")).toBe("/thumb/1");
      expect(container.querySelector(".ap-tile__img > .ap-tile__gone")?.textContent).toBe("In the recycle bin");
      expect(container.querySelector(".ap-tile__name")?.textContent).toBe("a.jpg");
    });

    it("says nothing without a reason, as in a small grid under a banner", () => {
      const { container } = render(<GridTile src="/thumb/1" state="gone" />);
      expect(container.querySelector(".ap-tile__gone")).toBeNull();
      expect(container.querySelector(".ap-tile__img")?.textContent).toBe("");
    });

    it("draws the reason only for gone and error, each its own way", () => {
      const { container, rerender } = render(<GridTile src="/thumb/1" state="cut" reason="In the recycle bin" />);
      expect(container.textContent).toBe("");
      rerender(<GridTile state="error" reason="Damaged" />);
      expect(container.querySelector(".ap-tile__gone")).toBeNull();
      expect(container.textContent).toBe("Damaged");
    });
  });

  describe("with a corner control", () => {
    const heart = (pressed: boolean, onClick: () => void): JSX.Element => (
      <Button
        variant="plain"
        size="xs"
        icon={pressed ? "heart-filled" : "heart"}
        iconOnly
        pressed={pressed}
        aria-label="Favourite"
        onClick={onClick}
      />
    );

    it("puts it bottom right, shown only on hover or focus unless cornerShown", () => {
      const { container, rerender } = render(<GridTile src="/thumb/1" corner={heart(false, () => undefined)} />);
      const corner = container.querySelector(".ap-tile__img > .ap-tile__corner");
      expect(corner?.className).toBe("ap-tile__corner");
      rerender(<GridTile src="/thumb/1" cornerShown corner={heart(true, () => undefined)} />);
      expect(container.querySelector(".ap-tile__corner")?.className).toBe("ap-tile__corner is-shown");
      expect(screen.getByRole("button", { name: "Favourite", pressed: true })).not.toBeNull();
    });

    it("draws nothing in the corner without one", () => {
      const { container } = render(<GridTile src="/thumb/1" />);
      expect(container.querySelector(".ap-tile__corner")).toBeNull();
    });

    it("keeps its presses from the tile and the grid: no select, no open", () => {
      const toggled = vi.fn<() => void>();
      const opened = vi.fn<() => void>();
      const grid = vi.fn<(event: Event) => void>();
      const { container } = render(
        <div onMouseDown={grid} onClick={grid} onKeyDown={grid}>
          <GridTile src="/thumb/1" onDblClick={opened} corner={heart(false, toggled)} />
        </div>,
      );
      const button = screen.getByRole("button", { name: "Favourite", pressed: false });
      fireEvent.mouseDown(button);
      fireEvent.click(button);
      fireEvent.dblClick(button);
      fireEvent.keyDown(button, { key: "Enter" });
      fireEvent.keyDown(button, { key: " " });
      expect(toggled).toHaveBeenCalledOnce();
      expect(opened).not.toHaveBeenCalled();
      expect(grid).not.toHaveBeenCalled();
      const tile = container.querySelector(".ap-tile__img");
      if (tile) fireEvent.mouseDown(tile);
      expect(grid).toHaveBeenCalledOnce();
    });

    it("is reached by the keyboard as a real button", () => {
      render(<GridTile src="/thumb/1" corner={heart(false, () => undefined)} />);
      const button = screen.getByRole("button", { name: "Favourite" });
      button.focus();
      expect(document.activeElement).toBe(button);
      expect(button.tabIndex).toBe(0);
    });
  });

  describe("with an action", () => {
    const find = (onClick: () => void, disabled = false): JSX.Element => (
      <Button
        variant="plain"
        size="xs"
        icon="find-similar"
        iconOnly
        aria-label="Find similar"
        title={disabled ? "Not read yet" : "Find similar (Shift+S)"}
        disabled={disabled}
        onClick={onClick}
      />
    );
    const heart = <Button variant="plain" size="xs" icon="heart" iconOnly pressed={false} aria-label="Favourite" />;

    it("puts it left of the corner control, in the same corner", () => {
      const { container } = render(<GridTile src="/thumb/1" action={find(() => undefined)} corner={heart} />);
      const corner = container.querySelector(".ap-tile__img > .ap-tile__corner");
      expect(corner?.firstElementChild?.className).toBe("ap-tile__action");
      expect(corner?.children[1]?.getAttribute("aria-label")).toBe("Favourite");
    });

    it("draws the corner with the action alone, in a grid with no heart", () => {
      const { container } = render(<GridTile src="/thumb/1" action={find(() => undefined)} />);
      expect(container.querySelector(".ap-tile__corner .ap-tile__action")).not.toBeNull();
      expect(screen.queryByRole("button", { name: "Favourite" })).toBeNull();
    });

    it("is never shown by cornerShown: a favourite at rest shows its heart alone", () => {
      const { container } = render(
        <GridTile src="/thumb/1" cornerShown action={find(() => undefined)} corner={heart} />,
      );
      expect(container.querySelector(".ap-tile__corner")?.className).toBe("ap-tile__corner is-shown");
      expect(container.querySelector(".ap-tile__corner.is-shown .ap-tile__action.is-shown")).toBeNull();
    });

    it("is reached by Tab before the heart", () => {
      render(<GridTile src="/thumb/1" action={find(() => undefined)} corner={heart} />);
      const buttons = screen.getAllByRole("button");
      expect(buttons.map((b) => b.getAttribute("aria-label"))).toEqual(["Find similar", "Favourite"]);
      const first = buttons[0];
      first?.focus();
      expect(document.activeElement).toBe(first);
      expect(first?.tabIndex).toBe(0);
    });

    it("keeps its presses and keys from the tile and the grid", () => {
      const found = vi.fn<() => void>();
      const opened = vi.fn<() => void>();
      const grid = vi.fn<(event: Event) => void>();
      render(
        <div onMouseDown={grid} onClick={grid} onKeyDown={grid}>
          <GridTile src="/thumb/1" onDblClick={opened} action={find(found)} />
        </div>,
      );
      const button = screen.getByRole("button", { name: "Find similar" });
      fireEvent.mouseDown(button);
      fireEvent.click(button);
      fireEvent.dblClick(button);
      fireEvent.keyDown(button, { key: "Enter" });
      fireEvent.keyDown(button, { key: " " });
      expect(found).toHaveBeenCalledOnce();
      expect(opened).not.toHaveBeenCalled();
      expect(grid).not.toHaveBeenCalled();
    });

    it("stays in its place when it cannot run, disabled with the reason as its tooltip", () => {
      const found = vi.fn<() => void>();
      render(<GridTile src="/thumb/1" action={find(found, true)} corner={heart} />);
      const button = screen.getByRole("button", { name: "Find similar" });
      expect(button.hasAttribute("disabled")).toBe(true);
      expect(button.getAttribute("title")).toBe("Not read yet");
      fireEvent.click(button);
      expect(found).not.toHaveBeenCalled();
    });
  });

  describe("medium", () => {
    it("shows the medium badge top right, filled when confirmed", () => {
      const { container } = render(<GridTile src="/thumb/1" medium="Photo" mediumStateLabel="confirmed" />);
      const badge = container.querySelector(".ap-tile__img .ap-tile__medium .ap-medium");
      expect(badge?.textContent).toBe("Photo");
      expect(badge?.classList.contains("ap-medium--suggested")).toBe(false);
      expect(badge?.getAttribute("title")).toBe("Photo, confirmed");
    });

    it("draws it dashed when only suggested", () => {
      const { container } = render(<GridTile src="/thumb/1" medium="Art" mediumState="suggested" />);
      expect(container.querySelector(".ap-tile__medium .ap-medium--suggested")).not.toBeNull();
    });

    it("takes its whole tooltip, naming the tag and the state", () => {
      const { container } = render(
        <GridTile src="/thumb/1" medium="Art" mediumState="suggested" mediumTitle="Art: sketch, suggested" />,
      );
      expect(container.querySelector(".ap-medium")?.getAttribute("title")).toBe("Art: sketch, suggested");
    });

    it("shows none without a medium, or on a flat tile", () => {
      const { container, rerender } = render(<GridTile src="/thumb/1" />);
      expect(container.querySelector(".ap-tile__medium")).toBeNull();
      rerender(<GridTile src="/thumb/1" state="loading" medium="Photo" />);
      expect(container.querySelector(".ap-tile__medium")).toBeNull();
    });
  });

  describe("suggested", () => {
    it("marks a tile only suggested, and leaves its state as it is", () => {
      const { container, rerender } = render(<GridTile src="a.jpg" state="selected" suggested />);
      const tile = (): HTMLElement | null => container.querySelector(".ap-tile");
      expect(tile()?.className).toContain("ap-tile--suggested");
      expect(tile()?.className).toContain("ap-tile--selected");
      rerender(<GridTile src="a.jpg" />);
      expect(tile()?.className).not.toContain("ap-tile--suggested");
    });
  });

  describe("stack", () => {
    it("draws a folded group as a stack whose count opens it, its presses kept from the grid", () => {
      const opened = vi.fn<() => void>();
      const tileOpened = vi.fn<() => void>();
      const grid = vi.fn<(event: Event) => void>();
      const count = (
        <Button variant="plain" size="xs" icon="film" aria-label="Open the 5 steps" onClick={opened}>
          5
        </Button>
      );
      const { container, rerender } = render(
        <div onMouseDown={grid} onClick={grid} onKeyDown={grid}>
          <GridTile src="a.jpg" stack={count} onDblClick={tileOpened} />
        </div>,
      );
      expect(container.querySelector(".ap-tile")?.className).toContain("ap-tile--stack");
      const button = screen.getByRole("button", { name: "Open the 5 steps" });
      fireEvent.mouseDown(button);
      fireEvent.click(button);
      fireEvent.dblClick(button);
      fireEvent.keyDown(button, { key: "Enter" });
      expect(opened).toHaveBeenCalledOnce();
      expect(tileOpened).not.toHaveBeenCalled();
      expect(grid).not.toHaveBeenCalled();
      rerender(<GridTile src="a.jpg" />);
      expect(container.querySelector(".ap-tile")?.className).not.toContain("ap-tile--stack");
      expect(container.querySelector(".ap-tile__stack")).toBeNull();
    });
  });

  describe("turn", () => {
    it("draws a half turn turned and a quarter turn fitted to its box", () => {
      const { container, rerender } = render(<GridTile src="a.jpg" turn={180} />);
      const tile = (): HTMLElement | null => container.querySelector(".ap-tile");
      expect(tile()?.className).toContain("ap-tile--turn");
      expect(tile()?.className).not.toContain("ap-tile--side");
      expect(tile()?.style.getPropertyValue("--tile-turn")).toBe("180deg");
      rerender(<GridTile src="a.jpg" turn={90} />);
      expect(tile()?.className).toContain("ap-tile--side");
      rerender(<GridTile src="a.jpg" turn={0} />);
      expect(tile()?.className).not.toContain("ap-tile--turn");
      expect(tile()?.getAttribute("style")).toBeNull();
    });
  });
  describe("animation", () => {
    beforeEach(() => {
      vi.useFakeTimers();
      nothingPointed();
    });
    afterEach(() => vi.useRealTimers());

    const anims = (container: Element): string[] =>
      [...container.querySelectorAll("img.ap-tile__anim")].map((img) => img.getAttribute("src") ?? "");
    const tileOf = (container: Element, n: number): Element => {
      const tile = container.querySelectorAll(".ap-tile")[n];
      if (!tile) throw new Error(`no tile ${n}`);
      return tile;
    };
    const rest = (ms: number): void => {
      act(() => void vi.advanceTimersByTime(ms));
    };

    it("stays still until the pointer has rested on it, and keeps the still under the animation", () => {
      const { container } = render(<GridTile src="/thumb/1" animation="/anim/1" badge="GIF" />);
      expect(anims(container)).toEqual([]);
      fireEvent.mouseEnter(tileOf(container, 0));
      rest(playDelay - 1);
      expect(anims(container)).toEqual([]);
      rest(1);
      expect(anims(container)).toEqual(["/anim/1"]);
      expect(container.querySelector(".ap-tile__img > img")?.getAttribute("src")).toBe("/thumb/1");
      expect(container.querySelector(".ap-tile__badge")?.textContent).toBe("GIF");
    });

    it("starts nothing when the pointer only passes over it", () => {
      const { container } = render(<GridTile src="/thumb/1" animation="/anim/1" />);
      fireEvent.mouseEnter(tileOf(container, 0));
      rest(playDelay - 1);
      fireEvent.mouseLeave(tileOf(container, 0));
      rest(playDelay * 2);
      expect(anims(container)).toEqual([]);
    });

    it("goes back to the still when the pointer leaves", () => {
      const { container } = render(<GridTile src="/thumb/1" animation="/anim/1" />);
      fireEvent.mouseEnter(tileOf(container, 0));
      rest(playDelay);
      fireEvent.mouseLeave(tileOf(container, 0));
      expect(anims(container)).toEqual([]);
    });

    it("plays the cursor's tile while the pointer is on no animated tile", () => {
      const { container } = render(
        <>
          <GridTile src="/thumb/1" animation="/anim/1" playing />
          <GridTile src="/thumb/2" animation="/anim/2" />
          <GridTile src="/thumb/3" />
        </>,
      );
      expect(anims(container)).toEqual(["/anim/1"]);
      fireEvent.mouseEnter(tileOf(container, 2));
      rest(playDelay);
      expect(anims(container)).toEqual(["/anim/1"]);
    });

    it("plays one tile at a time: the pointer's, then the cursor's again", () => {
      const { container } = render(
        <>
          <GridTile src="/thumb/1" animation="/anim/1" playing />
          <GridTile src="/thumb/2" animation="/anim/2" />
        </>,
      );
      fireEvent.mouseEnter(tileOf(container, 1));
      rest(playDelay);
      expect(anims(container)).toEqual(["/anim/2"]);
      fireEvent.mouseLeave(tileOf(container, 1));
      expect(anims(container)).toEqual(["/anim/1"]);
    });

    it("never plays without an animation: the setting off, or reduced motion", () => {
      const { container } = render(<GridTile src="/thumb/1" badge="GIF" playing />);
      fireEvent.mouseEnter(tileOf(container, 0));
      rest(playDelay);
      expect(anims(container)).toEqual([]);
      expect(container.querySelector(".ap-tile__badge")?.textContent).toBe("GIF");
    });

    it("keeps a tile that is gone, failed or not a picture still", () => {
      const { container } = render(
        <>
          <GridTile src="/thumb/1" animation="/anim/1" playing state="gone" />
          <GridTile src="/thumb/2" animation="/anim/2" playing state="error" reason="Damaged" />
          <GridTile kind="PDF" animation="/anim/3" playing />
        </>,
      );
      expect(anims(container)).toEqual([]);
    });

    it("lets the pointer go when the tile under it is taken away", () => {
      const { container, rerender } = render(
        <>
          <GridTile key="a" src="/thumb/1" animation="/anim/1" playing />
          <GridTile key="b" src="/thumb/2" animation="/anim/2" />
        </>,
      );
      fireEvent.mouseEnter(tileOf(container, 1));
      rest(playDelay);
      rerender(
        <>
          <GridTile key="a" src="/thumb/1" animation="/anim/1" playing />
        </>,
      );
      expect(anims(container)).toEqual(["/anim/1"]);
    });

    it("shows the animation once it has loaded, and says when it did not load", () => {
      const failed = vi.fn<() => void>();
      const { container } = render(<GridTile src="/thumb/1" animation="/anim/1" playing onAnimationError={failed} />);
      const img = container.querySelector("img.ap-tile__anim");
      if (!img) throw new Error("no animation");
      expect(img.hasAttribute("data-loaded")).toBe(false);
      fireEvent.load(img);
      expect(img.hasAttribute("data-loaded")).toBe(true);
      fireEvent.error(img);
      expect(failed).toHaveBeenCalledTimes(1);
    });
  });
});
