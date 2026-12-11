// The Faces part of the viewer's panel and the boxes on the picture (board
// 147), drawn in the viewer over a fake API on file 260.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { FileFace, FileFaces } from "../api";
import { freshApi } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const face = (number: number, over: Partial<FileFace> = {}): FileFace => ({
  number,
  box: { x: 0.1 * number, y: 0.2, w: 0.08, h: 0.1 },
  score: 0.9,
  counts: true,
  read: true,
  failed: false,
  taken: 0,
  suggested: 0,
  suggestedScore: 0,
  answers: [],
  drawn: false,
  byBox: false,
  ...over,
});

const ready = (faces: FileFace[]): FileFaces => ({
  state: "ready",
  reason: "",
  detector: "yunet",
  recogniser: "sface",
  width: 800,
  height: 600,
  faces,
  notFaces: [],
  notFacesMs: [],
});

/** The viewer drawn on file 260, whose faces are `data`; Mira and Jun are persons recognised by face. */
async function opened(data: FileFaces) {
  const { api, fake } = await freshApi();
  const mira = await api.createTag("person", "Mira Hoshi");
  const jun = await api.createTag("person", "Jun Park");
  await api.setTagByFace(mira.id, true);
  await api.setTagByFace(jun.id, true);
  fake.faces.files.set(260, data);
  const s = await import("../state");
  const v = await import("../viewer");
  const f = await import("../faces");
  await (await import("../tagging")).readVocabulary();
  const { Viewer } = await import("./Viewer");
  await s.openDir(5);
  v.open(260);
  render(<Viewer />);
  await screen.findByText("file_260.png", { selector: ".viewer__name" });
  await vi.waitFor(() => expect(f.shown.value?.file).toBe(260));
  return { api, fake, f, v, mira: mira.id, jun: jun.id };
}

afterEach(() => vi.restoreAllMocks());

