// The Faces tab as it is drawn (design board 151), over a fake API: the
// sidebar's Faces to name, the heading, the list in three parts, a group
// chosen with its faces, Not the same person on faces selected, Name… with
// a new person, a person with the faces that wait for an answer, Hide
// these faces in a group's More and Show again under Hidden, and the state
// before any tag asks.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { FaceGroupRow, FacesOverview, ShownFace } from "../api";
import { startedApp } from "../test/app";
import { dupRow } from "../test/fakeDuplicates";
import { noFacesFound, setKey } from "../test/fakeFaces";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

/** A face of file id, read; under a person with a score when one is given. */
function face(id: number, tag = 0, score = 0): ShownFace {
  return {
    file: dupRow(id, `photo${id}.jpg`),
    number: 1,
    box: { x: 0.3, y: 0.2, w: 0.2, h: 0.3 },
    width: 640,
    height: 480,
    tag,
    score,
    said: false,
    reason: "",
  };
}

/** A group of the faces of these files, the first its representative. */
function group(ids: number[]): FaceGroupRow {
  const first = face(ids[0] ?? 0);
  return { group: { file: first.file.id, face: 1 }, faces: ids.length, photos: ids.length, face: first, since: 0 };
}

const groupSet = (ids: number[]) => ({ kind: "group" as const, tag: 0, group: { file: ids[0] ?? 0, face: 1 } });

/** Two groups, Mira with one face of her own and one that waits, and faces in no group. */
function overview(): FacesOverview {
  return {
    ...noFacesFound(),
    state: "ready",
    faces: 12,
    photos: 12,
    looked: 30,
    people: [{ tag: 7, name: "Mira Hoshi", faces: 1, waiting: 1, face: face(40, 7) }],
    groups: [group([10, 11, 12, 13]), group([20, 21, 22])],
    waiting: 1,
    loose: 2,
  };
}

/** The app with the faces' view drawn and the sidebar beside it. */
async function started(view: FacesOverview = overview()) {
  const app = await startedApp();
  app.fake.faces.overview = view;
  app.fake.faces.sets.set(
    setKey(groupSet([10, 11, 12, 13])),
    [10, 11, 12, 13].map((id) => face(id)),
  );
  app.fake.faces.sets.set(
    setKey(groupSet([20, 21, 22])),
    [20, 21, 22].map((id) => face(id)),
  );
  app.fake.faces.sets.set(setKey({ kind: "person", tag: 7, group: { file: 0, face: 0 } }), [
    face(41, 7, 0.91),
    face(40, 7),
  ]);
  await vi.waitFor(() => expect(app.boot.info.value).not.toBeNull());
  const tabs = await import("../tabs");
  const fv = await import("../faceview");
  tabs.start(app.boot.info.value);
  fv.listen();
  const { Sidebar } = await import("./Sidebar");
  const { Faces } = await import("./Faces");
  render(
    <>
      <Sidebar />
      <Faces />
    </>,
  );
  return { ...app, tabs, fv };
}

