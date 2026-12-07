// A person searched by name as it is drawn (board 159), over a fake API,
// in Pictures made a library folder: the list's line of a person, the chip
// person: picked from it, the strip's count with Only by face and Review,
// each tile's caption and the face's box, Found by in Details, the banner
// of the tag alone, and the error for a name no person has.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, onTestFinished, vi } from "vitest";
import type { PersonSearch } from "../api";
import { controlsOf } from "../test/fakeApi";
import { startedApp } from "../test/app";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

/** Mira as Go says it of a search: found by face, 1 tagged and 2 by face, 3 more Not sure. */
const mira = (tag: number, over: Partial<PersonSearch> = {}): PersonSearch => ({
  tag,
  name: "Mira",
  faces: "on",
  tagged: 1,
  byFace: 2,
  unsure: 3,
  looking: 0,
  ...over,
});

/** Pictures as a library folder with the person Mira recognised by face; the toolbar, the strip and the folder drawn. */
async function drawn() {
  const all = await startedApp(async (api) => {
    controlsOf(api).libraryFolder(4);
  });
  const api = await import("../api");
  const tag = await api.createTag("person", "Mira");
  await api.setTagByFace(tag.id, true);
  const tagging = await import("../tagging");
  await tagging.readVocabulary();
  const searching = await import("../searching");
  onTestFinished(searching.listen());
  const { Toolbar } = await import("./Toolbar");
  const { ScopeStrip } = await import("./SearchStrip");
  const { Folder } = await import("./Folder");
  render(
    <>
      <Toolbar />
      <ScopeStrip />
      <Folder />
    </>,
  );
  const field = await screen.findByRole("textbox", { name: "Search" });
  return { ...all, field, tag: tag.id };
}

describe("a person searched by name", () => {
  it("is offered after tag: as person:, with how many are tagged, and picked as the person's chip", async () => {
    const { field, s } = await drawn();
    const filtering = await import("../filtering");
    fireEvent.input(field, { target: { value: "tag:mira" } });
    const list = await screen.findByRole("menu", { name: "Tags for the search" });
    const line = within(list).getAllByRole("menuitem")[0];
    expect(line?.textContent).toContain("person:Mira");
    expect(line?.textContent).toContain("Person · 0 tagged");
    fireEvent.click(line as HTMLElement);
    expect(filtering.filter.value.terms).toEqual([{ key: "person", value: "Mira", negated: false }]);
    expect(filtering.filter.value.bestMatch).toBe(true);
    await vi.waitFor(() => expect(s.searched.value.text).toBe("person:Mira"));
  });

  it("counts the tagged and the found by face, and Only by face writes -tag:", async () => {
    const { field, fake, tag, s } = await drawn();
    const filtering = await import("../filtering");
    fake.search.people = [mira(tag)];
    fireEvent.input(field, { target: { value: "person:Mira " } });
    expect(
      await screen.findByText(/files match in Pictures and the folders below it: 1 tagged, 2 by face$/),
    ).toBeTruthy();
    expect(screen.getByText("3 more are not sure")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Review 3" })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Only by face: 2" }));
    expect(filtering.filter.value.terms).toEqual([
      { key: "person", value: "Mira", negated: false },
      { key: "tag", value: "Mira", negated: true },
    ]);
    await vi.waitFor(() => expect(s.searched.value.text).toBe("person:Mira -tag:Mira"));
  });

  it("says on each tile how it was found, and draws the face that matched", async () => {
    const { field, fake, tag } = await drawn(); // Pictures lists 401, then 260 down
    fake.search.people = [mira(tag)];
    fake.search.personMatches = new Map([
      [401, { id: 401, tagged: true, face: false, score: 0, box: { x: 0, y: 0, w: 0, h: 0 } }],
      [260, { id: 260, tagged: false, face: true, score: 0.84, box: { x: 0.2, y: 0.2, w: 0.2, h: 0.2 } }],
      [259, { id: 259, tagged: true, face: true, score: 0.93, box: { x: 0.4, y: 0.3, w: 0.2, h: 0.2 } }],
    ]);
    fireEvent.input(field, { target: { value: "person:Mira " } });
    expect(await screen.findByText("By face 84%")).toBeTruthy();
    expect(screen.getByText("Tagged")).toBeTruthy();
    expect(screen.getByText("Tagged and by face")).toBeTruthy();
    expect(screen.getAllByRole("img", { name: "The face that matched" })).toHaveLength(2);
    (await import("../viewmode")).setView("details");
    expect(await screen.findByText("Found by")).toBeTruthy();
    expect(screen.getByText("Tag and face")).toBeTruthy();
    expect(screen.getByText("84%")).toBeTruthy();
  });

  it("says why a person is found by the tag alone, with the way to the switch", async () => {
    const { field, fake, tag } = await drawn();
    fake.search.people = [mira(tag, { faces: "off" })];
    fireEvent.input(field, { target: { value: "person:Mira " } });
    expect(
      await screen.findByText("Mira is found by the tag alone: Recognise by face is off for this person."),
    ).toBeTruthy();
    expect(screen.getByRole("button", { name: "Open the tag" })).toBeTruthy();
    expect(screen.queryByText(/by face$/)).toBeNull();
  });
});