describe("the faces part", () => {
  it("is not there while no tag is recognised by face, nor for a picture that is no photo", async () => {
    await opened({ ...ready([]), state: "off" });
    expect(screen.queryByRole("button", { name: "Faces" })).toBeNull();
  });

  it("says a picture waits, that the models are missing, and that none was found", async () => {
    const { fake, f } = await opened({ ...ready([]), state: "waiting" });
    expect(await screen.findByText("This picture waits for the face models to look at it.")).toBeTruthy();
    fake.faces.files.set(260, { ...ready([]), state: "no_model" });
    f.read(260);
    expect(await screen.findByRole("button", { name: "Open Models" })).toBeTruthy();
    fake.faces.files.set(260, ready([]));
    f.read(260);
    expect(await screen.findByText("No face was found in this picture.")).toBeTruthy();
    fake.faces.files.set(260, { ...ready([]), state: "failed" });
    f.read(260);
    expect(await screen.findByText("The face models could not look at this picture.")).toBeTruthy();
  });

  it("lists a row per face: named, suggested with Yes and Not, no one with This is…, and one too small", async () => {
    const { api, fake, f, mira, jun } = await opened(ready([]));
    fake.faces.files.set(
      260,
      ready([
        face(1, { answers: [{ tag: mira, answer: "yes", box: face(1).box }] }),
        face(2, { suggested: jun, suggestedScore: 0.84 }),
        face(3),
        face(4, { counts: false, read: false }),
      ]),
    );
    f.read(260);
    expect(await screen.findByText("Mira Hoshi")).toBeTruthy();
    expect(screen.getByText("You said so")).toBeTruthy();
    expect(screen.getByText("Jun Park?")).toBeTruthy();
    expect(screen.getByText(/^Suggested by face, 84/)).toBeTruthy();
    expect(screen.getAllByText("Not named yet")).toHaveLength(2);
    expect(screen.getByText("Too small to be read")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Not Jun Park" })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Yes" }));
    await vi.waitFor(() => expect(api.setFace).toHaveBeenCalledWith(260, jun, face(2).box, "yes"));
    await vi.waitFor(() => expect(screen.getAllByText("You said so")).toHaveLength(2));
  });

  it("shows a face the picture's tag takes as the person, with Change and no Yes, as the owner's own named faces", async () => {
    const { api, fake, f, v, mira } = await opened(ready([]));
    fake.faces.files.set(260, ready([face(1, { taken: mira, suggested: mira, suggestedScore: 0.9 }), face(2)]));
    f.read(260);
    expect(await screen.findByText("Mira Hoshi")).toBeTruthy();
    expect(screen.getByText("By the picture's tag")).toBeTruthy();
    expect(screen.queryByText("Mira Hoshi?")).toBeNull();
    expect(screen.queryByText("You said so")).toBeNull();
    v.measured({ width: 800, height: 600 });
    fireEvent.click(screen.getByRole("switch", { name: "Show on the picture" }));
    const layer = await screen.findByRole("group", { name: "Faces on the picture" });
    const box = within(layer).getByRole("button", { name: "Mira Hoshi, by the picture's tag" });
    expect(box.className).toContain("ap-facebox--yours");
    expect(box.textContent).toBe("Mira Hoshi");
    fireEvent.click(box);
    const menu = await screen.findByRole("menu", { name: "This face" });
    expect(within(menu).getByRole("menuitem", { name: "Not Mira Hoshi" })).toBeTruthy();
    expect(within(menu).queryByRole("menuitem", { name: "Yes, Mira Hoshi" })).toBeNull();
    expect(screen.queryByRole("button", { name: "Yes" })).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Change" }));
    expect(await screen.findByRole("textbox", { name: /Who is this/ })).toBeTruthy();
    expect(api.setFace).not.toHaveBeenCalled();
  });

  it("draws the boxes with the switch or the key, and a box opens the face's menu", async () => {
    const { api, fake, f, v, jun } = await opened(ready([face(1), face(2)]));
    fake.faces.files.set(260, ready([face(1, { suggested: jun, suggestedScore: 0.8 }), face(2)]));
    f.read(260);
    await screen.findByText("Jun Park?");
    v.measured({ width: 800, height: 600 });
    expect(screen.queryByRole("group", { name: "Faces on the picture" })).toBeNull();
    fireEvent.click(screen.getByRole("switch", { name: "Show on the picture" }));
    const layer = await screen.findByRole("group", { name: "Faces on the picture" });
    expect(api.savePanel).toHaveBeenCalledWith(expect.objectContaining({ faceBoxes: true }));
    const box = within(layer).getByRole("button", { name: "Jun Park, suggested" });
    expect(box.style.left).toBe("10%");
    fireEvent.click(box);
    const menu = await screen.findByRole("menu", { name: "This face" });
    fireEvent.click(within(menu).getByRole("menuitem", { name: "Not Jun Park" }));
    await vi.waitFor(() => expect(api.setFace).toHaveBeenCalledWith(260, jun, face(1).box, "no"));
    expect(await screen.findByText("You said: not Jun Park")).toBeTruthy();
    const command = v.commandFor({ key: "p", ctrlKey: false, altKey: false, shiftKey: false, metaKey: false });
    expect(command).toBe("faces");
    v.run("faces");
    await vi.waitFor(() => expect(f.boxesOn()).toBe(false));
  });

  it("names a face in the field of This is…, a new person switched on and said in one go", async () => {
    const { api } = await opened(ready([face(1)]));
    fireEvent.click(await screen.findByRole("button", { name: "This is…" }));
    const field = await screen.findByRole("textbox", { name: /Who is this/ });
    fireEvent.input(field, { target: { value: "Ada Lim" } });
    fireEvent.click(await screen.findByRole("menuitem", { name: /New person “Ada Lim”/ }));
    await vi.waitFor(() => expect(api.createTag).toHaveBeenCalledWith("person", "Ada Lim"));
    const ada = (await api.tags()).find((x) => x.name === "Ada Lim")?.id ?? 0;
    await vi.waitFor(() => expect(api.setFace).toHaveBeenCalledWith(260, ada, face(1).box, "yes"));
    expect(api.setTagByFace).toHaveBeenCalledWith(ada, true);
  });

  it("finds the pictures with a face in find similar's tab", async () => {
    const { api } = await opened(ready([face(1)]));
    const tabs = await import("../tabs");
    const similar = await import("../similar");
    fireEvent.click(await screen.findByRole("button", { name: /Not named yet/ }));
    const menu = await screen.findByRole("menu", { name: "This face" });
    fireEvent.click(within(menu).getByRole("menuitem", { name: "Find pictures with this face" }));
    await vi.waitFor(() =>
      expect(api.findSimilarFace).toHaveBeenCalledWith(
        expect.objectContaining({ file: 260, face: 1, scope: "library" }),
      ),
    );
    expect(similar.searchOf(tabs.activeTab()?.id ?? 0)?.face?.box).toEqual(face(1).box);
  });
});