describe("the Faces tab", () => {
  it("opens from Faces to name with the heading, the people, the groups and the others", async () => {
    await started();
    fireEvent.click(await screen.findByRole("button", { name: /Faces to name/ }));
    await screen.findByRole("heading", { name: "Faces" });
    expect(
      screen.getByText("12 faces in 12 photos. 1 person named, 1 face waits for your answer, 2 groups to name."),
    ).toBeTruthy();
    expect(screen.getByText("Mira Hoshi")).toBeTruthy();
    expect(screen.getByText("4 faces")).toBeTruthy();
    expect(screen.getByText("In no group")).toBeTruthy();
    await screen.findByRole("heading", { name: "These 4 faces look like one person" });
    const grid = screen.getByRole("listbox", { name: "The faces" });
    expect(within(grid).getAllByRole("button")).toHaveLength(4);
  });

  it("takes faces selected out of their group", async () => {
    const { fake } = await started();
    fireEvent.click(await screen.findByRole("button", { name: /Faces to name/ }));
    const second = await screen.findByRole("button", { name: "A face, 2 of 4" });
    fireEvent.click(second);
    expect(second.getAttribute("aria-pressed")).toBe("true");
    fireEvent.click(screen.getByRole("button", { name: "Not the same person" }));
    await vi.waitFor(() =>
      expect(fake.faces.apart).toEqual([{ faces: [{ file: 11, face: 1 }], from: { file: 10, face: 1 } }]),
    );
  });

  it("names a whole group a new person", async () => {
    const { fake } = await started();
    fireEvent.click(await screen.findByRole("button", { name: /Faces to name/ }));
    await screen.findByRole("heading", { name: "These 4 faces look like one person" });
    const names = screen.getAllByRole("button", { name: "Name…" });
    fireEvent.click(names[names.length - 1] ?? document.body);
    const field = await screen.findByRole("textbox", { name: /Who is this/ });
    fireEvent.input(field, { target: { value: "Bea" } });
    fireEvent.click(await screen.findByRole("menuitem", { name: /New person “Bea”/ }));
    await vi.waitFor(() => expect(fake.faces.named).toHaveLength(1));
    expect(fake.faces.named[0]?.faces).toHaveLength(4);
    expect(fake.faces.named[0]?.name).toBe("Bea");
  });

  it("shows a person's faces that wait first, with Yes and Not", async () => {
    const { api } = await started();
    fireEvent.click(await screen.findByRole("button", { name: /Faces to name/ }));
    fireEvent.click(await screen.findByRole("button", { name: /^Mira Hoshi/ }));
    await screen.findByRole("heading", { name: "Mira Hoshi's faces" });
    expect(screen.getByText("Mira Hoshi, 91%")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "A face, 1 of 2" }));
    fireEvent.click(screen.getByRole("button", { name: "Yes, Mira Hoshi" }));
    await vi.waitFor(() => expect(api.setFace).toHaveBeenCalledWith(41, 7, expect.anything(), "yes"));
  });

  it("hides a group from its More, and a named person has none", async () => {
    const { fake } = await started();
    fireEvent.click(await screen.findByRole("button", { name: /Faces to name/ }));
    await screen.findByRole("heading", { name: "These 4 faces look like one person" });
    fireEvent.click(screen.getByRole("button", { name: "More for this group" }));
    const menu = await screen.findByRole("menu");
    expect(
      within(menu)
        .getAllByRole("menuitem")
        .map((m) => m.textContent),
    ).toEqual([expect.stringContaining("Name…"), expect.stringContaining("Open the photos"), "Hide these faces"]);
    fireEvent.click(within(menu).getByRole("menuitem", { name: /Hide these faces/ }));
    await vi.waitFor(() => expect(fake.faces.hidden).toEqual([{ file: 10, face: 1 }]));
    fireEvent.click(await screen.findByRole("button", { name: /^Mira Hoshi/ }));
    await screen.findByRole("heading", { name: "Mira Hoshi's faces" });
    expect(screen.queryByRole("button", { name: "More for this group" })).toBeNull();
  });

  it("lists the groups hidden under Hidden, each with Show again", async () => {
    const hidden = { ...group([30, 31, 32]), faces: 4, since: 1 };
    const { fake } = await started({ ...overview(), hidden: [hidden] });
    fake.faces.sets.set(setKey({ kind: "hidden", tag: 0, group: { file: 30, face: 1 } }), [
      face(30),
      face(31),
      face(32),
      face(33),
    ]);
    fireEvent.click(await screen.findByRole("button", { name: /Faces to name/ }));
    fireEvent.click(await screen.findByRole("button", { name: "Hidden 1" }));
    const list = await screen.findByRole("group", { name: "Hidden groups" });
    expect(within(list).getByText("In 3 photos; 1 came since you hid it")).toBeTruthy();
    await screen.findByRole("heading", { name: "These 4 faces look like one person" });
    const again = screen.getAllByRole("button", { name: "Show again" });
    fireEvent.click(again[again.length - 1] ?? document.body);
    await vi.waitFor(() => expect(fake.faces.shown).toEqual([{ file: 30, face: 1 }]));
  });

  it("says how to start before any tag asks", async () => {
    const { tabs } = await started(noFacesFound());
    tabs.openFaces();
    await screen.findByText("No face is looked for yet");
  });
});
