// Tags by hand as they are drawn, over a fake API: the "Tags" part of the
// viewer's panel on file 260 of Art, and the tag editor on a selection.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { freshApi } from "../test/app";
import { rejection } from "../test/fakeApi";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The app's modules over a new fake disk, with Art open. */
async function started() {
  const { api } = await freshApi();
  const s = await import("../state");
  const v = await import("../viewer");
  const tagging = await import("../tagging");
  const act = await import("../actions");
  await s.openDir(5);
  const problem = await import("../problem");
  return { api, s, v, tagging, act, problem };
}

const type = (field: HTMLElement, text: string): boolean => fireEvent.input(field, { target: { value: text } });
const press = (key: string, target: Element | Window = window): boolean => fireEvent.keyDown(target, { key });

describe("the tags of the file in the viewer", () => {
  it("makes a new tag with Enter, keeps the cursor, and finds the tag again by part of its name", async () => {
    const { api, v } = await started();
    const { Viewer } = await import("./Viewer");
    v.open(260);
    render(<Viewer />);
    const field = await screen.findByRole("textbox", { name: "Add a tag" });
    press("t");
    await vi.waitFor(() => expect(document.activeElement).toBe(field));
    type(field, "rim light");
    expect(await screen.findByRole("menuitem", { name: /New tag “rim light”/ })).toBeTruthy();
    press("Enter", field);
    await screen.findByText("rim light", { selector: ".ap-chip" });
    expect(api.addNewTag).toHaveBeenCalledWith([260], "rim light");
    expect(document.activeElement).toBe(field);

    v.step(1);
    await screen.findByText("2 of 60");
    type(field, "rim");
    const line = await screen.findByRole("menuitem", { name: /rim light/ });
    expect(line.textContent).toContain("General · 1");
    fireEvent.click(line);
    await screen.findByText("rim light", { selector: ".ap-chip" });
    expect(api.addTag).toHaveBeenCalledWith([259], 1);
  });

  it("shows Go's refusal of Enter as the window's problem, and adds nothing", async () => {
    const { api, v, problem } = await started();
    const { Viewer } = await import("./Viewer");
    v.open(260);
    render(<Viewer />);
    const field = await screen.findByRole("textbox", { name: "Add a tag" });
    type(field, "rim light");
    await screen.findByRole("menuitem", { name: /New tag “rim light”/ });
    api.completeTag.mockRejectedValueOnce(rejection("unavailable", "library_closing"));
    press("Enter", field);
    await vi.waitFor(() => expect(problem.problem.value?.reason).toBe("library_closing"));
    expect(api.addNewTag).not.toHaveBeenCalled();
  });

  it("floats its list over what is below, Down enters it, and a press outside hides it until the text changes", async () => {
    const { v } = await started();
    const { Viewer } = await import("./Viewer");
    v.open(260);
    render(<Viewer />);
    const field = await screen.findByRole("textbox", { name: "Add a tag" });
    type(field, "rim light");
    const line = await screen.findByRole("menuitem", { name: /New tag “rim light”/ });
    expect(line.closest(".overlay--through")).not.toBeNull();
    expect(line.closest(".tag-field")).not.toBeNull();
    press("ArrowDown", field);
    expect(document.activeElement).toBe(line);
    press("Escape", line);
    expect(document.activeElement).toBe(field);
    fireEvent.mouseDown(field);
    expect(screen.queryByRole("menuitem", { name: /New tag/ })).not.toBeNull();
    fireEvent.mouseDown(document.body);
    await vi.waitFor(() => expect(screen.queryByRole("menuitem", { name: /New tag/ })).toBeNull());
    type(field, "rim ligh");
    expect(await screen.findByRole("menuitem", { name: /New tag “rim ligh”/ })).toBeTruthy();
  });

  it("adds the tag an other name belongs to with Enter, and offers the kind a prefix names", async () => {
    const { api, v, tagging } = await started();
    const shenhe = await api.addNewTag([], "character:Shenhe");
    await api.addTagAlias(shenhe.id, "シェンヘ");
    await tagging.readVocabulary();
    const { Viewer } = await import("./Viewer");
    v.open(260);
    render(<Viewer />);
    const field = await screen.findByRole("textbox", { name: "Add a tag" });
    expect(field.getAttribute("placeholder")).toBe("Add a tag, or kind:name");
    type(field, "artist:shenhe");
    expect(await screen.findByRole("menuitem", { name: /New artist tag “shenhe”/ })).toBeTruthy();
    type(field, "シェンヘ");
    await screen.findByRole("menuitem", { name: /Shenhe/ });
    press("Enter", field);
    await vi.waitFor(() => expect(api.addTag).toHaveBeenCalledWith([260], shenhe.id));
    expect(api.addNewTag).toHaveBeenCalledTimes(1);
  });

  it("takes a tag off with its cross, and none with Backspace in the empty field", async () => {
    const { api, v } = await started();
    await api.addNewTag([260], "dusk");
    await api.addNewTag([260], "pose");
    const { Viewer } = await import("./Viewer");
    v.open(260);
    render(<Viewer />);
    fireEvent.click(await screen.findByRole("button", { name: 'Take "dusk" off' }));
    await vi.waitFor(() => expect(screen.queryByRole("button", { name: 'Take "dusk" off' })).toBeNull());
    const field = screen.getByRole("textbox", { name: "Add a tag" });
    const calls = vi.mocked(api.takeOffTag).mock.calls.length;
    press("Backspace", field); // the chips are grouped by kind: the last in the field is not the last shown
    await new Promise((done) => setTimeout(done, 20));
    expect(screen.getByText("pose", { selector: ".ap-chip" })).toBeDefined();
    expect(api.takeOffTag).toHaveBeenCalledTimes(calls);
  });
});

describe("the tag editor on a selection", () => {
  it("opens with T, shows the tags on all and on some, and puts one on all or takes it off", async () => {
    const { api, s, act, tagging } = await started();
    const { App } = await import("./App");
    await api.addNewTag([260, 259], "dusk");
    await api.addNewTag([260], "pose");
    render(<App />);
    const first = s.dirs().length; // the subfolders come before the files
    act.click(first, { ctrlKey: false, shiftKey: false });
    act.click(first + 1, { ctrlKey: true, shiftKey: false });
    await vi.waitFor(() => expect(act.selectedFiles()).toEqual([260, 259]));
    press("t");
    const dialog = await screen.findByRole("dialog", { name: "Tags of 2 files" });
    const box = within(dialog);
    await box.findByText("On all 2");
    expect(box.getByText("dusk", { selector: ".ap-chip" })).toBeTruthy();
    fireEvent.click(box.getByRole("button", { name: 'Put "pose" on every file' }));
    await vi.waitFor(() => expect(box.queryByText("On some")).toBeNull());
    expect(api.addTag).toHaveBeenLastCalledWith([260, 259], 2);
    fireEvent.click(box.getByRole("button", { name: 'Take "dusk" off every file' }));
    await vi.waitFor(() => expect(box.queryByText("dusk", { selector: ".ap-chip" })).toBeNull());
    type(box.getByRole("textbox", { name: "Add a tag" }), "night");
    press("Enter", box.getByRole("textbox", { name: "Add a tag" }));
    await box.findByText("night", { selector: ".ap-chip" });
    fireEvent.click(box.getByRole("button", { name: "Done" }));
    await vi.waitFor(() => expect(tagging.editing.value).toBeNull());
    expect(s.selection.value).not.toBeNull();
  });
});