describe("not a face, and a face drawn (board 156)", () => {
  it("ends a face's menu with Not a face; the face leaves, and Show lists it with It is a face", async () => {
    const { api, v } = await opened(ready([face(1), face(2)]));
    fireEvent.click((await screen.findAllByRole("button", { name: /Not named yet/ }))[0] ?? document.body);
    const menu = await screen.findByRole("menu", { name: "This face" });
    const items = within(menu).getAllByRole("menuitem");
    expect(items.at(-1)?.textContent).toBe("Not a face");
    fireEvent.click(within(menu).getByRole("menuitem", { name: "Not a face" }));
    await vi.waitFor(() => expect(api.notFace).toHaveBeenCalledWith(260, face(1).box));
    expect(await screen.findByText("1 marked not a face")).toBeTruthy();
    expect(screen.getAllByText("Not named yet")).toHaveLength(1);
    v.measured({ width: 800, height: 600 });
    fireEvent.click(screen.getByRole("button", { name: "Show" }));
    const layer = await screen.findByRole("group", { name: "Faces on the picture" });
    expect(within(layer).getByLabelText("Marked not a face").className).toContain("ap-facebox--unread");
    fireEvent.click(await screen.findByRole("button", { name: "It is a face" }));
    await vi.waitFor(() => expect(api.isFace).toHaveBeenCalledWith(260, face(1).box));
    await vi.waitFor(() => expect(screen.getAllByText("Not named yet")).toHaveLength(2));
  });

  it("offers Draw a face on a photo where none was found; Shift P starts it and Escape stops it before Back", async () => {
    const { f, v } = await opened(ready([]));
    expect(await screen.findByText("No face was found in this picture.")).toBeTruthy();
    const draw = screen.getByRole("button", { name: "Draw a face" });
    expect(draw.getAttribute("title")).toContain("Shift");
    const command = v.commandFor({ key: "P", ctrlKey: false, altKey: false, shiftKey: true, metaKey: false });
    expect(command).toBe("drawFace");
    v.run("drawFace");
    expect(await screen.findByText("Drawing a face")).toBeTruthy();
    expect(f.drawing.value).toBe("on");
    v.measured({ width: 800, height: 600 });
    expect(await screen.findByRole("group", { name: "Draw a box round the face" })).toBeTruthy();
    v.run("back");
    expect(f.drawing.value).toBeNull();
    expect(v.file()).toBe(260); // the viewer is still open
  });

  it("names a face drawn by you as drawn, and its menu removes the box in place of Not a face", async () => {
    const { api } = await opened(ready([face(1, { drawn: true, byBox: true })]));
    expect(await screen.findByText("Drawn by you. Read by its box: the match may be weaker")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: /Not named yet/ }));
    const menu = await screen.findByRole("menu", { name: "This face" });
    expect(within(menu).queryByRole("menuitem", { name: "Not a face" })).toBeNull();
    fireEvent.click(within(menu).getByRole("menuitem", { name: "Remove this box" }));
    await vi.waitFor(() => expect(api.removeFace).toHaveBeenCalledWith(260, face(1).box));
  });

  it("answers the face opened with Y and R, and Not beside Yes on its row (board 213)", async () => {
    const { api, fake, f, v, jun } = await opened(ready([]));
    fake.faces.files.set(260, ready([face(1), face(2, { suggested: jun, suggestedScore: 0.84 })]));
    f.read(260);
    await screen.findByText("Jun Park?");
    const key = (k: string) => v.commandFor({ key: k, ctrlKey: false, altKey: false, shiftKey: false, metaKey: false });
    expect([key("y"), key("r")]).toEqual(["faceYes", "faceNot"]);
    v.run("faceYes"); // no face opened: nothing
    f.opened.value = { file: 260, face: 1 };
    v.run("faceNot"); // the face opened is no suggestion: nothing
    expect(api.setFace).not.toHaveBeenCalled();
    f.opened.value = { file: 260, face: 2 };
    v.run("faceNot");
    await vi.waitFor(() => expect(api.setFace).toHaveBeenCalledWith(260, jun, face(2).box, "no"));
  });

  it("says Not on a suggested row with its own button", async () => {
    const { api, fake, f, jun } = await opened(ready([]));
    fake.faces.files.set(260, ready([face(2, { suggested: jun, suggestedScore: 0.84 })]));
    f.read(260);
    fireEvent.click(await screen.findByRole("button", { name: "Not Jun Park" }));
    await vi.waitFor(() => expect(api.setFace).toHaveBeenCalledWith(260, jun, face(2).box, "no"));
  });
});

