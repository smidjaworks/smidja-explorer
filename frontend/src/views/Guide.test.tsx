// The Guide tab's keys on its own buttons, over a fake API.

import { fireEvent, render, screen } from "@testing-library/preact";
import { expect, it, vi } from "vitest";
import { startedApp } from "../test/app";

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
