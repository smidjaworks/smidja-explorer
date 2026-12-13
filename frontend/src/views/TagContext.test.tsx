// A tag's context as it is drawn (board 111), over a fake API: the links
// in the tag manager, "No links" with Add a link, added, refused, opened and
// taken off; the hint under Description and How it is suggested for a
// describing kind, folded with its line (board 243); and About this tag from
// the tag's menu.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const type = (field: HTMLElement, text: string): boolean => fireEvent.input(field, { target: { value: text } });

/** The app started with one General tag, the manager open on it. */
async function openedOn() {
  const app = await startedApp(async (api) => {
    await api.addNewTag([101, 102], "rim light");
  });
  const tabs = await import("../tabs");
  const { TagManager } = await import("./TagManager");
  tabs.openTags(1);
  render(<TagManager />);
  await screen.findByRole("textbox", { name: "Name" });
  return app;
}

describe("a tag's context", () => {
  it("adds a link, refuses an address that is not http or https, opens one on a press and takes it off", async () => {
    const { api } = await openedOn();
    expect(screen.queryByRole("textbox", { name: "Address" })).toBeNull();
    expect(screen.getByText("No links").getAttribute("title")).toMatch(/Opens in your browser/);
    fireEvent.click(screen.getByRole("button", { name: "Add a link" }));
    const address = await screen.findByRole("textbox", { name: "Address" });
    type(address, "file:///C:/secret.txt");
    expect(screen.getByText(/Only a web address/)).toBeTruthy();
    expect(screen.getByRole("button", { name: "Add" }).hasAttribute("disabled")).toBe(true);
    type(address, "https://en.wikipedia.org/wiki/Backlighting");
    type(screen.getByRole("textbox", { name: "Title" }), "Rim lighting: a short guide");
    fireEvent.click(screen.getByRole("button", { name: "Add" }));
    const links = await screen.findByRole("list", { name: "Links" });
    await within(links).findByText("Rim lighting: a short guide");
    expect(api.setTagLinks).toHaveBeenCalledWith(1, [
      { url: "https://en.wikipedia.org/wiki/Backlighting", title: "Rim lighting: a short guide" },
    ]);
    fireEvent.click(within(links).getByText("Rim lighting: a short guide"));
    await vi.waitFor(() => expect(api.openURL).toHaveBeenCalledWith("https://en.wikipedia.org/wiki/Backlighting"));
    fireEvent.click(screen.getByRole("button", { name: "Remove the link Rim lighting: a short guide" }));
    await vi.waitFor(() => expect(api.setTagLinks).toHaveBeenLastCalledWith(1, []));
  });

  it("says why to describe a describing tag and how it is suggested without a text model", async () => {
    await openedOn();
    expect(screen.getByText(/A description makes the suggestions/)).toBeTruthy();
    await screen.findByText("How it is suggested");
    expect(screen.getByText("Not read: no text model")).toBeTruthy();
    expect(screen.queryByText("Words found")).toBeNull();
    expect(screen.queryByRole("button", { name: "Find descriptions like this tag" })).toBeNull();
  });

  it("opens About this tag from the tag's menu with its description", async () => {
    const { api } = await startedApp(async (a) => a.addNewTag([101], "dusk"));
    await api.setTagDescription(1, "The sky after sunset. Dim and warm.");
    const tagging = await import("../tagging");
    const { TagMenu } = await import("./TagMenu");
    const { TagAbout } = await import("./TagAbout");
    await tagging.readVocabulary();
    tagging.openMenu({ tag: 1 }, { x: 10, y: 10 });
    render(
      <>
        <TagMenu />
        <TagAbout />
      </>,
    );
    fireEvent.click(await screen.findByRole("menuitem", { name: "About this tag" }));
    await screen.findByText("The sky after sunset. Dim and warm.");
    expect(screen.getByText(/General · on 1 file/)).toBeTruthy();
  });
});
