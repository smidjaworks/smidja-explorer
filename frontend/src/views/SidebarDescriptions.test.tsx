// The sidebar's Descriptions row (boards 96 and 153) over a fake API: in To
// sort out right after To review, not in Library folders, once a picture is
// described or a description model is in use; no count; current while the
// tab is shown, a click opening the tab; the Tools menu lists it after
// Review; Ctrl+Shift+D opens the tab from the strip's keys.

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
  dv.listen(tabs.descriptionsShown);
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

/** The rows of To sort out, as their text; none while the section is not drawn. */
const work = (): string[] => {
  const list = screen.queryByRole("list", { name: "To sort out" });
  return list ? Array.from(list.querySelectorAll(".ap-reorder__press")).map((b) => b.textContent ?? "") : [];
};

const row = (): HTMLElement | null =>
  screen.queryByRole("list", { name: "To sort out" })?.querySelector<HTMLElement>(".ap-reorder__press") ?? null;

describe("the sidebar's Descriptions row", () => {
  it("is not there while nothing is described and no description model is in use", async () => {
    await drawn({ described: 0 });
    expect(work()).not.toContain("Descriptions");
  });

  it("is in To sort out, not Library folders, with no count, and opens its tab, current while shown", async () => {
    const { library, tabs } = await drawn({ described: 1204 });
    await vi.waitFor(() => expect(work()).toContain("Descriptions"));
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
    await vi.waitFor(() => expect(work()).toEqual(["Descriptions"]));
    expect(row()?.textContent).toBe("Descriptions");
  });

  it("comes right after To review", async () => {
    await drawn({ described: 3 });
    const review = await import("../review");
    review.counts.value = { ...review.counts.value, total: 5 };
    await vi.waitFor(() => expect(work().slice(0, 2)).toEqual(["To review5", "Descriptions"]));
  });
});

describe("an order of To sort out stored before Descriptions", () => {
  it("takes it right after To review", async () => {
    const { arranged } = await import("../arranged");
    const { WORK_ROWS } = await import("./SidebarWork");
    expect(arranged(["dupes", "review", "missing", "lookalikes", "sequences"], WORK_ROWS)).toEqual([
      "dupes",
      "review",
      "descriptions",
      "missing",
      "lookalikes",
      "sequences",
      "faces",
    ]);
  });
});

describe("the Tools menu", () => {
  it("lists Descriptions right after Review", async () => {
    const { toolItems } = await import("./ToolsMenu");
    const labels = toolItems().flatMap((i) => (i === "-" ? [] : [i.label]));
    expect(labels.slice(0, 3)).toEqual(["Review", "Descriptions", "Tags"]);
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
