// The viewer drawn over a fake API, with Art open: the files 260 down to 201.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { freshApi } from "../test/app";
import { extensionFixture } from "../test/fakeExtensions";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The viewer drawn on file 260, the first of Art; `before` sets the fake up first. */
async function opened(before?: (fake: Awaited<ReturnType<typeof freshApi>>["fake"]) => void) {
  const { api, fake } = await freshApi();
  before?.(fake);
  const s = await import("../state");
  const v = await import("../viewer");
  const { Viewer } = await import("./Viewer");
  await s.openDir(5);
  v.open(260);
  const view = render(<Viewer />);
  await screen.findByText("file_260.png", { selector: ".viewer__name" });
  return { api, fake, s, v, view };
}

const press = (key: string, target: Element | Window = window): boolean => fireEvent.keyDown(target, { key });

/** The wheel turned, with Ctrl held or not. The DOM's WheelEvent may leave ctrlKey out of its init, so it is set on the event. */
function wheel(deltaY: number, ctrl = false): WheelEvent {
  const event = new WheelEvent("wheel", { deltaY, bubbles: true, cancelable: true });
  Object.defineProperty(event, "ctrlKey", { value: ctrl });
  return event;
}

const view = (): HTMLElement => document.body;
const picture = (): HTMLElement | null => document.querySelector(".viewer__picture");
const transform = (): string => picture()?.style.transform ?? "";

function frame(): Element {
  const el = document.querySelector(".viewer__frame");
  if (!el) throw new Error("no frame");
  return el;
}

