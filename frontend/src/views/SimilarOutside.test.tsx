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
  await vi.waitFor(() => expect(app.s.info.value).not.toBeNull());
  const tabs = await import("../tabs");
  tabs.start(app.s.info.value);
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
    expect(button.getAttribute("title")).toBe("Search with an image: drop one here or paste it (Ctrl+V)");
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
    expect(button.hasAttribute("disabled")).toBe(true);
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
    await vi.waitFor(() => expect(app.s.filter.value.text).toBe("a knight at dusk"));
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
    expect(button.hasAttribute("disabled")).toBe(true);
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
