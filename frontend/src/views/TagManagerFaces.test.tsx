// Recognise by face in the tag manager's panel as drawn (boards 146 and
// 147), over a fake API: the switch on a person tag and on no other, its
// state line, the way to Settings › Models, the faces used with their menu,
// and the pictures that gave no face; folded at first with its line (board
// 243).

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { TagFaceScoring, UsedFace } from "../api";
import { fileRow } from "../test/fakeApi";
import { noFaceScoring } from "../test/fakeModels";
import { startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const usedFace = (id: number): UsedFace => ({
  file: { ...fileRow(id), thumbV: "v1" },
  number: 1,
  box: { x: 0.4, y: 0.2, w: 0.2, h: 0.3 },
  width: 800,
  height: 600,
  said: false,
});

const matching = (tag: number, over: Partial<TagFaceScoring> = {}): TagFaceScoring => ({
  tag,
  state: "matching",
  pictures: 3,
  gave: 2,
  examples: 9,
  noFace: 0,
  several: 0,
  unclear: 1,
  pending: 0,
  negatives: 0,
  rule: "centroid",
  rulePositives: 9,
  ruleNegatives: 0,
  fittedMs: 1,
  due: false,
  ...over,
});

/** Mira Hoshi (person) and Shenhe (character); the manager open on the tag asked for. */
async function opened(which: "Mira Hoshi" | "Shenhe" = "Mira Hoshi") {
  const app = await startedApp(async (api) => {
    await api.addNewTag([101, 102, 103], "person:Mira Hoshi");
    await api.addNewTag([101], "character:Shenhe");
  });
  const { api } = app;
  const tags = await api.tags();
  const mira = tags.find((x) => x.name === "Mira Hoshi")?.id ?? 0;
  const chosen = tags.find((x) => x.name === which)?.id ?? 0;
  await vi.waitFor(() => expect(app.boot.info.value).not.toBeNull());
  const tabs = await import("../tabs");
  tabs.start(app.boot.info.value);
  await (await import("../tagging")).readVocabulary();
  const tm = await import("../tagmanager");
  const { TagManager } = await import("./TagManager");
  tabs.openTags();
  (await import("../metadata")).setOpen("tagFaces", true);
  render(<TagManager />);
  await screen.findByRole("grid");
  tm.choose(chosen);
  await screen.findByRole("textbox", { name: "Name" });
  return { ...app, tabs, tm, mira };
}

describe("Recognise by face in the tag's panel", () => {
  it("is offered on a person tag, off at first; a character says it is for a person, Make it a person sets the kind (board 183)", async () => {
    const { api } = await opened("Shenhe");
    expect(screen.queryByRole("switch", { name: "Recognise by face" })).toBeNull();
    expect(screen.getByText("Recognise by face is for a person.")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Make it a person" }));
    await vi.waitFor(() => expect(api.setTagKind).toHaveBeenCalledWith(expect.any(Number), "person"));
    const toggle = await screen.findByRole("switch", { name: "Recognise by face" });
    expect(toggle.getAttribute("aria-checked")).toBe("false");
    expect(screen.queryByRole("button", { name: "Make it a person" })).toBeNull();
  });

  it("is folded at first with its line, and opens on a press, kept with the panel's folds (board 243)", async () => {
    const { api } = await opened();
    const meta = await import("../metadata");
    meta.setOpen("tagFaces", false);
    await vi.waitFor(() => expect(screen.queryByRole("switch", { name: "Recognise by face" })).toBeNull());
    expect(screen.getByText("Off")).toBeTruthy();
    const fold = screen.getByRole("region", { name: "Recognise by face" });
    fireEvent.click(within(fold).getByRole("button", { name: "Recognise by face" }));
    await screen.findByRole("switch", { name: "Recognise by face" });
    expect(api.savePanel).toHaveBeenLastCalledWith(expect.objectContaining({ tagFaces: true }));
  });

  it("opens on the people from the viewer's toast, the tags of kind Person listed", async () => {
    const { tm, tabs } = await opened();
    tabs.openSettings();
    tm.openKind("person");
    await vi.waitFor(() => expect(tabs.activeTab()?.kind).toBe("tags"));
    expect(tm.shown.value).toBe("person");
    expect(tm.list.filters.value.kind).toBe("person");
  });

  it("says nothing of faces on a series tag", async () => {
    const { tm } = await opened();
    await tm.setKind("series");
    await vi.waitFor(() => expect(screen.queryByRole("switch", { name: "Recognise by face" })).toBeNull());
    expect(screen.queryByText("Recognise by face is for a person.")).toBeNull();
    expect(screen.queryByRole("button", { name: "Make it a person" })).toBeNull();
  });

  it("switches on as one call, then says a model is missing with the way to Settings › Models", async () => {
    const { api, mira, tabs } = await opened();
    const toggle = screen.getByRole("switch", { name: "Recognise by face" });
    expect(toggle.getAttribute("aria-checked")).toBe("false");
    expect(screen.getByText(/Works on photos only/)).toBeTruthy();
    fireEvent.click(toggle);
    await vi.waitFor(() => expect(api.setTagByFace).toHaveBeenCalledWith(mira, true));
    await screen.findByText(/not both in use yet/);
    fireEvent.click(screen.getByRole("button", { name: "Open Models" }));
    expect(tabs.activeTab()?.kind).toBe("settings");
  });

  it("opens the person in Faces, the one queue of face suggestions (board 172)", async () => {
    const { tabs } = await opened();
    fireEvent.click(screen.getByRole("switch", { name: "Recognise by face" }));
    fireEvent.click(await screen.findByRole("button", { name: "Open in People" }));
    expect(tabs.activeTab()?.kind).toBe("faces");
  });

  it("keeps Delete the tag apart, in the danger tone, with its count", async () => {
    await opened();
    const del = screen.getByRole("button", { name: "Delete the tag from 3 files" });
    expect(del.className).toContain("ap-btn--danger");
    expect(del.closest(".tagman__danger")).not.toBeNull();
  });

  it("lists the faces used, opens a face's menu and takes a face out with Not this person", async () => {
    const { api, fake, mira } = await opened();
    fake.models.scoring = {
      embedder: "siglip",
      minExamples: 5,
      tags: [],
      faces: { ...noFaceScoring(), detector: "yunet", recogniser: "sface", tags: [matching(mira)] },
    };
    fake.faces.used.set(mira, {
      pictures: 3,
      total: 2,
      faces: [usedFace(101), usedFace(102)],
      noFace: [],
      several: [],
      unclear: [103],
      pending: [],
    });
    fireEvent.click(screen.getByRole("switch", { name: "Recognise by face" }));
    await screen.findByText("Using 9 faces from your 3 pictures of Mira Hoshi.");
    const first = await screen.findByRole("button", { name: /A face used, 1 of 2/ });
    expect(first.querySelector("img")?.getAttribute("src")).toContain("/thumb/101");
    expect(screen.getByRole("button", { name: /not clear which is Mira Hoshi/ })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Show 1 unclear picture" })).toBeTruthy();
    fireEvent.click(first);
    const menu = await screen.findByRole("menu", { name: "A face used" });
    fireEvent.click(within(menu).getByRole("menuitem", { name: "Not Mira Hoshi" }));
    await vi.waitFor(() => expect(api.setFace).toHaveBeenCalledWith(101, mira, usedFace(101).box, "no"));
  });
});
