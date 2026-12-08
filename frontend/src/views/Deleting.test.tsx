// Deleting as it is drawn, over a fake API: the switch in the settings, the
// menu item, the viewer's button and the question. Art is open in the viewer
// tests (the files 260 down to 201), Pictures in the others.

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The app's modules over a new fake disk, with the boot information read. */
async function started() {
  const { api, s } = await startedApp();
  const boot = await import("../boot");
  const set = await import("../settings");
  const del = await import("../deleting");
  const act = await import("../actions");
  const v = await import("../viewer");
  await vi.waitFor(() => expect(boot.info.value).not.toBeNull());
  return { api, s, set, del, act, v };
}

const press = (key: string): boolean => fireEvent.keyDown(window, { key });

describe("Settings", () => {
  it("draws nothing while closed, and closes on Escape", async () => {
    const { set } = await started();
    const { Settings } = await import("./Settings");
    const view = render(<Settings />);
    expect(view.container.firstChild).toBeNull();
    set.show();
    set.section.value = "files";
    await screen.findByRole("switch", { name: "Allow deleting files" });
    await vi.waitFor(() => expect(document.activeElement?.className).toBe("tagman settings")); // it has taken the keys
    press("Escape");
    await vi.waitFor(() => expect(view.container.firstChild).toBeNull());
  });

  it("has the switch off at first and stores a change", async () => {
    const { api, set } = await started();
    const { Settings } = await import("./Settings");
    set.show();
    set.section.value = "files";
    render(<Settings />);
    const toggle = await screen.findByRole("switch", { name: "Allow deleting files" });
    expect(toggle.getAttribute("aria-checked")).toBe("false");
    fireEvent.click(toggle);
    await vi.waitFor(() => expect(toggle.getAttribute("aria-checked")).toBe("true"));
    expect(api.saveSettings).toHaveBeenCalledWith(expect.objectContaining({ allowDelete: true }));
  });
});

describe("ContextMenu", () => {
  it("greys the recycle bin with the reason while deleting is off, and offers it only for files", async () => {
    const { set, act } = await started();
    const { ContextMenu } = await import("./ContextMenu");
    render(<ContextMenu />);
    const item = (): HTMLElement | null => screen.queryByRole("menuitem", { name: /Move to the recycle bin/ });

    act.openMenu(2, { x: 0, y: 0 });
    await screen.findByRole("menuitem", { name: /Copy path/ });
    expect(item()?.hasAttribute("disabled")).toBe(true);
    expect(item()?.textContent).toContain("Switched off in Settings");

    await set.setAllowDelete(true);
    await vi.waitFor(() => expect(item()?.hasAttribute("disabled")).toBe(false));

    act.openMenu(0, { x: 0, y: 0 }); // a folder
    await vi.waitFor(() => expect(item()).toBeNull());
  });
});

describe("DeleteDialog with the viewer", () => {
  /** The viewer on file 260, the first of Art, with the question ready to be drawn. */
  async function viewing(allow: boolean) {
    const all = await started();
    const { Viewer } = await import("./Viewer");
    const { DeleteDialog } = await import("./DeleteDialog");
    if (allow) await all.set.setAllowDelete(true);
    await all.s.openDir(5);
    all.v.open(260);
    render(
      <>
        <Viewer />
        <DeleteDialog />
      </>,
    );
    await screen.findByText("file_260.png", { selector: ".viewer__name" });
    return all;
  }

  it("greys Move to the recycle bin and answers the Delete key with the toast while deleting is off (board 129)", async () => {
    const { del } = await viewing(false);
    const button = screen.getByRole("button", { name: "Move to the recycle bin" });
    expect(button.getAttribute("aria-disabled")).toBe("true");
    expect(button.getAttribute("title")).toBe("Switched off in Settings");
    press("Delete");
    expect(del.asking.value).toBeNull();
    expect(screen.queryByRole("dialog")).toBeNull();
    const { notice } = await import("../notice");
    expect(notice.value).toEqual({ kind: "deletingOff" });
  });

  it("asks first, names the file, and keeps the viewer's keys out of the question", async () => {
    const { api, v } = await viewing(true);
    fireEvent.click(screen.getByRole("button", { name: "Move to the recycle bin" }));
    const dialog = await screen.findByRole("dialog", { name: "Move 1 file to the recycle bin?", hidden: true });
    expect(dialog.textContent).toContain("file_260.png");
    const buttons = [...dialog.querySelectorAll("button")].map((b) => b.textContent);
    expect(buttons).toEqual(["Cancel", "Move 1 file"]); // Cancel first: it is where the keyboard lands

    press("ArrowRight");
    press("Escape");
    expect(v.at.value).toBe(0);
    expect(api.deleteFiles).not.toHaveBeenCalled();
  });

  it("deletes nothing on Cancel", async () => {
    const { api } = await viewing(true);
    press("Delete");
    const dialog = await screen.findByRole("dialog", { hidden: true });
    fireEvent.click([...dialog.querySelectorAll("button")][0]!);
    await vi.waitFor(() => expect(screen.queryByRole("dialog", { hidden: true })).toBeNull());
    expect(api.deleteFiles).not.toHaveBeenCalled();
    expect(screen.getByText("1 of 60")).toBeTruthy();
  });

  it("moves the file on a yes and shows the next one", async () => {
    const { api } = await viewing(true);
    press("Delete");
    const dialog = await screen.findByRole("dialog", { hidden: true });
    fireEvent.click([...dialog.querySelectorAll("button")][1]!);
    await screen.findByText("file_259.png", { selector: ".viewer__name" });
    expect(screen.getByText("1 of 59")).toBeTruthy();
    expect(api.deleteFiles.mock.calls).toEqual([[[260]]]);
  });
});
