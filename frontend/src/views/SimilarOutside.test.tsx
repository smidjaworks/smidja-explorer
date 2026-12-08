// Find similar with an image from outside the library, as drawn (board 72):
// the tab named after a pasted image, its picture and size in the header,
// "Not in the library" in the scope line, Save, the state without the
// model, and the button after the search field with its popover.

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { rejection } from "../test/fakeApi";
import { startedApp } from "../test/app";
import { dupRow } from "../test/fakeDuplicates";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

/** The app with the tabs and the find similar tab drawn, and the search with an image listening. */
async function started() {
  const app = await startedApp();
  app.fake.outside.found = () => ({ files: [dupRow(901, "near.png")], similarity: [0.93], inScope: 10, read: 10 });
  await vi.waitFor(() => expect(app.boot.info.value).not.toBeNull());
  const tabs = await import("../tabs");
  tabs.start(app.boot.info.value);
  const outside = await import("../outside");
  outside.listen();
  await vi.waitFor(() => expect(outside.blocked.value).toBe(""));
  const { WindowStrip } = await import("./WindowStrip");
  const { Similar } = await import("./Similar");
  render(
    <>
      <WindowStrip />
      <Similar />
    </>,
  );
  return { ...app, tabs, outside };
}

/** The names of the files the active tab found. */
async function foundNames(tabs: typeof import("../tabs")): Promise<string[]> {
  const similar = await import("../similar");
  return similar.searchOf(tabs.activeTab()?.id ?? 0)?.found?.files.map((f) => f.name) ?? [];
}

