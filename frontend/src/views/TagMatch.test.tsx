// "Images for a tag" (board 27) over a fake API: opened in its own tab, the
// images with their scores, picked with a click and tagged from the bar;
// a tag without a description says so with "Add a description".

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";
import { fileRow } from "../test/fakeApi";
import { matchesOf } from "../test/fakeModels";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

/** The app started, with the strip and the tab drawn. */
async function drawn() {
  const app = await startedApp();
  await app.api.addNewTag([], "rim light");
  const tagging = await import("../tagging");
  await tagging.readVocabulary();
  const tabs = await import("../tabs");
  const { WindowStrip } = await import("./WindowStrip");
  const { TagMatch } = await import("./TagMatch");
  render(
    <>
      <WindowStrip />
      <TagMatch />
    </>,
  );
  return { ...app, tabs, tagging };
}

describe("images for a tag", () => {
  it("opens a tab with the images, most alike first, and adds the tag to those picked", async () => {
    const { api, fake, tabs, tagging } = await drawn();
    const tag = tagging.vocabulary.value[0];
    if (!tag) throw new Error("no tag");
    const rows = [201, 202].map(fileRow);
    fake.models().matches.set(tag.id, matchesOf(rows, [0.91, 0.84], "description", 300, 412));
    tabs.findImagesFor(tag.id);
    expect(await screen.findByRole("tab", { name: `Images for ${tag.name}` })).toBeTruthy();
    expect(
      await screen.findByText("Image similarity has read 300 of 412 images. The others are not in the results yet."),
    ).toBeTruthy();
    expect(screen.getByText("91%")).toBeTruthy();
    fireEvent.click(screen.getByText("84%"));
    fireEvent.click(screen.getByRole("button", { name: `Add "${tag.name}"` }));
    await vi.waitFor(() => expect(api.addTag).toHaveBeenCalledWith([202], tag.id));
    await vi.waitFor(() => expect(screen.queryByText("84%")).toBeNull());
  });

  it("says when a tag has no description, and opens the description", async () => {
    const { tabs, tagging } = await drawn();
    const tag = tagging.vocabulary.value[0];
    if (!tag) throw new Error("no tag");
    tabs.findImagesFor(tag.id);
    fireEvent.click(await screen.findByRole("button", { name: "Add a description" }));
    expect(tagging.describing.value?.id).toBe(tag.id);
  });
});
