// A tag's picture over a fake API (boards 230 and 231): what its menu
// offers, the question which tag an image is the picture of, and the dialog
// that places the square, by the keys and by name.

import { cleanup, fireEvent, render, screen, within } from "@testing-library/preact";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { FileRow, TagPicture } from "../api";
import { startedApp } from "../test/app";
import { fileRow, rejection } from "../test/fakeApi";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

afterEach(cleanup);

/** Files as pictures the app can draw, 1000 by 500. */
const drawn = (id: number): FileRow => ({ ...fileRow(id), width: 1000, height: 500, thumbV: "t1" });
const given = (over: Partial<TagPicture> = {}): TagPicture => ({
  version: "v1",
  file: 101,
  gone: false,
  box: { x: 0.1, y: 0.2, w: 0.2, h: 0.4 },
  ...over,
});

/** The app with two tags, 1 "horse" and 2 "dusk", both on file 101, and the dialog, the question and the tag's menu drawn. */
async function started(picture?: TagPicture) {
  const app = await startedApp(async (api) => {
    await api.addNewTag([101, 102], "horse");
    await api.addNewTag([101], "dusk");
  });
  const { api } = app;
  api.rows.mockImplementation(async (ids) => ids.map(drawn));
  api.imagesWithTag.mockResolvedValue([102, 101]);
  const tagging = await import("../tagging");
  const edit = await import("../tagpictureedit");
  const all = await api.tags();
  if (picture) api.tags.mockResolvedValue(all.map((tag) => (tag.id === 1 ? { ...tag, picture } : tag)));
  await tagging.readVocabulary();
  const { TagPictureDialog } = await import("./TagPictureDialog");
  const { TagPictureAsk } = await import("./TagPictureAsk");
  const { TagMenu } = await import("./TagMenu");
  render(
    <>
      <TagMenu />
      <TagPictureAsk />
      <TagPictureDialog />
    </>,
  );
  return { ...app, tagging, edit };
}

const square = (): Promise<HTMLElement> => screen.findByRole("slider", { name: "The square" });

describe("a tag's picture in its menu", () => {
  it("offers one line while the tag has none", async () => {
    const { tagging } = await started();
    tagging.openMenu({ tag: 1 }, { x: 10, y: 10 });
    expect(await screen.findByRole("menuitem", { name: "Choose a picture…" })).toBeTruthy();
    expect(screen.queryByRole("menuitem", { name: "Picture" })).toBeNull();
  });

  it("greys what needs the file once it is gone, with the reason", async () => {
    const { tagging } = await started(given({ gone: true }));
    const { pictureLines } = await import("./TagPictureMenu");
    const horse = tagging.tagById(1);
    if (!horse) throw new Error("no tag");
    const said = pictureLines(horse, { x: 0, y: 0 }).map((line) =>
      line === "-" || "items" in line ? "-" : [line.label, line.disabled ? line.reason : "on"].join(": "),
    );
    expect(said).toEqual([
      "Choose another picture…: on",
      "Change the square…: The file is gone",
      "Open the file it is from: The file is gone",
      "-",
      "Remove the picture: on",
    ]);
  });
});

describe("the fake's answers", () => {
  it("are its own again in the next test: no picture left from the one before", async () => {
    const { api } = await started(given());
    expect((await api.tags()).find((tag) => tag.id === 1)?.picture?.file).toBe(101);
    const { tagging } = await started();
    expect(tagging.tagById(1)?.picture?.file).toBeUndefined();
  });
});

describe("the question which tag", () => {
  it("lists the file's own tags, finds any other, and opens the square on the answer", async () => {
    const { api, edit } = await started(given());
    edit.ask({ ...drawn(102), tags: [1] }, { x: 10, y: 10 });
    const own = await screen.findByRole("list", { name: "On this file" });
    expect(within(own).getByText("horse")).toBeTruthy();
    expect(within(own).getByText("yours")).toBeTruthy();
    expect(within(own).queryByText("dusk")).toBeNull();
    fireEvent.input(screen.getByLabelText("Which tag"), { target: { value: "dus" } });
    fireEvent.click(within(await screen.findByRole("list", { name: "Tags found" })).getByText("dusk"));
    await screen.findByRole("dialog", { name: "The picture of dusk" });
    await square();
    fireEvent.click(screen.getByRole("button", { name: "Use this picture" }));
    await vi.waitFor(() =>
      expect(api.setTagPicture).toHaveBeenCalledWith(2, {
        file: 102,
        held: 0,
        box: { x: 0.25, y: 0, w: 0.5, h: 1 },
      }),
    );
    expect(api.addTags).not.toHaveBeenCalled();
  });

  it("is one line of an image's menu, greyed with its reason on several", async () => {
    const { rows } = await started();
    const act = await import("../actions");
    const { ContextMenu } = await import("./ContextMenu");
    render(<ContextMenu />);
    act.click(2, { ctrlKey: false, shiftKey: false });
    const [id] = act.selectedFiles();
    rows.need([id ?? 0]);
    await vi.waitFor(() => expect(rows.row(id ?? 0)?.thumbV).toBe("t1"));
    act.openMenu(2, { x: 10, y: 10 });
    const one = await screen.findByRole("menuitem", { name: "Use as the picture of a tag…" });
    expect(one.hasAttribute("disabled")).toBe(false);
    fireEvent.click(one);
    await screen.findByLabelText("Which tag");
    act.click(3, { ctrlKey: true, shiftKey: false });
    act.openMenu(3, { x: 10, y: 10 });
    const several = await screen.findByRole("menuitem", { name: /Use as the picture of a tag…/ });
    expect(several.hasAttribute("disabled")).toBe(true);
    expect(several.textContent).toContain("Pick one picture.");
  });

  it("is not asked of a file that is no picture", async () => {
    const { edit } = await started();
    edit.ask({ ...drawn(301), kind: "text" }, { x: 10, y: 10 });
    expect(edit.asking.value).toBeNull();
  });
});

