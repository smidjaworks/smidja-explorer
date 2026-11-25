// The viewer drawn over a fake API, with Art open: the files 260 down to 201.

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { freshApi } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The viewer drawn on file 260, the first of Art. */
async function opened() {
  const { api } = await freshApi();
  const s = await import("../state");
  const v = await import("../viewer");
  const { Viewer } = await import("./Viewer");
  await s.openDir(5);
  v.open(260);
  const view = render(<Viewer />);
  await screen.findByText("file_260.png", { selector: ".viewer__name" });
  return { api, s, v, view };
}

const press = (key: string, target: Element | Window = window): boolean => fireEvent.keyDown(target, { key });

/** The wheel turned with Ctrl held. jsdom's WheelEvent leaves ctrlKey out of its init, so it is set on the event. */
function ctrlWheel(deltaY: number): WheelEvent {
  const event = new WheelEvent("wheel", { deltaY, bubbles: true, cancelable: true });
  Object.defineProperty(event, "ctrlKey", { value: true });
  return event;
}

describe("Viewer", () => {
  it("draws nothing while it is closed", async () => {
    const { v, view } = await opened();
    v.close();
    await vi.waitFor(() => expect(view.container.firstChild).toBeNull());
  });

  it("shows the file, where it is in the folder, and its facts once its part is opened", async () => {
    const { api, view } = await opened();
    expect(screen.getByText("1 of 60")).toBeTruthy();
    expect(screen.getByText(/^PNG image · /)).toBeTruthy();
    expect(screen.queryByText("C:\\Users\\me\\Pictures\\Art")).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "File" }));
    expect(await screen.findByText("C:\\Users\\me\\Pictures\\Art")).toBeTruthy();
    expect(screen.getByText("PNG image")).toBeTruthy();
    expect(api.savePanel).toHaveBeenCalledWith({ file: true, metadata: true });
    const picture = view.container.querySelector(".viewer__picture");
    expect(picture?.getAttribute("src")).toBe("/file/260");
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
    const strip = view.container.querySelectorAll(".viewer__thumb");
    expect(strip.length).toBe(9);
    expect(strip[0]?.getAttribute("aria-current")).toBe("true");
    fireEvent.click(strip[4]!);
    await screen.findByText("5 of 60");
  });

  it("flips and greys the picture with H and G, and with the switches", async () => {
    const { view } = await opened();
    const picture = (): Element | null => view.container.querySelector(".viewer__picture");
    press("h");
    await vi.waitFor(() => expect(picture()?.classList.contains("is-flipped")).toBe(true));
    fireEvent.click(screen.getByRole("switch", { name: "Grey" }));
    await vi.waitFor(() => expect(picture()?.classList.contains("is-grey")).toBe(true));
    press("g");
    await vi.waitFor(() => expect(picture()?.classList.contains("is-grey")).toBe(false));
  });

  it("shows the picture at its own size with 1 and Ctrl and the wheel up, and fits it with F and the wheel down", async () => {
    const { view } = await opened();
    const full = (): boolean => view.container.querySelector(".viewer__frame.is-full") !== null;
    press("1");
    await vi.waitFor(() => expect(full()).toBe(true));
    press("f");
    await vi.waitFor(() => expect(full()).toBe(false));
    const frame = view.container.querySelector(".viewer__frame");
    if (!frame) throw new Error("no frame");
    fireEvent(frame, ctrlWheel(-100));
    await vi.waitFor(() => expect(full()).toBe(true));
    fireEvent(frame, ctrlWheel(100));
    await vi.waitFor(() => expect(full()).toBe(false));
  });

  it("shows the picture at its own size on 100%", async () => {
    const { view } = await opened();
    fireEvent.click(screen.getByRole("button", { name: "100%" }));
    await vi.waitFor(() => expect(view.container.querySelector(".viewer__frame.is-full")).not.toBeNull());
  });

  it("shows the size of the picture once it has loaded", async () => {
    const { v } = await opened();
    v.measured({ width: 2480, height: 3508 });
    await screen.findByText(/^PNG image · .* · 2,480 × 3,508$/);
  });

  it("shows the type of a file whose picture fails", async () => {
    const { view } = await opened();
    fireEvent.error(view.container.querySelector(".viewer__picture")!);
    await vi.waitFor(() => expect(view.container.querySelector(".viewer__picture")).toBeNull());
    expect(view.container.querySelector(".viewer__frame .ap-tile--kind")).not.toBeNull();
  });

  it("keeps the letters for the note while it is typed in, and Escape leaves the note", async () => {
    const { api, v } = await opened();
    const note = screen.getByLabelText("Note");
    note.focus();
    press("f", note);
    expect(v.flip.value).toBe(false);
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
