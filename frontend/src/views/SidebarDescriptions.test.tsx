// The sidebar's Descriptions row (board 96, D2) over a fake API: under the
// library folders once a picture is described or a description model is in
// use, with the count of those described, current while the tab is shown,
// a click opening the tab; counted again after descriptions are written;
// Ctrl+Shift+D opens the tab from the strip's keys.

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

const row = (library: ReturnType<typeof within>): HTMLElement | null =>
  library.queryByRole("button", { name: /^Descriptions/ });

describe("the sidebar's Descriptions row", () => {
  it("is not there while nothing is described and no description model is in use", async () => {
    const { library } = await drawn({ described: 0 });
    expect(row(library)).toBeNull();
  });

  it("ends Library folders with the count of described pictures, and opens its tab, current while shown", async () => {
    const { library, tabs } = await drawn({ described: 1204 });
    const button = row(library);
    expect(button?.textContent).toBe("Descriptions1,204");
    expect(button?.getAttribute("aria-current")).toBeNull();
    fireEvent.click(button ?? document.body);
    await vi.waitFor(() => expect(tabs.descriptionsShown()).toBe(true));
    await vi.waitFor(() => expect(row(library)?.getAttribute("aria-current")).toBe("page"));
  });

  it("is there without a count while a description model is in use and nothing is described yet", async () => {
    const { library } = await drawn({ described: 0, model: true });
    expect(row(library)?.textContent).toBe("Descriptions");
  });

  it("counts again a little after descriptions are written while the tab is not shown", async () => {
    const { library, fake, dv } = await drawn({ described: 0, model: true });
    vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
    fake.descriptions.counts = { ...fake.descriptions.counts, described: 3 };
    fake.descriptionsChanged([1]);
    fake.descriptionsChanged([2]);
    expect(dv.counts.value?.described).toBe(0);
    await vi.advanceTimersByTimeAsync(dv.COUNT_EVERY_MS);
    vi.useRealTimers();
    await vi.waitFor(() => expect(row(library)?.textContent).toBe("Descriptions3"));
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