describe("the dialog that places the square", () => {
  it("starts on the tag's most recent file, moves by the arrows and sizes by Ctrl and the slider", async () => {
    const { edit } = await started();
    await edit.choose(1);
    const at = await square();
    expect(edit.edit.value?.source?.file).toBe(102);
    expect(at.getAttribute("aria-valuetext")).toBe("25% from the left, 0% from the top, 100% of the picture");
    fireEvent.keyDown(at, { key: "ArrowLeft" });
    expect(edit.edit.value?.square?.x).toBe(245);
    fireEvent.keyDown(at, { key: "-", ctrlKey: true });
    expect(edit.edit.value?.square?.side).toBe(475);
    fireEvent.input(screen.getByRole("slider", { name: "Size" }), { target: { value: "50" } });
    expect(edit.edit.value?.square?.side).toBe(250);
  });

  it("opens the square where it was left", async () => {
    const { edit } = await started(given());
    await edit.changeSquare(1);
    await square();
    const left = edit.edit.value?.square;
    expect(left?.x).toBeCloseTo(100);
    expect(left?.y).toBeCloseTo(100);
    expect(left?.side).toBeCloseTo(200);
  });

  it("stays open with the reason when Go refuses, and closes on Cancel with nothing changed", async () => {
    const { api, edit } = await started();
    api.setTagPicture.mockRejectedValueOnce(rejection("invalid", "tag_picture_not_held"));
    await edit.choose(1);
    await square();
    fireEvent.click(screen.getByRole("button", { name: "Use this picture" }));
    await screen.findByText("The file is no longer held. Choose it again.");
    fireEvent.click(screen.getByRole("button", { name: "Cancel" }));
    expect(edit.edit.value).toBeNull();
  });

  it("takes a file on disk, held in Go", async () => {
    const { api, edit } = await started();
    api.chooseTagPicture.mockResolvedValue({ id: 7, file: 0, name: "horse.jpg", width: 400, height: 400 });
    await edit.choose(1);
    fireEvent.click(await screen.findByRole("button", { name: "From a file on disk…" }));
    await vi.waitFor(() => expect(edit.edit.value?.source?.held).toBe(7));
    fireEvent.click(screen.getByRole("button", { name: "Use this picture" }));
    await vi.waitFor(() =>
      expect(api.setTagPicture).toHaveBeenCalledWith(1, { file: 0, held: 7, box: { x: 0, y: 0, w: 1, h: 1 } }),
    );
  });
});

describe("the face the square starts on", () => {
  it("is the tag's person's, else the largest", async () => {
    const { startFace } = await import("../tagpictureedit");
    const face = (number: number, w: number, taken = 0) => ({
      number,
      box: { x: 0, y: 0, w, h: w },
      score: 1,
      counts: true,
      read: true,
      failed: false,
      answers: [],
      taken,
      suggested: 0,
      suggestedScore: 0,
      drawn: false,
      byBox: false,
    });
    const faces = [face(1, 0.1, 5), face(2, 0.3)];
    expect(startFace(faces, 5)?.number).toBe(1);
    expect(startFace(faces, 9)?.number).toBe(2);
    expect(startFace([], 9)).toBeUndefined();
  });
});

describe("a tag without files", () => {
  it("says so without a heading over an empty strip, then to choose from what the library search found", async () => {
    const { api, edit } = await started();
    api.imagesWithTag.mockResolvedValue([]);
    api.imagesFound.mockResolvedValue([102, 101]);
    await edit.choose(1);
    expect(await screen.findByText("No picture has this tag")).toBeTruthy();
    expect(screen.queryByText("Files with this tag")).toBeNull();
    edit.toggleFinding();
    await edit.find("horse");
    expect(await screen.findByText("Choose one from the strip below.")).toBeTruthy();
    expect(screen.queryByText("No picture has this tag")).toBeNull();
    expect(screen.getByText("Found in the library")).toBeTruthy();
    edit.take(drawn(102));
    await square();
    expect(screen.queryByText("Choose one from the strip below.")).toBeNull();
  });
});
