// What stands in the window while the app starts (board 251): index.html holds it as the components draw it, and it
// goes once the window has something to show.

import { render } from "@testing-library/preact";
import { beforeEach, describe, expect, it, vi } from "vitest";
import page from "../index.html?raw";
import { Progress, Wordmark } from "./ui";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

/** The start's markup out of index.html, its stylesheets left out: the DOM of the tests loads none. */
function startingOf(html: string): Element {
  const found = new DOMParser()
    .parseFromString(html.replace(/<link[^>]*>/g, ""), "text/html")
    .querySelector("#starting");
  if (!found) throw new Error("index.html has no #starting");
  return found;
}

/** An element as its tags, classes and attributes, without the spaces between them. */
function shapeOf(el: Element | null | undefined): unknown {
  if (!el) return null;
  const attributes = [...el.attributes].map((a) => `${a.name}=${a.value}`).sort();
  const words = el.children.length === 0 ? el.textContent?.trim() : "";
  return [el.tagName.toLowerCase(), attributes, words, [...el.children].map(shapeOf)];
}

describe("while the app starts", () => {
  beforeEach(() => {
    vi.resetModules();
    document.body.innerHTML = "";
  });

  it("draws the Wordmark and the Progress as the components do", () => {
    const starting = startingOf(page);
    const word = render(<Wordmark size="lg" />);
    expect(shapeOf(starting.querySelector(".ap-wordmark"))).toEqual(shapeOf(word.container.firstElementChild));
    const bar = render(<Progress />);
    expect(shapeOf(starting.querySelector(".ap-progress"))).toEqual(shapeOf(bar.container.firstElementChild));
  });

  it("stands until the first folder is open, its bar named", async () => {
    document.body.append(document.importNode(startingOf(page), true));
    const { follow } = await import("./starting");
    const state = await import("./state");
    const tabs = await import("./tabs");
    await import("./tabscreens");
    follow();
    expect(document.querySelector('[role="progressbar"]')?.getAttribute("aria-label")).toBe("Starting");
    expect(document.querySelector("#starting")).not.toBeNull();
    void state.start(tabs.start);
    await vi.waitFor(() => expect(document.querySelector("#starting")).toBeNull());
    expect(state.location.value).not.toBeNull();
  });

  it("goes when the start failed, so what went wrong is seen", async () => {
    document.body.append(document.importNode(startingOf(page), true));
    const { follow } = await import("./starting");
    const problem = await import("./problem");
    follow();
    problem.complain(new Error("no boot"));
    expect(document.querySelector("#starting")).toBeNull();
  });
});
