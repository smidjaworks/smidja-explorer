// The sidebar's Descriptions row (boards 96 and 153) over a fake API: in In
// the pictures, not in To sort out or Library folders, once a picture is
// described or a description model is in use; no count; current while the
// tab is shown, a click opening the tab; the section by default right after
// To sort out, also in an order stored before it; the Tools menu lists it
// after Review; Ctrl+Shift+D opens the tab from the strip's keys.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { afterEach, describe, expect, it, vi } from "vitest";
import { commandFor } from "../keymap";
import { startedApp } from "../test/app";
import { modelOf, modelsStateOf } from "../test/fakeModels";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

afterEach(() => {
  vi.useRealTimers();
});

interface Setup {
  described: number;
  model?: boolean;
}

/** The sidebar over Pictures (4), a library folder, `described` pictures described, a description model in use when `model`. */
async function drawn({ described, model = false }: Setup) {
  const app = await startedApp(async (api) => {
    const { controlsOf, pathOf } = await import("../test/fakeApi");
    const fake = controlsOf(api);
    fake.libraryFolder(4);
    await api.addLibraryDir(pathOf(4));
    if (model) {
      const qwen = modelOf({ id: "qwen", name: "Qwen", roles: ["captioner:image"], state: "ready" });
      fake.models.state = modelsStateOf([{ ...qwen, active: ["captioner:image"] }]);
    }
    fake.descriptions.counts = { ...fake.descriptions.counts, images: 10, described };
  });
  await vi.waitFor(() => expect(app.boot.info.value).not.toBeNull());
  await (await import("../models")).load();
  const tabs = await import("../tabs");
  tabs.start(app.boot.info.value);
  const dv = await import("../descriptionsview");
  (await import("../descriptionstab")).listen(tabs.descriptionsShown);
  await vi.waitFor(() => expect(dv.counts.value?.described).toBe(described));
  const { Sidebar } = await import("./Sidebar");
  const { WindowStrip } = await import("./WindowStrip");
  render(
    <>
      <WindowStrip />
      <Sidebar />
    </>,
  );
  const library = within(await screen.findByRole("region", { name: "Library folders" }));
  return { ...app, tabs, dv, library };
}

/** The rows of a section's list, as their text; none while the section is not drawn. */
const rowsOf = (name: string): string[] => {
  const list = screen.queryByRole("list", { name });
  return list ? Array.from(list.querySelectorAll(".ap-reorder__press")).map((b) => b.textContent ?? "") : [];
};

/** The rows of In the pictures. */
const pictures = (): string[] => rowsOf("In the pictures");

/** The sections the sidebar draws, by their data-section, in order. */
const sections = (): string[] =>
  Array.from(document.querySelectorAll<HTMLElement>(".sidebar__section[data-section]")).map(
    (el) => el.dataset["section"] ?? "",
  );

describe("the sidebar's Descriptions row", () => {
  it("is not there while nothing is described and no description model is in use", async () => {
    await drawn({ described: 0 });
    expect(pictures()).toEqual([]);
    expect(sections()).not.toContain("pictures");
  });

  it("is in In the pictures, not To sort out or Library folders, with no count, and opens its tab, current while shown", async () => {
    const { library, tabs } = await drawn({ described: 1204 });
    await vi.waitFor(() => expect(pictures()).toEqual(["Descriptions"]));
    expect(rowsOf("To sort out")).not.toContain("Descriptions");
    expect(library.queryByRole("button", { name: /^Descriptions/ })).toBeNull();
    const button = screen.getByRole("button", { name: "Descriptions" });
    expect(button.getAttribute("aria-current")).toBeNull();
    fireEvent.click(button);
    await vi.waitFor(() => expect(tabs.descriptionsShown()).toBe(true));
    await vi.waitFor(() =>
      expect(screen.getByRole("button", { name: "Descriptions" }).getAttribute("aria-current")).toBe("page"),
    );
  });

  it("is there while a description model is in use and nothing is described yet", async () => {
    await drawn({ described: 0, model: true });
    await vi.waitFor(() => expect(pictures()).toEqual(["Descriptions"]));
  });

  it("puts In the pictures right after To sort out, To sort out holding only work", async () => {
    await drawn({ described: 3 });
    const review = await import("../review");
    review.counts.value = { ...review.counts.value, total: 5 };
    await vi.waitFor(() => expect(rowsOf("To sort out")).toEqual(["To review5"]));
    const order = sections();
    expect(order.indexOf("pictures")).toBe(order.indexOf("work") + 1);
  });
});

describe("an order of the sections stored before In the pictures", () => {
  it("takes it right after To sort out", async () => {
    const { arranged } = await import("../arranged");
    const { SECTIONS, withPictures } = await import("../sidebarorder");
    const stored = ["library", "tags", "pins", "work", "collections", "views", "medium", "sites", "batches", "pc"];
    expect(arranged(withPictures(stored), SECTIONS)).toEqual([
      "library",
      "tags",
      "pins",
      "work",
      "pictures",
      "collections",
      "views",
      "extensions", // board 223: new, after every section before it by default
      "medium",
      "sites",
      "batches",
      "pc",
    ]);
  });
});

describe("the Tools menu", () => {
  it("lists Descriptions right after Review", async () => {
    const { toolItems } = await import("./ToolsMenu");
    const labels = toolItems().flatMap((i) => (i === "-" ? [] : [i.label]));
    expect(labels.slice(0, 3)).toEqual(["Review", "Descriptions", "Tag manager"]);
  });
});

describe("Ctrl+Shift+D", () => {
  it("is the Descriptions tab's key, free of Ctrl+D's pin", () => {
    expect(commandFor("tabs", { key: "D", ctrlKey: true, shiftKey: true, altKey: false })).toBe("tab.descriptions");
    expect(commandFor("tabs", { key: "d", ctrlKey: true, shiftKey: false, altKey: false })).toBeUndefined();
    expect(commandFor("tabs", { key: "D", ctrlKey: false, shiftKey: true, altKey: false })).toBeUndefined();
  });

  it("opens the Descriptions tab from any tab", async () => {
    const { tabs } = await drawn({ described: 2 });
    fireEvent.keyDown(window, { key: "D", ctrlKey: true, shiftKey: true });
    await vi.waitFor(() => expect(tabs.descriptionsShown()).toBe(true));
  });
});
