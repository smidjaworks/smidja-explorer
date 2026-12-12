// What the window says while NSFW files are hidden (board 233), over a fake
// API: the status bar's part and its small window, View options' line, the
// line of an empty folder, and the switch in the settings (board 234).

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { openSettingsAt, startedApp } from "../test/app";
import { menuLine, openMenu } from "../test/toolbar";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The app with such files hidden or shown, and the parts that say so drawn. */
async function started(shown: boolean) {
  const app = await startedApp();
  const hiding = await import("../nsfwhiding");
  if (!shown) await hiding.setShown(false);
  const { WindowStatus } = await import("./WindowStatus");
  const { Toolbar } = await import("./Toolbar");
  render(
    <>
      <Toolbar />
      <WindowStatus />
    </>,
  );
  return { ...app, hiding };
}

const bar = () => within(screen.getByRole("contentinfo", { name: "Status bar" }));

describe("the status bar", () => {
  it("says they are hidden, and its window shows them again", async () => {
    const { api } = await started(false);
    const part = await bar().findByRole("button", { name: /NSFW files are hidden/ });
    expect(part.getAttribute("title")).toBe("Files and folders marked NSFW are not listed");
    fireEvent.click(part);
    await screen.findByText("Files and folders marked NSFW are not listed, searched or counted in this window.");
    fireEvent.click(screen.getByRole("button", { name: "Show NSFW files" }));
    await vi.waitFor(() =>
      expect(api.saveSettings).toHaveBeenLastCalledWith(expect.objectContaining({ showNsfw: true })),
    );
    await vi.waitFor(() => expect(bar().queryByRole("button", { name: /NSFW/ })).toBeNull());
    expect(screen.queryByRole("button", { name: "Show NSFW files" })).toBeNull();
  });

  it("says nothing while they are shown", async () => {
    await started(true);
    expect(bar().queryByRole("button", { name: /NSFW/ })).toBeNull();
  });
});

describe("View options", () => {
  it("turns them off and on with its key beside it", async () => {
    const { api } = await started(true);
    const line = menuLine(await openMenu("View options"), "Show NSFW files");
    expect(line.getAttribute("aria-checked")).toBe("true");
    expect(line.textContent).toContain("Ctrl Shift H");
    fireEvent.click(line);
    await vi.waitFor(() =>
      expect(api.saveSettings).toHaveBeenLastCalledWith(expect.objectContaining({ showNsfw: false })),
    );
  });
});

describe("an empty view", () => {
  it("says they are hidden, with Show them, and nothing while they are shown", async () => {
    const { hiding } = await started(false);
    const { NsfwHidden } = await import("./NsfwHidden");
    render(<NsfwHidden />);
    expect(screen.getByText("NSFW files are hidden.")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Show them" }));
    await vi.waitFor(() => expect(screen.queryByText("NSFW files are hidden.")).toBeNull());
    expect(hiding.about.value).toBeNull();
  });
});

describe("Settings › Folders", () => {
  it("has the switch, on until it is turned off", async () => {
    const { api } = await startedApp();
    await openSettingsAt();
    const box = await screen.findByRole("switch", { name: "Show NSFW files" });
    expect(box.getAttribute("aria-checked")).toBe("true");
    fireEvent.click(box);
    await vi.waitFor(() =>
      expect(api.saveSettings).toHaveBeenLastCalledWith(expect.objectContaining({ showNsfw: false })),
    );
    await vi.waitFor(() => expect(box.getAttribute("aria-checked")).toBe("false"));
  });
});
