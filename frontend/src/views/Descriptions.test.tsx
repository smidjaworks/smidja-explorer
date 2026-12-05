// The Descriptions tab as it is drawn (board 96), over a fake API: the
// heading's count, the list with the chosen row's whole description at
// the side, Edit putting your words in place, Describe again over your
// words asking first, Meaning greyed without the text model, picking
// several rows, and the tab's states.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { DescriptionDTO, DescriptionRow } from "../api";
import { startedApp } from "../test/app";
import { noDescription } from "../test/fakeDescribe";
import { modelOf, modelsStateOf } from "../test/fakeModels";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

const MADE = Date.UTC(2026, 11, 3, 21, 40);

/** A described picture's row. */
const rowOf = (file: number, text: string, part: Partial<DescriptionRow> = {}): DescriptionRow => ({
  file,
  name: `img${file}.png`,
  dirPath: "D:\\Refs\\Armor",
  text,
  cutStart: false,
  cutEnd: false,
  marks: [],
  model: "qwen",
  current: true,
  edited: false,
  madeMs: MADE,
  state: "described",
  reason: "",
  score: 0,
  ...part,
});

/** A file's whole description. */
const describedAs = (text: string): DescriptionDTO => ({
  ...noDescription(),
  text,
  model: "qwen",
  prompt: 3,
  madeMs: MADE,
  current: true,
  state: "done",
});

const KNIGHT = "A knight in red armour on a hill, a torn banner behind him.";
const SHIP = "A ship's mast with a torn banner in a storm.";

/** The tab open over three described pictures, a description model in use unless `noModel`. */
async function opened(setUp?: (fake: Awaited<ReturnType<typeof startedApp>>["fake"]) => void, noModel = false) {
  const app = await startedApp(async () => {
    const fake = (await import("../test/fakeApi")).controlsOf(await import("../api"));
    fake.libraryFolder(4);
    if (!noModel) {
      const qwen = modelOf({ id: "qwen", name: "Qwen", roles: ["captioner:image"], state: "ready" });
      fake.models.state = modelsStateOf([{ ...qwen, active: ["captioner:image"] }]);
    }
    const d = fake.descriptions;
    d.rows = [
      rowOf(1, KNIGHT, { marks: [{ start: KNIGHT.indexOf("torn"), end: KNIGHT.indexOf("torn") + 4 }] }),
      rowOf(2, SHIP),
      rowOf(3, "A rider at dusk."),
    ];
    d.counts = { ...d.counts, images: 10, described: 3, none: 7, models: [{ model: "qwen", count: 3, current: true }] };
    d.descriptions.set(1, describedAs(KNIGHT));
    d.descriptions.set(2, describedAs(SHIP));
    setUp?.(fake);
  });
  await (await import("../models")).load();
  const tabs = await import("../tabs");
  tabs.start(app.boot.info.value);
  const { Descriptions } = await import("./Descriptions");
  const { DescribeAsk } = await import("./DescribeAsk");
  render(
    <>
      <Descriptions />
      <DescribeAsk />
    </>,
  );
  tabs.openDescriptions();
  await screen.findByRole("heading", { name: /Descriptions/, level: 1 });
  return { ...app, tabs, dv: await import("../descriptionsview") };
}

