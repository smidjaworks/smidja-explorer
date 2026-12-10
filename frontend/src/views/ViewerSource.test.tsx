// The Source and Batch parts of the viewer's panel (board 36), drawn in the
// viewer over a fake API on file 260, a PNG of Art.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { FileSource } from "../api";
import { freshApi } from "../test/app";
import { extensionFixture } from "../test/fakeExtensions";
import { batchOf } from "../test/fakeSources";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const pixiv: FileSource = {
  read: true,
  site: "pixiv",
  siteName: "Pixiv",
  confidence: 0.96,
  sources: [
    { site: "pixiv", artist: "", postUrl: "https://www.pixiv.net/artworks/128450000", caption: "", postedMs: 0 },
  ],
  hostUrl: "https://i.pximg.net/img-original/128450000_p0.png",
  referrerUrl: "https://www.pixiv.net/artworks/128450000",
  found: ["origin", "filename"],
  foundBy: [],
  batch: batchOf({ id: 7, site: "pixiv", siteName: "Pixiv", files: 37, label: "Armor references" }),
};

/** The viewer drawn on file 260, whose source is `data`, with Pictures (4) a library folder or not. */
async function opened(data?: FileSource, library = true) {
  const { api, fake } = await freshApi();
  if (library) fake.libraryFolder(4);
  if (data) fake.sources.files.set(260, data);
  const s = await import("../state");
  const v = await import("../viewer");
  const { Viewer } = await import("./Viewer");
  const meta = await import("../metadata");
  meta.takePanel({ ...meta.panel.value, source: true }); // folded at first since board 102
  await s.openDir(5);
  v.open(260);
  render(<Viewer />);
  await screen.findByText("file_260.png", { selector: ".viewer__name" });
  return { api, fake };
}

const lookup: FileSource = {
  ...pixiv,
  confidence: 0.75,
  found: ["extension"],
  foundBy: [
    {
      extension: "dead-links",
      version: "0.1.0",
      older: false,
      site: "pixiv",
      postUrl: "https://www.pixiv.net/artworks/128450000",
      artist: "kurogane_ink",
      confidence: 0.75,
      atMs: 0,
    },
  ],
};

describe("what an extension found (board 196)", () => {
  it("shows Found by <extension> with its version and score, and names it in Found from", async () => {
    const { fake } = await opened(lookup);
    fake.extensions([extensionFixture()]);
    await (await import("../extensions")).refresh();
    const part = within(await screen.findByRole("region", { name: "Source" }));
    expect(await part.findByText("Found by Dead links")).toBeTruthy();
    expect(part.getByText("0.1.0")).toBeTruthy();
    expect(part.getByText("Dead links")).toBeTruthy();
  });

  it("asks the extension again about the file", async () => {
    const { api, fake } = await opened(lookup);
    fake.extensions([extensionFixture()]);
    await (await import("../extensions")).refresh();
    const part = within(await screen.findByRole("region", { name: "Source" }));
    fireEvent.click(await part.findByRole("button", { name: "Ask again" }));
    await vi.waitFor(() => expect(api.askExtensionAgain).toHaveBeenCalledWith("dead-links", 260));
  });

  it("asks before forgetting what was found, and offers no Ask again for one removed", async () => {
    const { api } = await opened(lookup);
    const part = within(await screen.findByRole("region", { name: "Source" }));
    expect(part.queryByRole("button", { name: "Ask again" })).toBeNull();
    fireEvent.click(part.getByRole("button", { name: "Forget what was found" }));
    const dialog = within(await screen.findByRole("dialog"));
    expect(dialog.getByText("Forget what dead-links found for this file?")).toBeTruthy();
    expect(api.forgetExtensionFound).not.toHaveBeenCalled();
    fireEvent.click(dialog.getByRole("button", { name: "Forget" }));
    await vi.waitFor(() => expect(api.forgetExtensionFound).toHaveBeenCalledWith("dead-links", 260));
  });
});

describe("the source part", () => {
  it("shows the site, its post, the artist, how sure and why, and the batch", async () => {
    await opened(pixiv);
    const part = within(await screen.findByRole("region", { name: "Source" }));
    expect(part.getByText("Pixiv")).toBeTruthy();
    expect(part.getByText("https://www.pixiv.net/artworks/128450000")).toBeTruthy();
    expect(part.getByText("Not known")).toBeTruthy();
    expect(part.getByText("96%")).toBeTruthy();
    expect(part.getByText("Download record, File name")).toBeTruthy();
    expect(part.getByText(/37 files$/)).toBeTruthy();
    expect(part.getByText("Armor references")).toBeTruthy();
  });

  it("says Not known and shows no post for a file with no site", async () => {
    await opened({ ...pixiv, site: "", siteName: "", sources: [], found: [], batch: null });
    const part = within(await screen.findByRole("region", { name: "Source" }));
    expect(part.getByText("Not known")).toBeTruthy();
    expect(part.queryByText("Post")).toBeNull();
    expect(part.queryByText("Batch")).toBeNull();
  });

  it("says a file not read yet will be read in the background, and reads it again on sources.changed", async () => {
    const { fake } = await opened();
    expect(await screen.findByText("Read in the background; not read yet.")).toBeTruthy();
    fake.sources.files.set(260, pixiv);
    (await import("../filesource")).changed();
    expect(await screen.findByText("https://www.pixiv.net/artworks/128450000")).toBeTruthy();
  });

  it("opens the post in the browser on a click", async () => {
    const { api } = await opened(pixiv);
    const part = within(await screen.findByRole("region", { name: "Source" }));
    fireEvent.click(part.getByRole("link", { name: "https://www.pixiv.net/artworks/128450000" }));
    await vi.waitFor(() => expect(api.openURL).toHaveBeenCalledWith("https://www.pixiv.net/artworks/128450000"));
  });

  it("shows no post when the only post known is from another site", async () => {
    const other = {
      site: "twitter",
      artist: "someone",
      postUrl: "https://x.com/someone/status/5",
      caption: "",
      postedMs: 0,
    };
    await opened({ ...pixiv, sources: [other] });
    const part = within(await screen.findByRole("region", { name: "Source" }));
    expect(part.getByText("Pixiv")).toBeTruthy();
    expect(part.queryByText("Post")).toBeNull();
    expect(part.queryByText("someone")).toBeNull();
  });

  it("is not shown for a file outside the library, whose source is never read", async () => {
    await opened(pixiv, false);
    await screen.findByText("Note");
    expect(screen.queryByRole("region", { name: "Source" })).toBeNull();
  });
});
