// Reading in the Descriptions tab (board 239): it opens at a picture and
// walks the whole list, past the rows read; it gives the list back with the
// last one read chosen and the picks kept; Save and go on opens the next
// picture's field; a corrected text keeps its place until the list is back;
// and a text not saved is asked about before an arrow, Escape, another
// search or the tab's close leaves it. And the view, kept between starts.

import { describe, expect, it, vi } from "vitest";
import type { DescriptionDTO, DescriptionRow } from "./api";
import { freshApi } from "./test/app";
import { noDescription } from "./test/fakeDescribe";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const rowOf = (file: number): DescriptionRow => ({
  file,
  name: `img${file}.png`,
  dirPath: "D:\\Refs",
  text: `horse ${file}`,
  cutStart: false,
  cutEnd: false,
  marks: [],
  model: "qwen",
  current: true,
  edited: false,
  madeMs: 1,
  state: "described",
  reason: "",
  score: 0,
});

const described = (file: number): DescriptionDTO => ({ ...noDescription(), text: `horse ${file}`, state: "done" });

/** The tab open over as many described pictures, their files from 1. */
async function opened(count: number) {
  const { api, fake } = await freshApi();
  fake.descriptions.rows = Array.from({ length: count }, (_, i) => rowOf(i + 1));
  for (let file = 1; file <= count; file++) fake.descriptions.descriptions.set(file, described(file));
  const tab = await import("./descriptionstab");
  const tabs = await import("./tabs");
  const dv = await import("./descriptionsview");
  const rd = await import("./descriptionsreading");
  const us = await import("./unsaved");
  tabs.openDescriptions();
  await vi.waitFor(() => expect(dv.rows.value.size).toBe(Math.min(count, dv.PAGE)));
  return { api, fake, tab, tabs, dv, rd, us };
}

describe("walking", () => {
  it("goes through every picture found, not only the rows read", async () => {
    const { dv, rd } = await opened(450);
    await rd.openAt(199);
    expect(rd.shown.value?.description.text).toBe("horse 200");
    rd.step(1);
    await vi.waitFor(() => expect(rd.shown.value?.file).toBe(201));
    await vi.waitFor(() => expect(dv.chosenRow()?.file).toBe(201));
    rd.goTo(449);
    await vi.waitFor(() => expect(dv.chosenRow()?.file).toBe(450));
    rd.step(1); // past the last: stays
    expect(dv.cursor.value).toBe(449);
  });

  it("gives the list back with the last one read chosen and the picks kept", async () => {
    const { dv, rd } = await opened(5);
    dv.flip(1);
    await rd.openAt(0);
    rd.step(1);
    rd.step(1);
    rd.escape();
    expect(rd.reading.value).toBe(false);
    expect(dv.chosenRow()?.file).toBe(3);
    expect(dv.pickedFiles()).toEqual([1, 2]);
  });

  it("goes back to the list with the keys in its search on Ctrl F", async () => {
    const { dv, rd } = await opened(3);
    const before = dv.findFocus.value;
    await rd.openAt(1);
    rd.find();
    expect(rd.reading.value).toBe(false);
    expect(dv.findFocus.value).toBe(before + 1);
  });
});

describe("editing", () => {
  it("opens the field with F2 from the list, and saves and goes on to the next one's", async () => {
    const { api, rd } = await opened(2);
    await rd.openAt(0, true);
    expect(rd.editing.value).toBe("horse 1");
    rd.editing.value = "my words";
    await rd.saveNext();
    expect(api.editDescription).toHaveBeenCalledWith(1, "my words");
    await vi.waitFor(() => expect(rd.editing.value).toBe("horse 2"));
    rd.editing.value = "the last one";
    await rd.saveNext(); // on the last one it is Save
    expect(api.editDescription).toHaveBeenCalledWith(2, "the last one");
    expect(rd.editing.value).toBeNull();
    expect(rd.reading.value).toBe(true);
  });

  it("does not make the model's text yours when it was left as it was", async () => {
    const { api, rd } = await opened(2);
    await rd.openAt(0, true);
    await rd.saveNext();
    expect(api.editDescription).not.toHaveBeenCalled();
    await vi.waitFor(() => expect(rd.editing.value).toBe("horse 2"));
  });

  it("keeps a corrected picture in its place until the list is back", async () => {
    const { fake, dv, rd } = await opened(3);
    await rd.openAt(1, true);
    rd.editing.value = "a grey mare";
    fake.descriptions.rows = [rowOf(1), rowOf(3)]; // it no longer has the word
    await rd.saveEdit();
    expect(dv.fileOrder()).toEqual([1, 2, 3]);
    expect(dv.total.value).toBe(3);
    rd.escape();
    await vi.waitFor(() => expect(dv.total.value).toBe(2));
  });
});

