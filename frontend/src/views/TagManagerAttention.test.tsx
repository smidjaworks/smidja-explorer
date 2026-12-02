// The tag manager's second half as it is drawn (board 38), over a fake API:
// the suggested counts that open the review tab, the possible duplicates
// with their merge questions and "Not the same", the names from sites, the
// ignored names, and the empty states.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { reviewGroup } from "../test/fakeReview";
import { startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const type = (field: HTMLElement, text: string): boolean => fireEvent.input(field, { target: { value: text } });

/** The app started with three tags alike and one suggested, the manager open in its tab and drawn. */
async function opened() {
  const app = await startedApp(async (api) => {
    await api.addNewTag([101, 102, 103], "hatsune miku");
    await api.addNewTag([104], "hatsune_miku");
    await api.addNewTag([], "aemeath");
  });
  app.fake.suggest(2, 5);
  const tabs = await import("../tabs");
  const review = await import("../review");
  const { TagManager } = await import("./TagManager");
  tabs.openTags();
  render(<TagManager />);
  await screen.findByRole("grid");
  return { ...app, tabs, review };
}

/** The line at the left of this name. */
const line = (name: RegExp): HTMLElement => screen.getByRole("button", { name });

describe("the tag manager's second half", () => {
  it("shows the suggested count, and a click on it opens the review tab on the tag", async () => {
    const { tabs, review } = await opened();
    const button = await screen.findByRole("button", { name: 'Review the 5 files "hatsune_miku" is suggested on' });
    expect(button.textContent).toBe("5");
    fireEvent.click(button);
    expect(tabs.activeTab()?.kind).toBe("review");
    expect(review.kind.value).toBe("suggested");
    expect(review.chosen.value).toBe(",2,");
  });

  it("lists possible duplicates and merges one at once (ADR 0046 §9)", async () => {
    const { api } = await opened();
    await vi.waitFor(() => expect(line(/Possible duplicates/).textContent).toContain("1"));
    fireEvent.click(line(/Possible duplicates/));
    await screen.findByText("Names alike");
    const table = screen.getByRole("grid", { name: "Possible duplicates" });
    const group = within(table).getByRole("rowgroup", { name: "Names alike" });
    const pair = within(group).getByRole("row");
    expect(pair.getAttribute("aria-selected")).toBe("true");
    expect(within(table).getAllByRole("columnheader")[2]?.className).toContain("is-end");
    fireEvent.click(screen.getByRole("button", { name: 'Merge into "hatsune miku"' }));
    expect(screen.queryByRole("dialog")).toBeNull();
    await vi.waitFor(() => expect(api.mergeTags).toHaveBeenCalledWith(2, 1));
    await screen.findByText("No possible duplicates");
  });

  it("merges tags of two kinds only with a change of kind, Not the same first (ADR 0049 §8)", async () => {
    const { api } = await opened();
    await api.setTagKind(1, "character");
    await api.renameTag(2, "Hatsune Miku");
    await (await import("../tagmanager")).load();
    fireEvent.click(line(/Possible duplicates/));
    await screen.findByText("Same name, another kind");
    expect(screen.queryByRole("button", { name: 'Merge into "Hatsune Miku"' })).toBeNull();
    const answers = screen.getAllByRole("button", { name: /Not the same|Change the kind and merge/ });
    expect(answers.map((b) => b.textContent)).toEqual(["Not the same", "Change the kind and merge"]);
    fireEvent.click(screen.getByRole("button", { name: "Change the kind and merge" }));
    await vi.waitFor(() => expect(api.changeKindAndMerge).toHaveBeenCalledWith(2, 1));
  });

  it("forgets a pair answered Not the same", async () => {
    const { api } = await opened();
    fireEvent.click(line(/Possible duplicates/));
    fireEvent.click(await screen.findByRole("button", { name: "Not the same" }));
    await vi.waitFor(() => expect(api.notDuplicates).toHaveBeenCalledWith(1, 2));
    await screen.findByText("No possible duplicates");
    expect(line(/Possible duplicates/).className).toContain("muted");
  });

  it("says no names from sites wait, and opens New names from sites in the review tab when some do", async () => {
    const { fake, tabs, review } = await opened();
    fireEvent.click(line(/Names from sites/));
    await screen.findByText("No names from sites wait");
    fake.review.groups.set("unresolved", [
      reviewGroup("unresolved", "初音ミク", { name: "初音ミク", files: 64, site: "pixiv", siteName: "Pixiv" }),
    ]);
    await review.recount();
    fireEvent.click(line(/Names from sites/));
    expect(tabs.activeTab()?.kind).toBe("review");
    expect(review.kind.value).toBe("unresolved");
    expect(review.fromSites.value).toBe(true);
  });

  it("lists the ignored names, stops ignoring one without asking, and ignores one typed by hand", async () => {
    const { api, fake } = await opened();
    fake.review.ignored = [
      { key: "オリジナル", builtIn: false },
      { key: "highres", builtIn: true },
    ];
    const tm = await import("../tagmanager");
    await tm.load();
    fireEvent.click(line(/Ignored names/));
    const table = await screen.findByRole("table", { name: "Ignored names" });
    expect(
      within(table)
        .getAllByRole("columnheader")
        .map((h) => h.textContent),
    ).toEqual(["Name", "Ignored by", ""]);
    expect(within(table).queryByRole("row", { selected: true })).toBeNull();
    within(table).getByText("Built in");
    fireEvent.click(within(table).getByRole("button", { name: 'Stop ignoring "highres"' }));
    await vi.waitFor(() => expect(api.stopIgnoring).toHaveBeenCalledWith("highres"));
    expect(screen.queryByRole("dialog")).toBeNull();
    const field = screen.getByRole("textbox", { name: "Ignore a name" });
    type(field, "1girl");
    fireEvent.submit(field);
    await vi.waitFor(() => expect(api.notATag).toHaveBeenCalledWith(["1girl"]));
    await within(screen.getByRole("table")).findByText("1girl");
  });

  it("keeps the ignored names' header over the empty state", async () => {
    const { fake } = await opened();
    fake.review.ignored = [];
    await (await import("../tagmanager")).load();
    fireEvent.click(line(/Ignored names/));
    const table = await screen.findByRole("table", { name: "Ignored names" });
    within(table).getByText("No names are ignored");
    expect(within(table).getAllByRole("columnheader")).toHaveLength(3);
  });

  it("says there are no tags yet", async () => {
    await startedApp();
    const tabs = await import("../tabs");
    const { TagManager } = await import("./TagManager");
    tabs.openTags();
    render(<TagManager />);
    await screen.findByText("No tags yet");
  });
});
