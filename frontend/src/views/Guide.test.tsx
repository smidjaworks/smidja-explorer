// The Guide tab's keys on its own buttons, and the search of a narrow tab, over a fake API.

import { fireEvent, render, screen } from "@testing-library/preact";
import { expect, it, onTestFinished, vi } from "vitest";
import { startedApp } from "../test/app";
import { fakeLayout } from "../test/layout";

const entry = (id: string, title: string) => ({ id, title });

vi.mock("../api", async () => ({
  ...(await (await import("../test/fakeApi")).fakeApi()),
  guideContents: vi.fn(() =>
    Promise.resolve({
      version: "0.1.0",
      chapters: [{ title: "Getting started", articles: [entry("guide.window", "The window")] }],
    }),
  ),
  guideArticle: vi.fn(() => new Promise(() => undefined)), // being read
}));

it("leaves Enter to a button that has the focus", async () => {
  const app = await startedApp();
  const tabs = await import("../tabs");
  tabs.start(app.boot.info.value);
  const { Guide } = await import("./Guide");
  render(<Guide />);
  tabs.openGuide({ id: "guide.window" });
  const button = await screen.findByRole("button", { name: "The window" });
  await vi.waitFor(() => expect(document.activeElement).not.toBe(document.body)); // the tab has the keys
  expect(fireEvent.keyDown(document.body, { key: "Enter" })).toBe(false); // the tab's own: it opens a hit
  expect(fireEvent.keyDown(button, { key: "Enter" })).toBe(true); // not prevented: the browser presses the button
});

/** The tab in a window too narrow for its side columns. */
async function narrow() {
  const layout = fakeLayout({ width: 800, height: 600 });
  onTestFinished(layout.restore);
  const app = await startedApp();
  const tabs = await import("../tabs");
  tabs.start(app.boot.info.value);
  const { Guide } = await import("./Guide");
  render(<Guide />);
  tabs.openGuide({ id: "guide.window" });
  return await screen.findByRole("button", { name: "Search the guide" });
}

const field = (): HTMLElement | null => screen.queryByRole("textbox", { name: "Search the guide" });

it("opens the search of a narrow tab with Ctrl+F, the focus in it", async () => {
  await narrow();
  expect(field()).toBeNull();
  fireEvent.keyDown(document.body, { key: "f", ctrlKey: true });
  await vi.waitFor(() => expect(field()).not.toBeNull());
  await vi.waitFor(() => expect(document.activeElement).toBe(field()));
});

it("opens it with the icon too, the focus in it, and closes it with the icon", async () => {
  const icon = await narrow();
  fireEvent.click(icon);
  await vi.waitFor(() => expect(field()).not.toBeNull());
  await vi.waitFor(() => expect(document.activeElement).toBe(field()));
  fireEvent.click(icon);
  await vi.waitFor(() => expect(field()).toBeNull());
});