describe("a text not saved", () => {
  it("is asked about before an arrow leaves it, and saved, dropped or kept", async () => {
    const { api, dv, rd, us } = await opened(3);
    await rd.openAt(0, true);
    rd.editing.value = "half a thought";
    rd.step(1);
    expect(us.leaving.value).not.toBeNull();
    expect(dv.cursor.value).toBe(0);
    us.stay();
    expect(rd.editing.value).toBe("half a thought");
    rd.step(1);
    await us.saveAndLeave();
    expect(api.editDescription).toHaveBeenCalledWith(1, "half a thought");
    expect(dv.cursor.value).toBe(1);
  });

  it("is asked about by Escape; a field left as it was is just left, and a second Escape goes back", async () => {
    const { api, rd, us } = await opened(3);
    await rd.openAt(0, true);
    rd.escape();
    expect(us.leaving.value).toBeNull();
    expect(rd.editing.value).toBeNull();
    expect(rd.reading.value).toBe(true);
    rd.startEdit();
    rd.editing.value = "half a thought";
    rd.escape();
    us.dropAndLeave();
    expect(rd.editing.value).toBeNull();
    expect(rd.reading.value).toBe(true);
    rd.escape();
    expect(rd.reading.value).toBe(false);
    expect(api.editDescription).not.toHaveBeenCalled();
  });

  it("keeps the tab open until the question is answered, closed as one or among others", async () => {
    const { tabs, rd, us } = await opened(3);
    tabs.openQueue();
    const other = tabs.active.value;
    tabs.openDescriptions();
    await rd.openAt(0, true);
    rd.editing.value = "half a thought";
    const open = tabs.tabs.value.length;
    tabs.closeActive();
    expect(tabs.tabs.value).toHaveLength(open);
    expect(us.leaving.value).not.toBeNull();
    us.stay();
    tabs.closeSide(other, "others");
    expect(tabs.descriptionsShown()).toBe(true);
    us.dropAndLeave();
    expect(tabs.tabs.value).toHaveLength(open - 1);
    expect(rd.reading.value).toBe(false);
  });

  it("is kept while another search is asked for, and the search follows the answer", async () => {
    const { dv, tabs, rd, us } = await opened(3);
    await rd.openAt(0, true);
    rd.editing.value = "half a thought";
    tabs.openDescriptions("horse 2");
    expect(rd.editing.value).toBe("half a thought");
    expect(dv.query.value.text).toBe("");
    us.dropAndLeave();
    expect(rd.reading.value).toBe(false);
    await vi.waitFor(() => expect(dv.total.value).toBe(1));
    expect(dv.query.value.text).toBe("horse 2");
  });

  it("stays when descriptions are written meanwhile", async () => {
    const { fake, rd } = await opened(3);
    await rd.openAt(0, true);
    rd.editing.value = "half a thought";
    fake.descriptions.descriptions.set(1, { ...described(1), text: "another" });
    await (await import("./descriptionstab")).open();
    expect(rd.editing.value).toBe("half a thought");
  });
});

describe("the view", () => {
  it("is Cards the first time, then the one left, kept by Go", async () => {
    const { api } = await freshApi();
    const look = await import("./descriptionslook");
    look.startView(await api.boot());
    expect(look.view.value).toBe("cards");
    look.setView("lines");
    await vi.waitFor(() => expect(api.saveDescriptionsView).toHaveBeenCalledWith("lines"));
    look.view.value = "cards";
    look.startView(await api.boot());
    expect(look.view.value).toBe("lines");
  });
});
