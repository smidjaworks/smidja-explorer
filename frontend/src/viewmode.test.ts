// How a folder is drawn and where its list stands: the view each folder
// keeps, and the scroll position that goes back to the top with another view.

import { afterEach, describe, expect, it, vi } from "vitest";
import { startedApp } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

afterEach(() => vi.useRealTimers());

describe("the view of a folder", () => {
  it("is the grid at first", async () => {
    const { viewmode } = await startedApp();
    expect(viewmode.view.value).toBe("grid");
  });

  it("is kept by the folder it was chosen for, and taken by folders not seen yet", async () => {
    const { s, viewmode } = await startedApp();
    viewmode.setView("details");
    await s.openDir(5);
    expect(viewmode.view.value).toBe("details");
    viewmode.setView("list");
    await s.openDir(4);
    expect(viewmode.view.value).toBe("details");
    await s.openDir(5);
    expect(viewmode.view.value).toBe("list");
    await s.openDir(7);
    expect(viewmode.view.value).toBe("list");
  });

  it("starts at the top when the view changes", async () => {
    const { s, viewmode } = await startedApp();
    viewmode.scrolled(600);
    await s.openDir(5);
    s.goBack();
    await vi.waitFor(() => expect(viewmode.startTop.value).toBe(600));
    viewmode.setView("list");
    expect(viewmode.startTop.value).toBe(0);
  });
});

describe("the place of the list", () => {
  it("is where the list says it is, and where a list that comes starts", async () => {
    const { viewmode } = await startedApp();
    viewmode.scrolled(120);
    expect(viewmode.scrolledTo()).toBe(120);
    expect(viewmode.startTop.value).toBe(0);
    viewmode.startAt(300);
    expect(viewmode.startTop.value).toBe(300);
    expect(viewmode.scrolledTo()).toBe(300);
  });

  it("gives no folder the view chosen while none is on screen, but every folder not seen yet", async () => {
    const { viewmode } = await startedApp();
    viewmode.enter(null);
    viewmode.setView("list");
    viewmode.enter(5);
    expect(viewmode.view.value).toBe("list");
    viewmode.setView("cards");
    viewmode.enter(null);
    expect(viewmode.view.value).toBe("cards");
    viewmode.follow(6);
    viewmode.setView("details");
    viewmode.enter(5);
    expect(viewmode.view.value).toBe("cards");
    viewmode.enter(6);
    expect(viewmode.view.value).toBe("details");
  });
});
