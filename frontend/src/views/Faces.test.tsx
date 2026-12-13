// The Faces tab as it is drawn (design board 163), over a fake API: the
// sidebar's People in In the pictures (board 153), its badge the groups to
// name; the bar with the kinds and their counts, a
// person in two parts whose confirmed faces show however many wait, the
// ticks as Review's with one call for every face ticked, Not <name> on the
// confirmed, a group with every face ticked named in one call, Not the same
// person on the ticked, Hide these faces in a group's More and Show again
// under the filter Hidden, the Banner of the faces that came, and the state
// before any tag asks.

import { act, fireEvent, render, screen, within } from "@testing-library/preact";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { FaceGroupRow, FaceSet, FacesOverview, FileFace, ShownFace } from "../api";
import { startedApp } from "../test/app";
import { dupRow } from "../test/fakeDuplicates";
import { noFacesFound, setKey } from "../test/fakeFaces";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

afterEach(() => {
  vi.useRealTimers();
});

/** A face of file id, read; under a person with a score when one is given, sure at 80 % or more. */
function face(id: number, tag = 0, score = 0, said = false): ShownFace {
  return {
    file: dupRow(id, `photo${id}.jpg`),
    number: 1,
    box: { x: 0.3, y: 0.2, w: 0.2, h: 0.3 },
    width: 640,
    height: 480,
    tag,
    score,
    said,
    sure: score >= 0.8,
    like: score > 0 ? 3 : 0,
    reason: "",
    drawn: false,
  };
}

/** A group of the faces of these files, the first its representative. */
function group(ids: number[]): FaceGroupRow {
  const first = face(ids[0] ?? 0);
  return { group: { file: first.file.id, face: 1 }, faces: ids.length, photos: ids.length, face: first, since: 0 };
}

const NO = { file: 0, face: 0 };
const groupSet = (ids: number[]): FaceSet => ({ kind: "group", tag: 0, group: { file: ids[0] ?? 0, face: 1 } });

/** Two groups; Mira with two faces of her own (one said, one taken from a photo) and two suggested; faces in no group. */
function overview(): FacesOverview {
  return {
    ...noFacesFound(),
    state: "ready",
    faces: 14,
    photos: 14,
    looked: 30,
    people: [{ tag: 7, name: "Mira Hoshi", byFace: true, faces: 2, photos: 2, waiting: 2, face: face(40, 7) }],
    groups: [group([10, 11, 12, 13]), group([20, 21, 22])],
    loose: 2,
  };
}

