// The Descriptions tab as it is drawn (boards 96 and 239), over a fake API:
// Cards the first time and Lines by the switch or Ctrl 1, what is picked
// kept through both; the cards' states; Enter, a double click and F2 into
// Reading, which has the whole text, its menu, its tags and its actions,
// walks with the arrows and gives the list back; the filters in one menu;
// Meaning greyed without the text model; and the tab's other states.

import { act, fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { DescriptionDTO, DescriptionRow } from "../api";
import { startedApp } from "../test/app";
import { dupRow } from "../test/fakeDuplicates";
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
async function opened(
  setUp?: (
    fake: Awaited<ReturnType<typeof startedApp>>["fake"],
    api: Awaited<ReturnType<typeof startedApp>>["api"],
  ) => void,
  noModel = false,
) {
  const app = await startedApp(async (api) => {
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
    setUp?.(fake, vi.mocked(api));
  });
  await (await import("../models")).load();
  const tabs = await import("../tabs");
  tabs.start(app.boot.info.value);
  await import("../descriptionstab");
  const { Descriptions } = await import("./Descriptions");
  const { LeaveUnsaved } = await import("./LeaveUnsaved");
  const { DescribeAsk } = await import("./DescribeAsk");
  render(
    <>
      <Descriptions />
      <DescribeAsk />
      <LeaveUnsaved />
    </>,
  );
  tabs.openDescriptions();
  await screen.findByRole("heading", { name: /Descriptions/, level: 1 });
  await vi.waitFor(() => expect(document.activeElement).not.toBe(document.body)); // the tab has the keys
  const dv = await import("../descriptionsview");
  const rd = await import("../descriptionsreading");
  const look = await import("../descriptionslook");
  return { ...app, tabs, dv, rd, look };
}

type Opened = Awaited<ReturnType<typeof opened>>;

/** A key of the window, as the tab hears it. */
const press = (key: string, held: KeyboardEventInit = {}): boolean =>
  fireEvent.keyDown(document.body, { key, ...held });

/** The tab in Reading at the first picture, once its text is there. */
async function reading(setUp?: Parameters<typeof opened>[0]) {
  const app: Opened = await opened(setUp);
  await screen.findByRole("option", { name: "img1.png" });
  press("Enter");
  const region = await screen.findByRole("region", { name: "Reading a description" });
  await vi.waitFor(() => expect(region.textContent).toContain(KNIGHT));
  return { ...app, region, inside: within(region) };
}

describe("the list", () => {
  it("opens in Cards, the text with the words searched marked, and turns to Lines with what is picked kept", async () => {
    const { dv, look } = await opened();
    const card = await screen.findByRole("option", { name: "img1.png" });
    expect(within(card).getByText("torn").tagName).toBe("MARK");
    expect(card.textContent).toContain("Armor · ");
    expect(card.getAttribute("aria-selected")).toBe("true"); // the first is chosen
    act(() => dv.flip(1));
    press("1", { ctrlKey: true });
    expect(look.view.value).toBe("lines");
    const list = await screen.findByRole("grid", { name: "Descriptions" });
    expect(within(list).getByText("img2.png")).toBeTruthy();
    expect(within(list).queryByText("Model")).toBeNull(); // one model: no column of it
    expect(dv.pickedFiles()).toEqual([1, 2]);
    fireEvent.click(screen.getByRole("radio", { name: "Cards" }));
    expect(await screen.findByRole("listbox", { name: "Descriptions" })).toBeTruthy();
    expect(dv.pickedFiles()).toEqual([1, 2]);
  });

  it("picks cards as Browse does: Ctrl and Shift with a click and with the arrows, Ctrl A", async () => {
    const { dv } = await opened();
    const card = async (name: string): Promise<Element> =>
      (await screen.findByRole("option", { name })).firstElementChild ?? document.body;
    fireEvent.click(await card("img2.png"));
    expect(dv.pickedFiles()).toEqual([2]);
    fireEvent.click(await card("img3.png"), { ctrlKey: true });
    expect(dv.pickedFiles()).toEqual([2, 3]);
    fireEvent.click(await card("img1.png"), { shiftKey: true });
    expect(dv.pickedFiles()).toEqual([1, 2]);
    const grid = screen.getByRole("listbox", { name: "Descriptions" });
    fireEvent.keyDown(grid, { key: "Home" });
    fireEvent.keyDown(grid, { key: "ArrowRight", shiftKey: true });
    expect(dv.pickedFiles()).toEqual([1, 2]);
    fireEvent.keyDown(grid, { key: "a", ctrlKey: true });
    await vi.waitFor(() => expect(dv.picked.value.size).toBe(3));
    press("Escape");
    expect(dv.picked.value.size).toBe(0);
  });

  it("has a button on a card without a description, and why it has none", async () => {
    const { api, dv } = await opened((fake) => {
      fake.descriptions.rows = [
        rowOf(5, "", { state: "none", model: "", madeMs: 0 }),
        rowOf(6, "", { state: "failed", model: "", madeMs: 0, reason: "refused" }),
      ];
    });
    await act(() => dv.setShow("none"));
    const none = await screen.findByRole("option", { name: "img5.png" });
    expect(within(none).getByText("Not described yet")).toBeTruthy();
    fireEvent.click(within(none).getByRole("button", { name: "Describe" }));
    await vi.waitFor(() => expect(api.describeNow).toHaveBeenCalledWith([5], false));
    await act(() => dv.setShow("failed"));
    const failed = await screen.findByRole("option", { name: "img6.png" });
    expect(within(failed).getByText("Could not be described")).toBeTruthy();
    expect(within(failed).getByTitle("the model server refused the image")).toBeTruthy();
    expect(within(failed).getByRole("button", { name: "Try again" })).toBeTruthy();
  });

  it("says who wrote a card only when it is you or an earlier model", async () => {
    await opened((fake) => {
      fake.descriptions.rows = [
        rowOf(1, KNIGHT),
        rowOf(2, SHIP, { edited: true }),
        rowOf(3, "A rider.", { current: false, model: "florence" }),
      ];
    });
    const text = async (name: string): Promise<string> => (await screen.findByRole("option", { name })).textContent;
    expect(await text("img1.png")).not.toContain("qwen");
    expect(await text("img2.png")).toContain("Armor · Edited by you · ");
    expect(await text("img3.png")).toContain("Earlier: ");
  });

  it("filters by one menu, each filter that is on a chip that takes it off", async () => {
    const { dv } = await opened();
    await screen.findByRole("option", { name: "img1.png" });
    fireEvent.click(screen.getByRole("button", { name: "Filter" }));
    const menu = await screen.findByRole("menu", { name: "Filter" });
    fireEvent.click(within(menu).getByRole("menuitem", { name: /Described/ }));
    fireEvent.click(await screen.findByRole("menuitemradio", { name: /The last 7 days/ }));
    expect(dv.query.value.when).toBe("week");
    fireEvent.click(await screen.findByRole("button", { name: "Take The last 7 days off" }));
    expect(dv.query.value.when).toBe("any");
  });

  it("takes Enter on a button as the button's, and Ctrl F into the search", async () => {
    const { rd } = await opened();
    await screen.findByRole("option", { name: "img1.png" });
    fireEvent.keyDown(screen.getByRole("button", { name: "Filter" }), { key: "Enter" });
    expect(rd.reading.value).toBe(false);
    press("f", { ctrlKey: true });
    await vi.waitFor(() =>
      expect(document.activeElement).toBe(screen.getByRole("textbox", { name: "Search the descriptions" })),
    );
  });
});

describe("Reading", () => {
  it("opens with Enter at the chosen picture: its place, its whole text marked, its actions", async () => {
    const { inside } = await reading();
    expect(inside.getByText("1 of 3")).toBeTruthy();
    expect(inside.getByText("torn").tagName).toBe("MARK");
    expect(inside.getByRole("button", { name: "Edit" })).toBeTruthy();
    expect(inside.getByRole("button", { name: "Describe again" })).toBeTruthy();
    expect(inside.getByRole("group", { name: "The descriptions found" })).toBeTruthy();
    expect(screen.queryByRole("textbox", { name: "Search the descriptions" })).toBeNull();
  });

  it("walks with the arrows, and Escape gives the list back with the last one read chosen", async () => {
    const { dv, inside, region } = await reading();
    press("ArrowRight");
    await vi.waitFor(() => expect(region.textContent).toContain(SHIP));
    expect(inside.getByText("2 of 3")).toBeTruthy();
    press("Escape");
    const card = await screen.findByRole("option", { name: "img2.png" });
    expect(card.getAttribute("aria-selected")).toBe("true");
    expect(dv.cursor.value).toBe(1);
  });

  it("gives the list back without the focus in the search, though Ctrl F was pressed before", async () => {
    await opened();
    await screen.findByRole("option", { name: "img1.png" });
    press("f", { ctrlKey: true });
    const search = (): HTMLElement => screen.getByRole("textbox", { name: "Search the descriptions" });
    await vi.waitFor(() => expect(document.activeElement).toBe(search()));
    press("Enter");
    await screen.findByRole("region", { name: "Reading a description" });
    press("Escape");
    await screen.findByRole("option", { name: "img1.png" });
    await act(() => new Promise((done) => setTimeout(done, 0))); // the effects of the list drawn again
    expect(document.activeElement).not.toBe(search());
  });

  it("gives the list back with the focus in the search with Ctrl F", async () => {
    await reading();
    press("f", { ctrlKey: true });
    await vi.waitFor(() =>
      expect(document.activeElement).toBe(screen.getByRole("textbox", { name: "Search the descriptions" })),
    );
  });

  it("goes back to the view it was opened from, by its button or the mouse's", async () => {
    const { rd } = await opened();
    await screen.findByRole("option", { name: "img1.png" });
    press("1", { ctrlKey: true });
    fireEvent.dblClick(await screen.findByText("img2.png"));
    fireEvent.click(await screen.findByRole("button", { name: "Back to the lines" }));
    expect(await screen.findByRole("grid", { name: "Descriptions" })).toBeTruthy();
    press("Enter");
    await screen.findByRole("region", { name: "Reading a description" });
    act(() => void window.dispatchEvent(new MouseEvent("mouseup", { button: 3, cancelable: true })));
    expect(rd.reading.value).toBe(false);
  });

  it("opens the viewer with Enter, and comes back at the picture the viewer ended on", async () => {
    const { dv, rd } = await reading();
    const v = await import("../viewer");
    press("Enter");
    expect(v.looking()).toBe(true);
    expect(v.ids()).toEqual([1, 2, 3]);
    act(() => v.step(1));
    act(() => v.run("back"));
    expect(rd.reading.value).toBe(true);
    expect(dv.chosenRow()?.file).toBe(2);
  });

  it("puts your words in place of the model's, kept under Earlier", async () => {
    const { api, inside } = await reading();
    press("F2");
    const field = await inside.findByRole("textbox", { name: "Description" });
    fireEvent.input(field, { target: { value: "My study for the cover." } });
    fireEvent.click(inside.getByRole("button", { name: "Save" }));
    await vi.waitFor(() => expect(api.editDescription).toHaveBeenCalledWith(1, "My study for the cover."));
    expect(await inside.findByText("My study for the cover.")).toBeTruthy();
    expect(inside.getByText(/^Edited by you · /)).toBeTruthy();
    expect(inside.getByRole("button", { name: /Earlier/ })).toBeTruthy();
  });

  it("saves and goes on with Ctrl Enter in the field, and asks before Escape loses a text", async () => {
    const { api, inside } = await reading();
    press("F2");
    const field = await inside.findByRole("textbox", { name: "Description" });
    fireEvent.input(field, { target: { value: "Mine." } });
    fireEvent.keyDown(field, { key: "Enter", ctrlKey: true });
    await vi.waitFor(() => expect(api.editDescription).toHaveBeenCalledWith(1, "Mine."));
    await vi.waitFor(() => expect(inside.getByRole("textbox", { name: "Description" })).toHaveProperty("value", SHIP));
    const next = inside.getByRole("textbox", { name: "Description" });
    fireEvent.input(next, { target: { value: "Half" } });
    fireEvent.keyDown(next, { key: "Escape" });
    const question = await screen.findByRole("dialog", { name: "Save what you wrote?" });
    fireEvent.click(within(question).getByRole("button", { name: "Don't save" }));
    await vi.waitFor(() => expect(inside.queryByRole("textbox", { name: "Description" })).toBeNull());
    expect(api.editDescription).toHaveBeenCalledTimes(1);
  });

  it("shows the tags the description suggests, its words marked, and confirms one on a click (board 111)", async () => {
    const at = KNIGHT.indexOf("torn banner");
    const { api, inside } = await reading((fake) => {
      fake.descriptions.suggestedTags.set(1, {
        tags: [
          { tag: 1, name: "torn banner", type: "general", score: 0.8, by: "both" },
          { tag: 2, name: "knight", type: "subject", score: 0.5, by: "reads_like" },
        ],
        marks: [{ start: at, end: at + "torn banner".length }],
      });
    });
    await inside.findByText("Tags it suggests");
    expect(inside.getByText("torn banner", { selector: "mark" })).toBeTruthy();
    fireEvent.click(inside.getByRole("button", { name: 'Confirm "knight"' }));
    await vi.waitFor(() => expect(api.confirmTag).toHaveBeenCalledWith([1], 2));
  });

  it("asks before describing again over your words, then through the ask's question", async () => {
    const { inside } = await reading((fake) => {
      fake.descriptions.rows[0] = rowOf(1, KNIGHT, { edited: true });
      fake.descriptions.plan = { pictures: 1, described: 1, seconds: 20, name: "" };
    });
    fireEvent.click(inside.getByRole("button", { name: "Describe again" }));
    const question = await screen.findByRole("dialog", { name: "Describe again over your words?" });
    fireEvent.click(within(question).getByRole("button", { name: "Describe again" }));
    expect(await screen.findByRole("dialog", { name: "Describe 1 picture?" })).toBeTruthy();
  });
});

describe("the tab", () => {
  it("greys Meaning without the text model, saying why", async () => {
    await opened();
    const meaning = screen.getByRole("radio", { name: "Meaning" });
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

describe("the groups at the left (board 241)", () => {
  /** A group of the knight and the ship, named by the knight's description. */
  const banners = (fake: Awaited<ReturnType<typeof startedApp>>["fake"]): void => {
    const show = dupRow(1, "img1.png");
    fake.descriptions.groups = [
      {
        group: {
          id: 1,
          size: 2,
          show,
          others: [dupRow(2, "img2.png")],
          alike: 0.86,
          model: "t",
          modelName: "t",
          tau: 0.8,
          text: KNIGHT,
        },
        files: [1, 2],
      },
    ];
  };

  it("lists All descriptions and the groups; a group chosen keeps its pictures, and its chip takes it off", async () => {
    const { dv } = await opened(banners);
    const side = await screen.findByRole("listbox", { name: "The groups of descriptions" });
    const all = within(side).getByRole("option", { name: "All descriptions" });
    expect(all.getAttribute("aria-selected")).toBe("true");
    fireEvent.click(within(side).getByRole("option", { name: `List the group of “${KNIGHT}”` }));
    await vi.waitFor(() => expect(dv.total.value).toBe(2));
    expect(dv.query.value.group).toBe(1);
    const chip = await screen.findByRole("button", { name: `Take In the group: ${KNIGHT} off` });
    fireEvent.click(chip);
    await vi.waitFor(() => expect(dv.total.value).toBe(3));
    expect(all.getAttribute("aria-selected")).toBe("true");
  });

  it("says the groups could not be loaded, and Try again reads them", async () => {
    await opened((fake, api) => {
      banners(fake);
      api.descriptionGroups.mockRejectedValueOnce(new Error("the disk is full"));
    });
    const said = await screen.findByText(/The groups of descriptions could not be loaded/);
    const banner = said.closest<HTMLElement>(".ap-banner") ?? document.body;
    fireEvent.click(within(banner).getByRole("button", { name: "Try again" }));
    expect(await screen.findByRole("listbox", { name: "The groups of descriptions" })).toBeTruthy();
    expect(screen.queryByText(/The groups of descriptions could not be loaded/)).toBeNull();
  });

  it("says the groups need the text model", async () => {
    await opened((fake) => (fake.descriptions.groups = null));
    expect(await screen.findByText(/Groups need the text model/)).toBeTruthy();
  });
});
