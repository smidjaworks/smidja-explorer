// The search over the settings (board 176), over a fake API: a word finds
// the settings that say it in any section, each with its section; a hit
// opens its section with the row marked; Ctrl+F puts the cursor in the
// field; Escape empties it first.

import { fireEvent, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { openSettingsAt, startedApp } from "../test/app";
import { actFlush } from "../test/flush";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** Rows that do something now and set nothing. */
const NOT_SETTINGS: readonly string[] = ["Run now"];

/** The settings open, the search empty. */
async function opened() {
  await startedApp();
  const sf = await import("../settingsfind");
  sf.search.value = "";
  const set = await openSettingsAt();
  const list = within(await screen.findByRole("navigation", { name: "Sections of the settings" }));
  return { set, sf, list };
}

describe("the settings' search", () => {
  it("finds a setting by its words in any section, the section as its note", async () => {
    const { sf } = await opened();
    const hits = sf.find("copies");
    expect(hits.map((h) => [h.label, h.note])).toContainEqual(["Copies of the library", "Backup and transfer"]);
    expect(sf.find("   ")).toEqual([]);
  });

  it("finds every row the sections draw, and the parts named by a heading alone", async () => {
    const { set, sf } = await opened();
    const found = (label: string, section: string): boolean =>
      sf.find(label).some((h) => h.label === label && h.row.section === section);
    const drawn: string[] = [];
    const missed: string[] = [];
    for (const section of set.sections) {
      set.goTo(section);
      await actFlush();
      for (const row of document.querySelectorAll(".settings__content .ap-setrow__title")) {
        const label = row.textContent ?? "";
        drawn.push(label);
        if (!found(label, section) && !NOT_SETTINGS.includes(label)) missed.push(`${section}: ${label}`);
      }
    }
    expect(missed).toEqual([]);
    expect(drawn).toEqual(
      expect.arrayContaining(["When to work on the graphics card", "Reach the marketplace", "Copies kept"]),
    );
    const headings = {
      "Hidden notes": "folders",
      "Shown first": "tags",
      "Inside the sections": "sidebar",
      Sequences: "background",
      Limits: "background",
      "Quiet period, seconds": "background",
      "What can be won back": "storage",
      "Sent list": "privacy",
      "Requests to the internet": "privacy",
      "Install only extensions that are at least": "extensions",
    };
    for (const [label, section] of Object.entries(headings))
      expect([label, found(label, section)]).toEqual([label, true]);
  });

  it("lists the hits in place of the sections, and a hit opens its section with the row marked", async () => {
    const { set, list } = await opened();
    fireEvent.input(list.getByRole("textbox", { name: "Search settings" }), { target: { value: "default order" } });
    expect(list.getByRole("heading", { name: "1 setting found" })).toBeTruthy();
    expect(list.queryByRole("heading", { name: "Library" })).toBeNull();
    fireEvent.click(list.getByRole("button", { name: /Default order/ }));
    expect(set.section.value).toBe("browsing");
    const content = document.querySelector<HTMLElement>(".settings__content");
    await vi.waitFor(() => expect(content?.querySelector(".settings__hit")?.textContent).toMatch(/^Default order/));
  });

  it("says when nothing matches", async () => {
    const { list } = await opened();
    fireEvent.input(list.getByRole("textbox", { name: "Search settings" }), { target: { value: "zzzz" } });
    expect(list.getByRole("heading", { name: "No setting matches “zzzz”" })).toBeTruthy();
  });

  it("takes the cursor on Ctrl+F, and Escape empties the search before it closes the tab", async () => {
    const { set, sf, list } = await opened();
    const field = list.getByRole("textbox", { name: "Search settings" });
    fireEvent.keyDown(window, { key: "f", ctrlKey: true });
    await vi.waitFor(() => expect(document.activeElement).toBe(field));
    sf.search.value = "theme";
    fireEvent.keyDown(document.body, { key: "Escape" });
    expect(sf.search.value).toBe("");
    expect(set.open.value).toBe(true);
  });
});