/** The app with the faces' view drawn and the sidebar beside it. */
async function started(view: FacesOverview = overview()) {
  const app = await startedApp();
  app.fake.faces.overview = view;
  const sets = app.fake.faces.sets;
  sets.set(
    setKey(groupSet([10, 11, 12, 13])),
    [10, 11, 12, 13].map((id) => face(id)),
  );
  sets.set(
    setKey(groupSet([20, 21, 22])),
    [20, 21, 22].map((id) => face(id)),
  );
  sets.set(setKey({ kind: "waiting", tag: 7, group: NO }), [face(41, 7, 0.91), face(42, 7, 0.55)]);
  sets.set(setKey({ kind: "person", tag: 7, group: NO }), [face(40, 7, 0, true), face(43, 7)]);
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

/** People in the sidebar's In the pictures. */
async function people(): Promise<HTMLElement> {
  const list = await screen.findByRole("list", { name: "In the pictures" });
  return within(list).getByRole("button", { name: /^People/ });
}

/** The app with the tab opened from People. */
async function opened(view: FacesOverview = overview()) {
  const app = await started(view);
  fireEvent.click(await people());
  return app;
}

describe("People in the sidebar's In the pictures (board 153)", () => {
  it("has the groups waiting for a name as an alert badge and the tooltip, and is not in To sort out", async () => {
    await started();
    const row = await people();
    expect(row.textContent).toBe("People2");
    expect(row.querySelector(".ap-badge--alert")).not.toBeNull();
    expect(row.closest("[title]")?.getAttribute("title")).toBe(
      "Groups of faces that look like one person, no one named for them",
    );
    expect(screen.queryByRole("list", { name: "To sort out" })).toBeNull();
  });

  it("shows with no badge once a tag asks, before any face is found", async () => {
    await started({ ...noFacesFound(), state: "looking", asked: true });
    const row = await people();
    expect(row.textContent).toBe("People");
  });

  it("is not there while no tag asks and no face is found", async () => {
    const { fv } = await started(noFacesFound());
    await vi.waitFor(() => expect(fv.inUse.value).toBe(false));
    expect(screen.queryByRole("list", { name: "In the pictures" })).toBeNull();
  });
});

/** Shows the kind To name and waits for the first group. */
async function toName(): Promise<void> {
  fireEvent.click(await screen.findByRole("radio", { name: "To name 2" }));
  await screen.findByRole("heading", { name: "These 4 faces look like one person" });
}

describe("the People tab", () => {
  it("opens with the kinds and their counts, and a person with faces waiting in two parts", async () => {
    await opened();
    await screen.findByRole("heading", { name: "People" });
    expect(screen.getByText("14 faces in 14 photos")).toBeTruthy();
    expect(screen.getByRole("radio", { name: "Named 1" }).getAttribute("aria-checked")).toBe("true");
    expect(screen.getByRole("radio", { name: "The others 2" })).toBeTruthy();
    await screen.findByRole("heading", { name: /^Mira Hoshi/ });
    expect(screen.getByText("2 confirmed faces in 2 photos; 2 suggested wait for your answer.")).toBeTruthy();
    // The root of board 163: the confirmed show beside what waits, each part with its own count.
    const suggested = screen.getByRole("group", { name: "Faces suggested for Mira Hoshi" });
    const confirmed = screen.getByRole("group", { name: "Faces confirmed as Mira Hoshi" });
    expect(within(suggested).getAllByRole("button")).toHaveLength(2);
    expect(within(confirmed).getAllByRole("button")).toHaveLength(2);
    expect(within(suggested).getByText("91%")).toBeTruthy();
  });

  it("ticks a sure suggestion first and confirms the ticked in one call", async () => {
    const { fake } = await opened();
    const confirm = await screen.findByRole("button", { name: "Confirm 1 ticked" });
    expect(screen.getByRole("checkbox", { name: "A face suggested for Mira Hoshi, 91%" })).toHaveProperty(
      "checked",
      true,
    );
    expect(screen.getByRole("checkbox", { name: "A face suggested for Mira Hoshi, 55%" })).toHaveProperty(
      "checked",
      false,
    );
    fireEvent.click(screen.getByRole("checkbox", { name: "A face suggested for Mira Hoshi, 55%" }));
    fireEvent.click(await screen.findByRole("button", { name: "Confirm 2 ticked" }));
    expect(confirm).toBeTruthy();
    await vi.waitFor(() =>
      expect(fake.faces.answered).toEqual([
        {
          faces: [
            { file: 41, face: 1 },
            { file: 42, face: 1 },
          ],
          tag: 7,
          answer: "yes",
        },
      ]),
    );
  });

  it("says Not the person on the confirmed ticked, nothing ticked first", async () => {
    const { fake } = await opened();
    const not = await screen.findByRole("button", { name: "Not Mira Hoshi: 0 ticked" });
    expect(not.hasAttribute("disabled")).toBe(true);
    expect(screen.getByText("Nothing is ticked first. Tick a face that is not Mira Hoshi.")).toBeTruthy();
    const taken = screen.getByRole("checkbox", {
      name: "A face of Mira Hoshi, 2 of 2, taken from your confirmed photo",
    });
    fireEvent.click(taken);
    fireEvent.click(await screen.findByRole("button", { name: "Not Mira Hoshi: 1 ticked" }));
    await vi.waitFor(() =>
      expect(fake.faces.answered).toEqual([{ faces: [{ file: 43, face: 1 }], tag: 7, answer: "no" }]),
    );
  });

  it("names a group with every face ticked in one call, a new person", async () => {
    const { fake } = await opened();
    await toName();
    const apart = screen.getByRole("button", { name: "Not the same person: 3 ticked" });
    expect(apart.getAttribute("aria-disabled")).toBe("true");
    expect(apart.getAttribute("title")).toBe("Untick the faces that are the person");
    fireEvent.click(screen.getByRole("button", { name: "Name 4 ticked…" }));
    const field = await screen.findByRole("textbox", { name: /Who is this/ });
    fireEvent.input(field, { target: { value: "Bea" } });
    fireEvent.click(await screen.findByRole("menuitem", { name: /New person “Bea”/ }));
    await vi.waitFor(() => expect(fake.faces.named).toHaveLength(1));
    expect(fake.faces.named[0]?.faces).toHaveLength(4);
    expect(fake.faces.named[0]?.name).toBe("Bea");
  });

  it("takes the ticked strangers out of a group, never its first face", async () => {
    const { fake } = await opened();
    await toName();
    fireEvent.click(screen.getByRole("checkbox", { name: "All 4" }));
    fireEvent.click(screen.getByRole("checkbox", { name: "A face, 2 of 4" }));
    fireEvent.click(await screen.findByRole("button", { name: "Not the same person: 1 ticked" }));
    await vi.waitFor(() =>
      expect(fake.faces.apart).toEqual([{ faces: [{ file: 11, face: 1 }], from: { file: 10, face: 1 } }]),
    );
  });

  it("hides a group from its More, and shows a hidden one again under the filter Hidden", async () => {
    const hidden = { ...group([30, 31, 32]), faces: 4, since: 1 };
    const { fake } = await opened({ ...overview(), hidden: [hidden] });
    fake.faces.sets.set(setKey({ kind: "hidden", tag: 0, group: { file: 30, face: 1 } }), [
      face(30),
      face(31),
      face(32),
      face(33),
    ]);
    await toName();
    fireEvent.click(screen.getByRole("button", { name: "More for this group" }));
    const menu = await screen.findByRole("menu");
    expect(
      within(menu)
        .getAllByRole("menuitem")
        .map((m) => m.textContent),
    ).toEqual([expect.stringContaining("Open the photos"), "Hide these faces", "Not a face: 4 tickedX"]);
    fireEvent.click(within(menu).getByRole("menuitem", { name: /Hide these faces/ }));
    await vi.waitFor(() => expect(fake.faces.hidden).toEqual([{ file: 10, face: 1 }]));
    const { fv } = { fv: await import("../faceview") };
    await act(() => fv.setHidden(true));
    await screen.findByRole("heading", { name: "These 4 faces look like one person" });
    fireEvent.click(screen.getByRole("button", { name: "Show again" }));
    await vi.waitFor(() => expect(fake.faces.shown).toEqual([{ file: 30, face: 1 }]));
  });

  it("reads the list and the set again after an answer given in the viewer over it, so the face leaves Suggested (board 213)", async () => {
    const { fake, api } = await opened();
    const suggested = await screen.findByRole("group", { name: "Faces suggested for Mira Hoshi" });
    expect(within(suggested).getAllByRole("button")).toHaveLength(2);
    // The photo of the first suggested face, as the viewer reads it, and what Go answers after Not Mira Hoshi.
    const inPhoto: FileFace = {
      number: 1,
      box: face(41).box,
      score: 0.9,
      counts: true,
      read: true,
      failed: false,
      taken: 0,
      suggested: 7,
      suggestedScore: 0.91,
      answers: [],
      drawn: false,
      byBox: false,
    };
    const mira = { tag: 7, name: "Mira Hoshi", byFace: true, faces: 2, photos: 2, waiting: 1, face: face(40, 7) };
    fake.faces.overview = { ...overview(), people: [mira] };
    fake.faces.sets.set(setKey({ kind: "waiting", tag: 7, group: NO }), [face(42, 7, 0.55)]);
    const faces = await import("../faces");
    await act(async () => {
      expect(await faces.answerSuggested(41, inPhoto, "no")).toBe(true);
    });
    expect(api.setFace).toHaveBeenCalledWith(41, 7, inPhoto.box, "no");
    await vi.waitFor(() =>
      expect(
        within(screen.getByRole("group", { name: "Faces suggested for Mira Hoshi" })).getAllByRole("button"),
      ).toHaveLength(1),
    );
    expect(screen.getByText("2 confirmed faces in 2 photos; 1 suggested waits for your answer.")).toBeTruthy();
  });

  it("reads the list again after an undo, which may have taken an answer back", async () => {
    const { api } = await opened();
    await screen.findByRole("heading", { name: /^Mira Hoshi/ });
    const reads = vi.mocked(api.facesOverview).mock.calls.length;
    const undo = await import("../undo");
    await act(async () => {
      await undo.undoStep(1);
    });
    await vi.waitFor(() => expect(vi.mocked(api.facesOverview).mock.calls.length).toBeGreaterThan(reads));
  });

  it("holds the list still and offers the faces that came once their count held still", async () => {
    const { fake } = await opened();
    await screen.findByRole("heading", { name: /^Mira Hoshi/ });
    vi.useFakeTimers();
    fake.faces.found = 17;
    await act(async () => {
      fake.facesChanged();
      await vi.advanceTimersByTimeAsync(4000);
    });
    expect(screen.queryByText(/since this list was read/)).toBeNull();
    await act(async () => {
      await vi.advanceTimersByTimeAsync(1000);
    });
    expect(screen.getByText("3 new faces since this list was read.")).toBeTruthy();
    vi.useRealTimers();
    fake.faces.overview = { ...overview(), faces: 17 };
    fireEvent.click(screen.getByRole("button", { name: "Show them" }));
    await vi.waitFor(() => expect(screen.queryByText(/since this list was read/)).toBeNull());
  });

  it("offers new suggestions once the count held still, though no face came", async () => {
    const { fake } = await opened();
    await screen.findByRole("heading", { name: /^Mira Hoshi/ });
    vi.useFakeTimers();
    await act(async () => {
      fake.facesChanged(true);
      await vi.advanceTimersByTimeAsync(4000);
    });
    expect(screen.queryByText(/since this list was read/)).toBeNull();
    await act(async () => {
      fake.facesChanged(false);
      await vi.advanceTimersByTimeAsync(5000);
    });
    expect(screen.getByText("New suggestions since this list was read.")).toBeTruthy();
    vi.useRealTimers();
    fireEvent.click(screen.getByRole("button", { name: "Show them" }));
    await vi.waitFor(() => expect(screen.queryByText(/since this list was read/)).toBeNull());
  });

  it("names a person from the empty tab, Recognise by face on (board 172)", async () => {
    const { api } = await opened({ ...noFacesFound(), asked: true });
    fireEvent.click(await screen.findByRole("button", { name: "Name a person…" }));
    expect(screen.getByRole("button", { name: "Open the people in Tags" })).toBeTruthy();
    fireEvent.input(screen.getByRole("textbox", { name: "Name" }), { target: { value: "Ana Pole" } });
    fireEvent.click(screen.getByRole("button", { name: "Name" }));
    await vi.waitFor(() => expect(api.createTag).toHaveBeenCalledWith("person", "Ana Pole"));
    await vi.waitFor(() => expect(api.setTagByFace).toHaveBeenCalledWith(expect.any(Number), true));
    await vi.waitFor(() => expect(screen.queryByRole("textbox", { name: "Name" })).toBeNull());
  });

  it("says how to start before a tag asks, once a face is found by none", async () => {
    await opened({ ...noFacesFound(), asked: true });
    await screen.findByText(/Looking for faces|No face is looked for yet/);
  });

  it("marks the ticked not a face with X, in one call (board 212)", async () => {
    const { fake } = await opened();
    const suggested = await screen.findByRole("group", { name: "Faces suggested for Mira Hoshi" });
    fireEvent.keyDown(suggested, { key: "x" });
    await vi.waitFor(() => expect(fake.faces.notFaced).toEqual([[{ file: 41, face: 1 }]]));
  });

  it("marks one face alone from its own menu, ticked or not (board 212)", async () => {
    const { fake } = await opened();
    const taken = await screen.findByRole("button", {
      name: "A face of Mira Hoshi, 2 of 2, taken from your confirmed photo",
    });
    fireEvent.contextMenu(taken, { clientX: 40, clientY: 40 });
    const menu = await screen.findByRole("menu", { name: "This face" });
    fireEvent.click(within(menu).getByRole("menuitem", { name: /^Not a face/ }));
    await vi.waitFor(() => expect(fake.faces.notFaced).toEqual([[{ file: 43, face: 1 }]]));
  });

  it("finds the faces marked not a face again in The others, each with It is a face (board 212)", async () => {
    const { fake, api } = await opened({ ...overview(), notFaces: 1 });
    fake.faces.sets.set(setKey({ kind: "notface", tag: 0, group: NO }), [face(50)]);
    fireEvent.click(await screen.findByRole("radio", { name: "The others 3" }));
    fireEvent.click(await screen.findByText("Marked not a face"));
    const one = await screen.findByRole("button", { name: "A face, 1 of 1" });
    fireEvent.contextMenu(one, { clientX: 40, clientY: 40 });
    const menu = await screen.findByRole("menu", { name: "This face" });
    expect(within(menu).queryByRole("menuitem", { name: /^Not a face/ })).toBeNull();
    fireEvent.click(within(menu).getByRole("menuitem", { name: "It is a face" }));
    await vi.waitFor(() => expect(api.isFace).toHaveBeenCalledWith(50, face(50).box));
  });

  it("has It is a face as the button of a face marked in the face's pane (board 212)", async () => {
    const { fake, api } = await opened({ ...overview(), notFaces: 1 });
    fake.faces.sets.set(setKey({ kind: "notface", tag: 0, group: NO }), [face(50)]);
    fake.faces.files.set(50, {
      state: "ready",
      reason: "",
      detector: "yunet",
      recogniser: "sface",
      width: 640,
      height: 480,
      faces: [],
      notFaces: [face(50).box],
      notFacesMs: [Date.UTC(2026, 11, 11, 12)],
    });
    fireEvent.click(await screen.findByRole("radio", { name: "The others 3" }));
    fireEvent.click(await screen.findByText("Marked not a face"));
    const pane = await screen.findByRole("region", { name: "This face" });
    expect(await within(pane).findByText(/^Marked by you, /)).toBeTruthy();
    fireEvent.click(await within(pane).findByRole("button", { name: /It is a face/ }));
    await vi.waitFor(() => expect(api.isFace).toHaveBeenCalledWith(50, face(50).box));
  });

  it("says a person's faces are being matched while their fit waits, in place of nothing waits (board 214)", async () => {
    const mira = { tag: 7, name: "Mira Hoshi", byFace: true, faces: 2, photos: 2, waiting: 0, face: face(40, 7) };
    const app = await started({ ...overview(), people: [mira] });
    app.fake.faces.sets.set(setKey({ kind: "waiting", tag: 7, group: NO }), []);
    app.fake.faces.matching = [7];
    fireEvent.click(await people());
    fireEvent.click(await screen.findByRole("radio", { name: "Named 1" }));
    expect(await screen.findByText("Matching Mira Hoshi's faces")).toBeTruthy();
    app.fake.faces.matching = [];
    await act(async () => app.fv.changed());
    expect(await screen.findByText("Nothing waits for your answer for Mira Hoshi.")).toBeTruthy();
  });

  it("says the suggestions are being updated, and keeps those it has, until Go says they are made again (board 214, section 6)", async () => {
    const mira = { tag: 7, name: "Mira Hoshi", byFace: true, faces: 2, photos: 2, waiting: 1, face: face(40, 7) };
    const app = await started({ ...overview(), people: [mira] });
    app.fake.faces.sets.set(setKey({ kind: "waiting", tag: 7, group: NO }), [face(41, 7)]);
    app.fake.faces.matching = [7];
    fireEvent.click(await people());
    fireEvent.click(await screen.findByRole("radio", { name: "Named 1" }));
    await vi.waitFor(() => expect(screen.getAllByText("Updating the suggestions…")).toHaveLength(2));
    expect(screen.getByText("these stay until the new ones are ready")).toBeTruthy();
    expect(screen.getByTitle("Updating the suggestions").textContent).toBe("1 …");
    expect(screen.queryByText("Matching Mira Hoshi's faces")).toBeNull();
    expect(screen.getByRole("group", { name: "Faces suggested for Mira Hoshi" })).toBeTruthy();
    app.fake.faces.matching = [];
    await act(async () => app.fv.changed());
    await vi.waitFor(() => expect(screen.queryByText("Updating the suggestions…")).toBeNull());
    expect(screen.queryByTitle("Updating the suggestions")).toBeNull();
    expect(screen.getByRole("group", { name: "Faces suggested for Mira Hoshi" })).toBeTruthy();
  });

  it("says Recognise by face is off for a person, Off in Waiting, with Turn it on (board 214)", async () => {
    const off = { tag: 7, name: "Mira Hoshi", byFace: false, faces: 2, photos: 2, waiting: 0, face: face(40, 7) };
    const { api } = await opened({ ...overview(), people: [off] });
    fireEvent.click(await screen.findByRole("radio", { name: "Named 1" }));
    expect(await screen.findByText("Recognise by face is off for Mira Hoshi.")).toBeTruthy();
    expect(screen.getByText("Off")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Turn it on" }));
    await vi.waitFor(() => expect(api.setTagByFace).toHaveBeenCalledWith(7, true));
  });
});