describe("a pasted image's tab", () => {
  it("shows the picture, its size, that it is not in the library, and Save", async () => {
    const app = await started();
    app.fake.outside.clipboard = {};
    await app.outside.paste();
    expect(await screen.findByRole("tab", { name: /Similar to a pasted image/ })).toBeTruthy();
    expect(await screen.findByText(/1,280 × 720, pasted at/)).toBeTruthy();
    expect(document.querySelector(".similar__asked img")?.getAttribute("src")).toBe("/outside/1/0");
    expect(screen.getByText("Not in the library")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Save it to a folder…" }));
    await vi.waitFor(() => expect(app.api.saveOutside).toHaveBeenCalled());
  });

  it("becomes the saved file's Find similar once saved, with the same results", async () => {
    const app = await started();
    app.fake.outside.clipboard = {};
    await app.outside.paste();
    await vi.waitFor(async () => expect(await foundNames(app.tabs)).toEqual(["near.png"]));
    app.fake.outside.saved = {
      path: "D:\\Inbox\\file_555.png",
      name: "file_555.png",
      folder: "D:\\Inbox",
      dir: 4,
      file: 555,
    };
    fireEvent.click(screen.getByRole("button", { name: "Save it to a folder…" }));
    expect(await screen.findByRole("tab", { name: /Similar to file_555\.png/ })).toBeTruthy();
    await vi.waitFor(() =>
      expect(document.querySelector(".similar__asked img")?.getAttribute("src")).toBe("/file/555"),
    );
    expect(screen.getByText(/The file itself is left out/)).toBeTruthy();
    expect(screen.queryByText("Not in the library")).toBeNull();
    expect(screen.queryByRole("button", { name: "Save it to a folder…" })).toBeNull();
    expect(await foundNames(app.tabs)).toEqual(["near.png"]);
    expect(app.api.findSimilarOutside).toHaveBeenCalledTimes(1);
  });

  it("keeps the picture held when the saved file has no row, and leaves the file out of a new look", async () => {
    const app = await started();
    app.fake.outside.clipboard = {};
    await app.outside.paste();
    await vi.waitFor(async () => expect(await foundNames(app.tabs)).toEqual(["near.png"]));
    app.fake.outside.saved = { path: "E:\\out\\shot.png", name: "shot.png", folder: "E:\\out", dir: 0, file: 0 };
    fireEvent.click(screen.getByRole("button", { name: "Save it to a folder…" }));
    expect(await screen.findByRole("tab", { name: /Similar to shot\.png/ })).toBeTruthy();
    expect(document.querySelector(".similar__asked img")?.getAttribute("src")).toBe("/outside/1/0");
    const similar = await import("../similar");
    const tab = app.tabs.activeTab()?.id ?? 0;
    await similar.savedAs(1, { file: 901, name: "near.png" });
    await similar.look(tab);
    expect(similar.searchOf(tab)?.found?.files).toEqual([]);
  });

  it("says when the image could not be read", async () => {
    const app = await started();
    app.fake.outside.clipboard = {};
    app.fake.outside.readFails = rejection("invalid", "cannot_read");
    await app.outside.paste();
    expect(await screen.findByText(/This image could not be read/)).toBeTruthy();
  });
});

describe("the button after the search field", () => {
  it("opens the popover with the drop area and Choose a file", async () => {
    const app = await started();
    const { ImageSearchButton } = await import("./ImageSearch");
    render(<ImageSearchButton />);
    const button = screen.getByRole("button", { name: "Search with an image" });
    expect(button.getAttribute("title")).toBe("Search with an image: drop one here or paste it (Ctrl V)");
    expect(button.parentElement?.getAttribute("data-drop-similar")).toBe("1");
    fireEvent.click(button);
    expect(await screen.findByText("Drop an image here, or paste one")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Choose a file…" }));
    await vi.waitFor(() => expect(app.api.chooseImage).toHaveBeenCalled());
  });

  it("is disabled with the reason without the model", async () => {
    const app = await started();
    app.fake.outside.blocked = "no_embedder";
    await app.outside.loadBlocked();
    const { ImageSearchButton } = await import("./ImageSearch");
    render(<ImageSearchButton />);
    const button = screen.getByRole("button", { name: "Search with an image" });
    expect(button.getAttribute("aria-disabled")).toBe("true");
    expect(button.getAttribute("title")).toMatch(/needs the image similarity model/);
  });
});

describe("the search field", () => {
  it("takes a drop to search with and still takes what is typed", async () => {
    const app = await started();
    const { SearchField } = await import("./SearchField");
    render(<SearchField />);
    const box = document.querySelector(".search-field");
    const field = box?.querySelector("input");
    if (!field) throw new Error("no search field");
    expect(box?.getAttribute("data-file-drop-target")).toBe("");
    expect(box?.getAttribute("data-drop-similar")).toBe("1");
    fireEvent.input(field, { target: { value: "a knight at dusk" } });
    await vi.waitFor(() => expect(app.filtering.filter.value.text).toBe("a knight at dusk"));
  });
});

describe("without a supported graphics card", () => {
  it("gives Find similar's reason on the button and in the popover", async () => {
    const app = await started();
    const models = await import("../models");
    const st = await app.api.models();
    models.state.value = { ...st, features: { ...st.features, on: false, reason: "card_old" } };
    const { ImageSearchButton } = await import("./ImageSearch");
    render(<ImageSearchButton />);
    const button = screen.getByRole("button", { name: "Search with an image" });
    expect(button.getAttribute("aria-disabled")).toBe("true");
    expect(button.getAttribute("title")).toBe(
      "Find similar needs a supported NVIDIA graphics card. Models says why this one can't be used.",
    );
  });
});

describe("Ctrl+V over a tool", () => {
  it("searches with the picture on the clipboard while Review is shown", async () => {
    const app = await started();
    app.fake.outside.clipboard = {};
    const { Browser } = await import("./Browser");
    const { Review } = await import("./Review");
    render(
      <>
        <Browser />
        <Review />
      </>,
    );
    app.tabs.openReview();
    await vi.waitFor(() => expect(document.querySelector(".review")).not.toBeNull());
    fireEvent.keyDown(document.activeElement ?? document.body, { key: "v", code: "KeyV", ctrlKey: true });
    await vi.waitFor(() => expect(app.api.pasteImage).toHaveBeenCalled());
  });
});