describe("the viewer opened from People (board 213)", () => {
  /** The viewer over files 260 and 261 as People opens it: two of Jun's suggested faces on 260, one on 261, then a confirmed one. */
  async function walking() {
    const all = await opened(ready([]));
    const { fake, f, v, jun } = all;
    const suggested = { suggested: jun, suggestedScore: 0.8 };
    fake.faces.files.set(260, ready([face(1, suggested), face(2, suggested)]));
    fake.faces.files.set(261, ready([face(3, suggested), face(4)]));
    const fw = await import("../facewalk");
    v.openOver({ ids: () => [260, 261], mode: "look", from: "faces", shown: fw.onFile, closed: fw.end }, 260);
    fw.begin(
      [
        { file: 260, face: 1, part: "suggested" },
        { file: 260, face: 2, part: "suggested" },
        { file: 261, face: 3, part: "suggested" },
        { file: 261, face: 4, part: "confirmed" },
      ],
      0,
    );
    await vi.waitFor(() => expect(f.shown.value?.data.faces.length).toBe(2));
    return { ...all, fw };
  }

  it("goes on to the person's next suggested face after Y or R, across photos", async () => {
    const { api, f, v, jun } = await walking();
    v.run("faceYes");
    await vi.waitFor(() => expect(api.setFace).toHaveBeenCalledWith(260, jun, face(1).box, "yes"));
    await vi.waitFor(() => expect(f.opened.value).toEqual({ file: 260, face: 2 }));
    v.run("faceNot");
    await vi.waitFor(() => expect(v.file()).toBe(261));
    expect(f.opened.value).toEqual({ file: 261, face: 3 });
  });

  it("moves to the next face with Tab without answering, and stepping to a photo opens its first face", async () => {
    const { api, f, v, fw } = await walking();
    const tab = v.commandFor({ key: "Tab", ctrlKey: false, altKey: false, shiftKey: false, metaKey: false });
    expect(tab).toBe("nextFace");
    v.run("nextFace");
    expect(f.opened.value).toEqual({ file: 260, face: 2 });
    v.run("nextFace");
    expect(v.file()).toBe(261);
    expect(f.opened.value).toEqual({ file: 261, face: 3 });
    v.run("previous");
    expect(f.opened.value).toEqual({ file: 260, face: 1 });
    expect(api.setFace).not.toHaveBeenCalled();
    v.close();
    expect(fw.walking()).toBe(false);
    expect(
      v.commandFor({ key: "Tab", ctrlKey: false, altKey: false, shiftKey: false, metaKey: false }),
    ).toBeUndefined();
  });

  it("walks on with Tab only while the focus is on no control, so Tab still reaches the bar", async () => {
    const { f } = await walking();
    const viewer = document.querySelector<HTMLElement>(".viewer");
    viewer?.focus();
    fireEvent.keyDown(viewer ?? document.body, { key: "Tab" });
    expect(f.opened.value).toEqual({ file: 260, face: 2 });
    const button = screen.getAllByRole("button")[0];
    button?.focus();
    const event = new KeyboardEvent("keydown", { key: "Tab", bubbles: true, cancelable: true });
    button?.dispatchEvent(event);
    expect(event.defaultPrevented).toBe(false);
    expect(f.opened.value).toEqual({ file: 260, face: 2 });
  });
});