describe("Descriptions", () => {
  it("lists the descriptions, the chosen one whole at the side with Open, Edit and Describe again", async () => {
    await opened();
    const list = await screen.findByRole("grid", { name: "Descriptions" }).catch(() => screen.findByRole("table"));
    expect(within(list).getByText("img1.png")).toBeTruthy();
    const side = await screen.findByRole("complementary", { name: "The chosen description" });
    await vi.waitFor(() => expect(side.textContent).toContain(KNIGHT));
    expect(within(side).getByText("torn").tagName).toBe("MARK"); // the word searched, marked
    expect(within(side).getByRole("button", { name: "Open" })).toBeTruthy();
    expect(within(side).getByRole("button", { name: "Edit" })).toBeTruthy();
    expect(within(side).getByRole("button", { name: "Describe again" })).toBeTruthy();
    expect(screen.getByText("3 descriptions")).toBeTruthy();
  });

  it("opens the chosen picture over the tab, and closing the viewer is back on the tab (board 57)", async () => {
    const { tabs, dv } = await opened();
    const v = await import("../viewer");
    const side = await screen.findByRole("complementary", { name: "The chosen description" });
    await vi.waitFor(() => expect(side.textContent).toContain(KNIGHT));
    const open = tabs.tabs.value.length;
    fireEvent.click(within(side).getByRole("button", { name: "Open" }));
    expect(v.looking()).toBe(true);
    expect(v.list.value.from).toBe("descriptions");
    expect(v.ids()).toEqual([1, 2, 3]);
    v.step(1);
    v.run("back"); // Escape
    expect(tabs.descriptionsShown()).toBe(true); // not a tab of the file's folder
    expect(tabs.tabs.value).toHaveLength(open);
    expect(dv.chosenRow()?.file).toBe(2);
  });

  it("shows the tags the chosen description suggests, its words marked, and confirms one on a click (board 111)", async () => {
    const at = KNIGHT.indexOf("torn banner");
    const { api } = await opened(async (fake) => {
      fake.descriptions.suggestedTags.set(1, {
        tags: [
          { tag: 1, name: "torn banner", type: "general", score: 0.8, by: "both" },
          { tag: 2, name: "knight", type: "subject", score: 0.5, by: "reads_like" },
        ],
        marks: [{ start: at, end: at + "torn banner".length }],
      });
    });
    const side = await screen.findByRole("complementary", { name: "The chosen description" });
    await within(side).findByText("Tags it suggests");
    expect(within(side).getByText("torn banner", { selector: "mark" })).toBeTruthy();
    fireEvent.click(within(side).getByRole("button", { name: 'Confirm "knight"' }));
    await vi.waitFor(() => expect(api.confirmTag).toHaveBeenCalledWith([1], 2));
  });

  it("greys Meaning without the text model, saying why", async () => {
    await opened();
    const meaning = screen.getByRole("button", { name: "Meaning" });
    expect(meaning.hasAttribute("disabled")).toBe(true);
    expect(meaning.getAttribute("title")).toBe("Needs the text model");
  });

  it("says search by meaning needs the text model, and its Download asks in Settings › Models (board 96)", async () => {
    const { tabs } = await opened((fake) => {
      const text = modelOf({
        id: "emb",
        name: "Qwen3 Embedding",
        roles: ["embedder:text"],
        default: true,
        served: true,
      });
      fake.models.state = { ...fake.models.state, models: [...fake.models.state.models, text] };
    });
    const top = within(
      screen.getByRole("heading", { name: /Descriptions/, level: 1 }).closest("section") ?? document.body,
    );
    expect(top.getByText("Search by meaning through descriptions needs the text model.")).toBeTruthy();
    fireEvent.click(top.getByRole("button", { name: "Accept and download" }));
    expect(tabs.activeTab()?.kind).toBe("settings");
    expect((await import("../licenceask")).asking.value?.ids).toContain("emb");
  });

  it("says nothing of the text model once it is active", async () => {
    await opened((fake) => {
      const text = modelOf({ id: "emb", roles: ["embedder:text"], state: "ready", active: ["embedder:text"] });
      fake.models.state = { ...fake.models.state, models: [...fake.models.state.models, text] };
    });
    expect(screen.queryByText("Search by meaning through descriptions needs the text model.")).toBeNull();
  });

  it("puts your words in place of the model's; Describe again over them asks first", async () => {
    const { api } = await opened();
    const side = await screen.findByRole("complementary", { name: "The chosen description" });
    await vi.waitFor(() => expect(side.textContent).toContain(KNIGHT));
    fireEvent.click(within(side).getByRole("button", { name: "Edit" }));
    const field = within(side).getByRole("textbox");
    fireEvent.input(field, { target: { value: "My study for the cover." } });
    fireEvent.click(within(side).getByRole("button", { name: "Save" }));
    await vi.waitFor(() => expect(api.editDescription).toHaveBeenCalledWith(1, "My study for the cover."));
    expect(await within(side).findByText("My study for the cover.")).toBeTruthy();
    expect(within(side).getByText(/^Edited by you · /)).toBeTruthy();
  });

  it("asks before describing again over your words, then through the ask's question", async () => {
    await opened((fake) => {
      fake.descriptions.rows[0] = rowOf(1, KNIGHT, { edited: true });
      fake.descriptions.plan = { pictures: 1, described: 1, seconds: 20, name: "" };
    });
    const side = await screen.findByRole("complementary", { name: "The chosen description" });
    await within(side).findByText(KNIGHT);
    fireEvent.click(within(side).getByRole("button", { name: "Describe again" }));
    const question = await screen.findByRole("dialog", { name: "Describe again over your words?" });
    fireEvent.click(within(question).getByRole("button", { name: "Describe again" }));
    expect(await screen.findByRole("dialog", { name: "Describe 1 picture?" })).toBeTruthy();
  });

  it("offers Open as a tab, Describe again and Copy for several rows picked", async () => {
    const { dv } = await opened();
    await vi.waitFor(() => expect(dv.rows.value.size).toBe(3));
    dv.flip(1);
    const bar = await screen.findByRole("toolbar", { name: "The descriptions selected" });
    expect(within(bar).getByText("2 of 3 selected")).toBeTruthy();
    expect(within(bar).getByRole("button", { name: "Open as a tab" })).toBeTruthy();
    expect(within(bar).getByRole("button", { name: "Copy the descriptions" })).toBeTruthy();
  });

  it("says a search matched nothing, with the button that clears it", async () => {
    const { dv } = await opened();
    await dv.setText("dragon");
    expect(await screen.findByText('No description has "dragon"')).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Clear the search" }));
    await vi.waitFor(() => expect(dv.query.value.text).toBe(""));
  });

  it("needs the description model when none is in use and nothing is described", async () => {
    await opened((fake) => {
      fake.descriptions.rows = [];
      fake.descriptions.counts = { ...fake.descriptions.counts, described: 0 };
    }, true);
    expect(await screen.findByText("Descriptions need the description model")).toBeTruthy();
  });

  it("says nothing is described yet", async () => {
    await opened((fake) => {
      fake.descriptions.rows = [];
      fake.descriptions.counts = { ...fake.descriptions.counts, described: 0 };
    });
    expect(await screen.findByText("Nothing is described yet")).toBeTruthy();
  });
});