describe("Viewer", () => {
  layoutEachTest(); // the stage measures 1200 by 800
  it("draws nothing while it is closed", async () => {
    const { v, view } = await opened();
    v.close();
    await vi.waitFor(() => expect(view.container.firstChild).toBeNull());
  });

  it("shows the file, where it is in the folder, and its facts in its part, open at first; folded, its summary", async () => {
    const { api, view } = await opened();
    expect(screen.getByText("1 of 60")).toBeTruthy();
    const part = screen.getByRole("region", { name: "File" });
    expect(await within(part).findByText("C:\\Users\\me\\Pictures\\Art")).toBeTruthy();
    expect(within(part).getByText("PNG image")).toBeTruthy();
    expect(within(part).getByRole("button", { name: "Copy path" })).toBeTruthy();
    fireEvent.click(within(part).getByRole("button", { name: "File" }));
    expect(await within(part).findByText(/^PNG image · /)).toBeTruthy();
    expect(within(part).queryByRole("button", { name: "Copy path" })).toBeNull();
    expect(api.savePanel).toHaveBeenCalledWith(expect.objectContaining({ file: false }));
    const picture = view.container.querySelector(".viewer__picture");
    expect(picture?.getAttribute("src")).toBe("/file/260");
  });

  it("draws every part of the panel as one fold, open at first only File, Description and Tags (boards 83, 88, 102)", async () => {
    await opened();
    const parts = await vi.waitFor(() => {
      const found = [...document.querySelectorAll(".viewer__info > .ap-disclosure")];
      expect(found.length).toBeGreaterThanOrEqual(6);
      return found;
    });
    const open = parts.filter((p) => p.classList.contains("is-open")).map((p) => p.getAttribute("aria-label"));
    expect(open).toEqual(["File", "Tags"]); // Description only in a library folder
    expect(document.querySelector(".viewer__info .ap-heading--l4")).toBeNull();
    expect(screen.queryByText("Keys")).toBeNull();
  });

  it("lists no keys in its panel: each is in its control's tooltip, and All keys opens the key help (board 222)", async () => {
    await opened();
    const keyhelp = await import("../keyhelp");
    expect(document.querySelector(".viewer__info .ap-keys")).toBeNull();
    const all = screen.getByRole("button", { name: "All keys" });
    expect(all.getAttribute("title")).toBe("All keys (?)");
    fireEvent.click(all);
    expect(keyhelp.open.value).toBe(true);
    const zoom = screen.getByRole("radiogroup", { name: "Size of the picture" });
    const tips = [...zoom.querySelectorAll("[role='radio']")].map((r) => r.getAttribute("title"));
    expect(tips).toEqual(["Fit (F)", "Fill (Shift F)", "100% (1)"]);
    expect(screen.getByRole("switch", { name: "Grey" }).getAttribute("title")).toBe("Grey (G)");
    expect(screen.getByRole("button", { name: "Art" }).getAttribute("title")).toMatch(/^Back to Art \(Esc/);
  });

  it("draws the parts in the owner's order without the hidden ones; T shows a hidden Tags for this file only (board 102)", async () => {
    const { v } = await opened();
    const meta = await import("../metadata");
    meta.takePanel({ ...meta.panel.value, order: ["tags", "file"], hidden: ["tags", "view", "metadata"] });
    const labels = (): (string | null)[] =>
      [...document.querySelectorAll(".viewer__info > .ap-disclosure")].map((p) => p.getAttribute("aria-label"));
    await vi.waitFor(() => expect(labels().slice(0, 2)).toEqual(["File", "Collections"]));
    expect(labels()).not.toContain("Tags");
    press("t");
    await vi.waitFor(() => expect(labels()[0]).toBe("Tags"));
    expect(screen.getByRole("region", { name: "Tags" }).classList.contains("is-open")).toBe(true);
    expect(meta.panel.value.hidden).toEqual(["tags", "view", "metadata"]);
    v.step(1);
    await vi.waitFor(() => expect(labels()).not.toContain("Tags"));
  });

  it("says in the File part that a picture is the file's embedded preview, and when it is small (board 81)", async () => {
    await opened((fake) =>
      fake.standIns.set(260, { source: "embedded-thumbnail", width: 113, height: 160, adapter: "" }),
    );
    const part = screen.getByRole("region", { name: "File" });
    expect(await within(part).findByText("The file's thumbnail, 113 × 160")).toBeTruthy();
    expect(within(part).getByText("Only a small preview.")).toBeTruthy();
    expect(document.querySelector(".viewer__stage")?.textContent ?? "").not.toContain("preview");
    expect(document.querySelector(".viewer__zoom")?.getAttribute("title")).toMatch(/ of the embedded preview$/);
    fireEvent.click(within(part).getByRole("button", { name: "File" }));
    expect(await within(part).findByText(/ · small preview$/)).toBeTruthy();
  });

  it("says in the stage that a file has no embedded preview, in its format's words, and opens it with its program (board 81)", async () => {
    const { api } = await opened((fake) => {
      fake.thumbFailed.set(260, "no_preview");
      fake.standIns.set(260, { source: "", width: 0, height: 0, adapter: "raw" });
    });
    const stage = document.querySelector<HTMLElement>(".viewer__stage")!;
    expect(within(stage).getByText("No embedded preview")).toBeTruthy();
    expect(
      await within(stage).findByText(
        "This file carries only the camera's raw data, and the app does not decode raw data.",
      ),
    ).toBeTruthy();
    expect(picture()).toBeNull();
    fireEvent.click(within(stage).getByRole("button", { name: "Open with the default program" }));
    expect(api.openExternal).toHaveBeenCalledWith(260);
    expect(screen.getByRole("region", { name: "File" })).toBeTruthy();
  });

  it("says who made a file's picture, and reads it again once made while it is open (board 249)", async () => {
    const { fake } = await opened((f) => {
      f.drawn.set(260, { by: "voxels", undrawn: "waiting" });
      f.extensions([extensionFixture({ id: "voxels", name: { en: "Voxel viewer" } })]);
    });
    await (await import("../extensionlist")).load();
    (await import("../liveevents")).listenToTopics();
    const stage = document.querySelector<HTMLElement>(".viewer__stage")!;
    expect(within(stage).getByText("No picture yet")).toBeTruthy();
    await within(stage).findByText("Voxel viewer draws these files in the background and has not reached this one.");
    expect(within(stage).getByRole("button", { name: "Open with the default program" })).toBeTruthy();
    fake.drawn.set(260, { by: "voxels", undrawn: "" });
    fake.standIns.set(260, { source: "extension", width: 2048, height: 1024, adapter: "extension" });
    fake.thumbsReady([260]);
    const part = screen.getByRole("region", { name: "File" });
    expect(await within(part).findByText("A picture made by Voxel viewer, 2,048 × 1,024")).toBeTruthy();
    expect(within(stage).queryByText("No picture yet")).toBeNull();
  });

  it("says that the extension is off, with the way to its page, and what it found in a file (board 249)", async () => {
    await opened((f) => {
      f.drawn.set(260, { by: "voxels", undrawn: "waiting" });
      f.drawn.set(259, { by: "voxels", undrawn: "none" });
      f.drawn.set(258, { by: "voxels", undrawn: "unreadable" });
      f.extensions([extensionFixture({ id: "voxels", name: { en: "Voxel viewer" }, on: false })]);
    });
    await (await import("../extensionlist")).load();
    const stage = document.querySelector<HTMLElement>(".viewer__stage")!;
    await within(stage).findByText("Voxel viewer draws these files, and it is switched off.");
    expect(within(stage).getByRole("button", { name: "Open its page" })).toBeTruthy();
    press("ArrowRight");
    await within(stage).findByText("Voxel viewer opened the file and found nothing to show.");
    press("ArrowRight");
    await within(stage).findByText("Voxel viewer could not read it. It may be damaged.");
  });

  it("walks with the arrow keys and the round buttons, and stops at the first file", async () => {
    await opened();
    expect(screen.getByRole("button", { name: "Previous file" })).toHaveProperty("disabled", true);
    press("ArrowRight");
    await screen.findByText("2 of 60");
    fireEvent.click(screen.getByRole("button", { name: "Next file" }));
    await screen.findByText("3 of 60");
    press("ArrowLeft");
    await screen.findByText("2 of 60");
  });

  it("shows a file of the strip when it is clicked", async () => {
    const { view } = await opened();
    const strip = view.container.querySelectorAll(".ap-film__thumb");
    expect(strip.length).toBe(9);
    expect(strip[0]?.getAttribute("aria-current")).toBe("true");
    fireEvent.click(strip[4]!);
    await screen.findByText("5 of 60");
  });

  it("flips and greys the picture with H, V and G, and with the buttons and the switch", async () => {
    const { v } = await opened();
    v.measured({ width: 2400, height: 1600 });
    press("h");
    await vi.waitFor(() => expect(transform()).toContain("scale(-0.5, 0.5)"));
    fireEvent.click(screen.getByRole("button", { name: "Flip top to bottom" }));
    await vi.waitFor(() => expect(transform()).toContain("scale(-0.5, -0.5)"));
    fireEvent.click(screen.getByRole("switch", { name: "Grey" }));
    await vi.waitFor(() => expect(picture()?.classList.contains("is-grey")).toBe(true));
    press("g");
    await vi.waitFor(() => expect(picture()?.classList.contains("is-grey")).toBe(false));
  });

  it("fits, fills and shows at 100% with F, Shift+F, 1 and the segments", async () => {
    const { v } = await opened();
    v.measured({ width: 2400, height: 1000 }); // the stage is 1200 by 800
    await vi.waitFor(() => expect(transform()).toContain("scale(0.5, 0.5)"));
    press("1");
    await vi.waitFor(() => expect(transform()).toContain("scale(1, 1)"));
    fireEvent.keyDown(window, { key: "F", shiftKey: true });
    await vi.waitFor(() => expect(transform()).toContain("scale(0.8, 0.8)"));
    press("f");
    await vi.waitFor(() => expect(transform()).toContain("scale(0.5, 0.5)"));
    fireEvent.click(screen.getByRole("radio", { name: "100%" }));
    await vi.waitFor(() => expect(transform()).toContain("scale(1, 1)"));
    expect(screen.getByRole("radio", { name: "100%" }).getAttribute("aria-checked")).toBe("true");
  });

  it("zooms in steps with + and −, around the pointer with Ctrl and the wheel, and pans with the wheel", async () => {
    const { v } = await opened();
    v.measured({ width: 2400, height: 1600 });
    press("+");
    await vi.waitFor(() => expect(transform()).toContain("scale(0.67, 0.67)"));
    press("-");
    await vi.waitFor(() => expect(transform()).toContain("scale(0.5, 0.5)"));
    press("1");
    await vi.waitFor(() => expect(transform()).toContain("translate(0px, 0px) scale(1, 1)"));
    fireEvent(frame(), wheel(100)); // down: the picture goes up
    await vi.waitFor(() => expect(transform()).toContain("translate(0px, -100px)"));
    fireEvent(frame(), wheel(-100, true));
    await vi.waitFor(() => expect(transform()).toContain("scale(1.2, 1.2)"));
  });

  it("goes between Fit and 100% on a double-click", async () => {
    const { v } = await opened();
    v.measured({ width: 2400, height: 1600 });
    fireEvent.dblClick(frame());
    await vi.waitFor(() => expect(transform()).toContain("scale(1, 1)"));
    fireEvent.dblClick(frame());
    await vi.waitFor(() => expect(transform()).toContain("scale(0.5, 0.5)"));
  });

  it("takes a typed zoom, and says the range of one it cannot take", async () => {
    const { v } = await opened();
    v.measured({ width: 2400, height: 1600 });
    const field = await screen.findByDisplayValue("50%");
    fireEvent.focusIn(field);
    fireEvent.input(field, { target: { value: "2000" } });
    fireEvent.keyDown(field, { key: "Enter" });
    expect(await screen.findByText("Between 10% and 1600%")).toBeTruthy();
    fireEvent.input(field, { target: { value: "250" } });
    fireEvent.keyDown(field, { key: "Enter" });
    await vi.waitFor(() => expect(transform()).toContain("scale(2.5, 2.5)"));
    expect(v.isOpen()).toBe(true);
  });

  it("shows the navigator while the picture is larger than the stage, until N hides it", async () => {
    const { v, view } = await opened();
    const navigator = (): Element | null => view.container.querySelector(".viewer__navigator");
    v.measured({ width: 2400, height: 1600 });
    await vi.waitFor(() => expect(transform()).toContain("scale(0.5, 0.5)"));
    expect(navigator()).toBeNull();
    press("1");
    await vi.waitFor(() => expect(navigator()).not.toBeNull());
    press("n");
    await vi.waitFor(() => expect(navigator()).toBeNull());
  });

  it("turns the picture with the full stop, says so on the stage and in the panel, and Reset undoes it", async () => {
    const { api, v } = await opened();
    v.measured({ width: 2400, height: 1600 });
    press(".");
    await vi.waitFor(() => expect(transform()).toContain("rotate(90deg)"));
    expect(api.setTurn).toHaveBeenCalledWith(260, 1);
    expect(screen.getByText("Turned 90° right", { selector: ".viewer__changes > span" })).toBeTruthy();
    const part = screen.getByRole("region", { name: "View" });
    expect(within(part).getByText("Turned 90° right", { selector: ".ap-heading__summary" })).toBeTruthy();
    fireEvent.click(within(part).getByRole("button", { name: "View" }));
    expect(await within(part).findByText("Turned 90° right in this app. The file is not changed.")).toBeTruthy();
    press("h");
    await screen.findByText("Turned 90° right · Flipped left to right", { selector: ".viewer__changes > span" });
    fireEvent.click(screen.getByRole("button", { name: "Reset the view" }));
    await vi.waitFor(() => expect(transform()).toContain("scale(0.5, 0.5) rotate(0deg)"));
    expect(view().querySelector(".viewer__changes")).toBeNull();
  });

  it("goes full screen with Enter and F11, on the Graphite ground, and Escape leaves it before the viewer", async () => {
    const { api, v } = await opened();
    press("Enter");
    await vi.waitFor(() => expect(view().querySelector(".viewer--full-screen")).not.toBeNull());
    expect(view().querySelector(".viewer")?.getAttribute("data-theme")).toBe("graphite");
    expect(api.fullScreen).toHaveBeenCalled();
    press("Escape");
    await vi.waitFor(() => expect(view().querySelector(".viewer--full-screen")).toBeNull());
    expect(v.isOpen()).toBe(true);
    press("F11");
    await vi.waitFor(() => expect(v.fullScreen.value).toBe(true));
    press("F11");
    await vi.waitFor(() => expect(v.fullScreen.value).toBe(false));
  });

  it("shows the size of the picture once it has loaded", async () => {
    const { v } = await opened();
    v.measured({ width: 2480, height: 3508 });
    await screen.findByText("2,480 × 3,508");
  });

  it("says why a picture fails, asked of Go once, with Open with the default program (board 181)", async () => {
    const { api, view } = await opened();
    api.pictureFailure.mockResolvedValueOnce("damaged");
    fireEvent.error(view.container.querySelector(".viewer__picture")!);
    expect(await screen.findByText("This picture looks damaged")).toBeTruthy();
    expect(screen.getByText("Its data ends early or does not match its type (.png).")).toBeTruthy();
    expect(view.container.querySelector(".viewer__frame .ap-tile--kind")).toBeNull();
    const open = screen.getAllByRole("button", { name: "Open with the default program" });
    const onStage = open.find((b) => b.closest(".viewer__frame") !== null);
    if (onStage) fireEvent.click(onStage);
    await vi.waitFor(() => expect(api.openExternal).toHaveBeenCalledWith(260));
    expect(api.pictureFailure).toHaveBeenCalledOnce();
  });

  it("offers Try again for a file that could not be read, which asks for the picture again (board 181)", async () => {
    const { api, view } = await opened();
    api.pictureFailure.mockResolvedValueOnce("unreadable");
    fireEvent.error(view.container.querySelector(".viewer__picture")!);
    expect(await screen.findByText("This picture could not be read")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    await vi.waitFor(() =>
      expect(view.container.querySelector(".viewer__picture")?.getAttribute("src")).toBe("/file/260"),
    );
    api.pictureFailure.mockResolvedValueOnce("gone");
    fireEvent.error(view.container.querySelector(".viewer__picture")!);
    expect(await screen.findByText("This picture is no longer here")).toBeTruthy();
    expect(api.pictureFailure).toHaveBeenCalledTimes(2);
  });

  it("folds the note of a file without one until it is opened, and keeps the choice", async () => {
    const { api } = await opened();
    expect(screen.queryByRole("textbox", { name: "Note" })).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Note" }));
    expect(screen.getByRole("textbox", { name: "Note" })).toBeTruthy();
    expect(api.savePanel).toHaveBeenLastCalledWith(expect.objectContaining({ note: true }));
  });

  it("shows the note open on a file that has one", async () => {
    const { api, v } = await opened();
    await api.setNote(259, "coat folds");
    press("ArrowRight");
    await vi.waitFor(() => expect(v.note.value).toEqual({ file: 259, text: "coat folds" }));
    expect(screen.getByRole("textbox", { name: "Note" })).toHaveProperty("value", "coat folds");
  });

  it("keeps the letters for the note while it is typed in, and Escape leaves the note", async () => {
    const { api, v } = await opened();
    fireEvent.click(screen.getByRole("button", { name: "Note" }));
    const note = screen.getByRole("textbox", { name: "Note" });
    note.focus();
    press("f", note);
    expect(v.flipX.value).toBe(false);
    fireEvent.input(note, { target: { value: "coat folds" } });
    expect(v.note.value?.text).toBe("coat folds");
    press("Escape", note);
    expect(v.isOpen()).toBe(true);
    expect(document.activeElement).not.toBe(note);
    press("Escape");
    expect(v.isOpen()).toBe(false);
    expect(api.setNote).toHaveBeenCalledWith(260, "coat folds");
  });

  it("copies the path, shows the file in Explorer and opens it with its program", async () => {
    const { api } = await opened();
    fireEvent.click(screen.getByRole("button", { name: "Copy path" }));
    fireEvent.click(screen.getByRole("button", { name: "Show in Explorer" }));
    fireEvent.click(screen.getByRole("button", { name: "Open with the default program" }));
    expect(api.copyPaths).toHaveBeenCalledWith([260], []);
    expect(api.reveal).toHaveBeenCalledWith(260);
    expect(api.openExternal).toHaveBeenCalledWith(260);
  });
});

describe("the look-only viewer (board 57)", () => {
  layoutEachTest();
  it("names its screen, says Look only, and hides what would change the file", async () => {
    const { v } = await opened();
    expect(screen.queryByRole("region", { name: "Source" })).toBeNull(); // the browser's folder is not in the library
    v.openOver({ ids: () => [260, 259, 258], mode: "look", from: "similar", closed: () => undefined }, 259);
    await screen.findByText("Look only");
    expect(screen.getByRole("button", { name: "Find similar" })).toBeTruthy();
    expect(screen.getByText("2 of 3")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Show in Explorer" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Open in its folder" })).toBeTruthy();
    expect(screen.queryByRole("button", { name: /Favourite/ })).toBeNull();
    expect(screen.queryByRole("button", { name: /Add to a collection/ })).toBeNull();
    expect(screen.queryByText("Note")).toBeNull();
    expect(screen.queryByText("Tags")).toBeNull();
    expect(screen.getByRole("button", { name: "File" })).toBeTruthy();
    expect(
      screen.getAllByRole("button").some((b) => /^Back to Find similar \(Esc/.test(b.getAttribute("title") ?? "")),
    ).toBe(true);
    expect(document.querySelector(".viewer__info .ap-keys")).toBeNull(); // no keys listed: none answers here (board 222)
    expect(screen.getByRole("button", { name: "All keys" })).toBeTruthy();
    expect(await screen.findByRole("region", { name: "Source" })).toBeTruthy(); // its list is of library files
  });
});
