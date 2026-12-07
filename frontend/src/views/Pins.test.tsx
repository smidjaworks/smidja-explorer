// The pins at the top of the sidebar (design board 34), over a fake API: the
// hint, the rows, their keys, their menu, the icon picker, a gone target,
// the fold, a drop, and the toolbar's pin button.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

/** The app with the pins read, and the sidebar, the toolbar and the pin's menu drawn. */
async function started() {
  const st = await startedApp();
  const pins = await import("../pins");
  pins.start();
  const { Sidebar } = await import("./Sidebar");
  const { Toolbar } = await import("./Toolbar");
  const { PinMenu } = await import("./PinMenu");
  render(
    <>
      <Toolbar />
      <Sidebar />
      <PinMenu />
    </>,
  );
  return { ...st, pins };
}

/** The section of the pins. */
const section = (): HTMLElement => screen.getByRole("region", { name: "Pinned" });

/** The row of a pin, by the name it shows. */
const row = (name: string): HTMLElement => within(section()).getByRole("button", { name });

describe("the pins", () => {
  it("say where pins go until the first, and are hidden once every pin was taken off", async () => {
    await started();
    expect(await screen.findByText("Drag a folder here, or press Ctrl+D")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Pin this folder" }));
    await vi.waitFor(() => expect(row("Pictures")).toBeTruthy());
    expect(row("Pictures").getAttribute("aria-current")).toBe("page");
    expect(screen.getByRole("button", { name: "Unpin this folder" })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Unpin this folder" }));
    await vi.waitFor(() => expect(screen.queryByRole("region", { name: "Pinned" })).toBeNull());
  });

  it("the toolbar's pin says Ctrl D only while nothing is selected, when Ctrl D pins this folder (board 158)", async () => {
    const { s } = await started();
    const sel = await import("../selection");
    const pin = await screen.findByRole("button", { name: "Pin this folder" });
    expect(pin.getAttribute("title")).toBe("Pin this folder to the sidebar (Ctrl D)");
    s.selection.value = sel.only(0);
    await vi.waitFor(() => expect(pin.getAttribute("title")).toBe("Pin this folder to the sidebar"));
  });

  it("open a folder with a click, and take F2, Ctrl+Shift+Down and Delete", async () => {
    const { api, s, pins } = await started();
    await pins.pinAll([
      { kind: "dir", id: 5 },
      { kind: "dir", id: 7 },
    ]);
    fireEvent.click(await vi.waitFor(() => row("Art")));
    await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(5));

    fireEvent.keyDown(row("Art"), { key: "ArrowDown", ctrlKey: true, shiftKey: true });
    await vi.waitFor(() => expect(pins.list.value.map((p) => p.name)).toEqual(["Downloads", "Art"]));

    fireEvent.keyDown(row("Art"), { key: "F2" });
    const field = await screen.findByRole("textbox", { name: "Name of the pin" });
    expect(screen.getByText("Only the pin is renamed. The folder is still called Art.")).toBeTruthy();
    fireEvent.input(field, { target: { value: "Poses to study" } });
    fireEvent.keyDown(field, { key: "Enter" });
    await vi.waitFor(() => expect(row("Poses to study")).toBeTruthy());

    fireEvent.keyDown(row("Downloads"), { key: "Delete" });
    await vi.waitFor(() => expect(pins.list.value.map((p) => p.name)).toEqual(["Art"]));
    expect(api.unpin).toHaveBeenCalledTimes(1);
  });

  it("change the icon from the menu, and a choice shows at once", async () => {
    const { api, pins } = await started();
    await pins.pinAll([{ kind: "dir", id: 5 }]);
    fireEvent.contextMenu(await vi.waitFor(() => row("Art")));
    expect(screen.getByRole("menuitem", { name: /Move up/ }).hasAttribute("disabled")).toBe(true);
    fireEvent.click(screen.getByRole("menuitem", { name: "Change the icon" }));
    const picker = await screen.findByRole("group", { name: "Icon of the pin" });
    fireEvent.click(within(picker).getByRole("button", { name: "Star" }));
    await vi.waitFor(() => expect(api.setPinIcon).toHaveBeenCalledWith(pins.list.value[0]?.id, "star", "ink"));
    fireEvent.click(within(picker).getByRole("button", { name: "Clay" }));
    await vi.waitFor(() => expect(api.setPinIcon).toHaveBeenLastCalledWith(pins.list.value[0]?.id, "star", "warm"));
    expect(row("Art").classList.contains("ap-reorder__press--warm")).toBe(true);
  });

  it("draw a pin whose folder is gone muted, with Look again in its menu", async () => {
    const { api, fake, pins } = await started();
    await pins.pinAll([{ kind: "dir", id: 5 }]);
    fake.pinAway(pins.list.value[0]?.id ?? 0, "folder");
    await pins.load();
    const gone = await vi.waitFor(() => within(section()).getByRole("button", { name: /Art/ }));
    expect(gone.classList.contains("is-muted")).toBe(true);
    expect(within(gone).getByText("Not found")).toBeTruthy();
    fireEvent.contextMenu(gone);
    expect(screen.queryByRole("menuitem", { name: "Open" })).toBeNull();
    fireEvent.click(screen.getByRole("menuitem", { name: "Look again" }));
    await vi.waitFor(() => expect(api.lookAgainPin).toHaveBeenCalled());
    await vi.waitFor(() => expect(row("Art").classList.contains("is-muted")).toBe(false));
  });

  it("fold under their heading, and the fold is kept", async () => {
    const { api, pins } = await started();
    await pins.pinAll([{ kind: "dir", id: 5 }]);
    await vi.waitFor(() => row("Art"));
    fireEvent.click(screen.getByTitle("Hide pinned"));
    expect(within(section()).queryByRole("button", { name: "Art" })).toBeNull();
    expect(api.saveFolded).toHaveBeenCalledWith(["pins"]);
    fireEvent.click(screen.getByTitle("Show pinned"));
    expect(row("Art")).toBeTruthy();
  });

  it("pin a folder of the app dropped on them where the line is", async () => {
    const { api, pins } = await started();
    const drag = await import("../dragging");
    await pins.pinAll([{ kind: "dir", id: 5 }]);
    await vi.waitFor(() => row("Art"));
    drag.begin(
      {
        ctrlKey: false,
        shiftKey: false,
        clientX: 0,
        clientY: 0,
        dataTransfer: null,
        currentTarget: null,
        defaultPrevented: false,
        preventDefault: () => undefined,
      },
      { files: [], dirs: [8], from: 5 },
    );
    fireEvent.dragOver(row("Art")); // the lower half of the row: after it
    expect(pins.dropLine.value).toBe(1);
    // The section is a drop target while the line shows (board 34): the outline, the line after the row, Go's attribute.
    expect(section().classList.contains("is-over")).toBe(true);
    expect(section().querySelectorAll(".ap-drop-line")).toHaveLength(1);
    expect(section().getAttribute("data-drop-pin")).toBe("1");
    fireEvent.drop(row("Art"));
    await vi.waitFor(() => expect(api.pinDir).toHaveBeenLastCalledWith(8, 1));
    await vi.waitFor(() => expect(pins.list.value.map((p) => p.name)).toEqual(["Art", "Poses"]));
    expect(pins.dropLine.value).toBeNull();
  });
});
