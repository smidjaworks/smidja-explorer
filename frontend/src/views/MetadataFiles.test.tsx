// Writing metadata files (board 118) over a fake API: the dialog with Go's
// counts, the ticks changing what Write says, the folder's subfolders read
// again, the toast at the end with Undo, and the files not written listed.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { freshApi } from "../test/app";
import { exchangeOf } from "../test/fakeExchange";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

/** The dialog and the exchange's dialogs drawn. */
async function drawn() {
  const { api, fake } = await freshApi();
  const meta = await import("../metafiles");
  const ex = await import("../exchange");
  const notice = await import("../notice");
  ex.listen();
  const { MetadataDialog } = await import("./MetadataFiles");
  const { ExchangeDialogs } = await import("./Exchange");
  render(
    <>
      <MetadataDialog />
      <ExchangeDialogs />
    </>,
  );
  return { api, fake, meta, ex, notice };
}

describe("MetadataFiles", () => {
  it("shows Go's counts; Write it again takes this app's own file; Write starts the job", async () => {
    const { api, meta } = await drawn();
    meta.openFiles([101, 102]);
    const dialog = await screen.findByRole("dialog", { name: "Write metadata files beside 5 pictures" });
    expect(within(dialog).getByRole("button", { name: "Write 5 files" })).toBeTruthy();
    fireEvent.click(within(dialog).getByRole("button", { name: "Write it again" }));
    const write = await within(dialog).findByRole("button", { name: "Write 6 files" });
    const model = within(dialog).getByRole("checkbox", { name: "The model's description, where you wrote none" });
    if (!(model instanceof HTMLInputElement)) throw new Error("not a checkbox");
    expect(model.checked).toBe(false);
    fireEvent.click(write);
    await vi.waitFor(() =>
      expect(api.writeMetadata).toHaveBeenCalledWith(
        expect.objectContaining({ files: [101, 102] }),
        expect.objectContaining({ again: true, modelDescription: false, tags: true, sidecars: true }),
      ),
    );
    expect(meta.asking.value).toBeNull();
  });

  it("asks for a folder with its subfolders by the tick, read again", async () => {
    const { api, meta } = await drawn();
    meta.openFolder(5);
    const dialog = await screen.findByRole("dialog", { name: "Write metadata files beside 5 pictures in Armor" });
    fireEvent.click(within(dialog).getByRole("checkbox", { name: "With its subfolders" }));
    await vi.waitFor(() =>
      expect(api.metadataPlan).toHaveBeenLastCalledWith(expect.objectContaining({ dir: 5, below: true })),
    );
  });

  it("nothing to go in the files greys Write", async () => {
    const { meta } = await drawn();
    meta.openFiles([101]);
    const dialog = await screen.findByRole("dialog", { name: "Write metadata files beside 5 pictures" });
    for (const name of [
      "Confirmed tags, with their kinds",
      "Where it came from",
      "Your description",
      "Note",
      "The sequence and the step",
    ]) {
      fireEvent.click(within(dialog).getByRole("checkbox", { name }));
    }
    const write = within(dialog).getByRole("button", { name: "Write 5 files" });
    await vi.waitFor(() => expect(write.hasAttribute("disabled")).toBe(true));
  });

  it("the end: a toast with Undo, and the files not written listed with why", async () => {
    const { fake, ex, notice } = await drawn();
    const result = {
      written: 209,
      again: 0,
      skipped: 0,
      failed: 1,
      failures: [{ path: "D:\\Refs\\Armor\\Locked\\a.png.reflib.json", reason: "read_only" }],
      step: 7,
    };
    fake.exchanged(exchangeOf({ id: 3, rev: 1, kind: "metadata", state: "writing", total: 210 }));
    fake.exchanged(exchangeOf({ id: 3, rev: 2, kind: "metadata", state: "done", metadata: result }));
    await vi.waitFor(() => expect(notice.notice.value).toEqual({ kind: "metadataWritten", result }));
    ex.showMetaFailures(result);
    const list = await screen.findByRole("dialog", { name: "1 metadata file could not be written" });
    expect(within(list).getByText("The folder or the file is read-only")).toBeTruthy();
  });
});
