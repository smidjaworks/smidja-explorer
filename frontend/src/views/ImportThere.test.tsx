// An import whose every file is already in the library folder (design board
// 219), over a fake API: the files there offered the import's tags, the
// toast after, the statements with nothing to do, and the tick of a mixed
// import.

import { fireEvent, render, screen } from "@testing-library/preact";
import { beforeEach, describe, expect, it, vi } from "vitest";
import * as api from "../api";
import * as fi from "../folderimport";
import { notice } from "../notice";
import { offersOf } from "../noticetext";
import { controlsOf } from "../test/fakeApi";
import { folderImportOf, importPlanOf, importResultOf } from "../test/fakeFileWork";
import { FolderImportDialogs } from "./FolderImport";
import { sentence } from "./Notice";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const fake = controlsOf(api);
const button = (name: string): HTMLElement => screen.getByRole("button", { name });

const there = (n: number, gets: number): api.SameFile => ({
  path: `ixy\\${n}.png`,
  there: `Artists\\${n}.png`,
  thereId: n,
  size: 10,
  gets,
});
const mori: api.PlannedTag = { text: "artist:mori_k", tag: 4, name: "mori_k", kind: "artist", sameGets: 2 };

beforeEach(() => {
  fake.reset();
  fi.now.value = null;
  fi.planOpen.value = false;
  fi.resultOpen.value = false;
  fi.sameAnswer.value = null;
  fi.tagSame.value = true;
  fi.typing.value = null;
  notice.value = null;
  fi.listen(() => true);
  render(<FolderImportDialogs />);
});

/** Go tells the plan made. */
const ready = (plan: api.FolderImportPlan): void =>
  fake.folderImported(folderImportOf({ rev: 2, phase: "ready", plan }));

describe("an import whose every file is already there", () => {
  it("offers to tag them, naming the one tag, and the toast after has Show them and Undo", async () => {
    const plan = importPlanOf({ files: 3, same: [there(1, 1), there(2, 1), there(3, 0)], sameTagged: 1, tags: [mori] });
    ready(plan);
    const title = "Tag the 2 files already in D:\\Refs with mori_k?";
    const dialog = await screen.findByRole("dialog", { name: title });
    expect([...dialog.querySelectorAll(".ap-fact dt")].map((d) => d.textContent)).toEqual([
      "Found",
      "Already in D:\\Refs",
      "To copy",
      "To tag",
    ]);
    expect(screen.getByText("1 has every tag")).toBeDefined();
    expect(screen.getByTitle("mori_k, 2 of 3 get it")).toBeDefined();
    fireEvent.click(button("Tag 2 files"));
    await vi.waitFor(() =>
      expect(api.startFolderImport).toHaveBeenCalledWith(1, false, true, [], "Imported from gallery-dl"),
    );
    const result = importResultOf({ copied: 0, skipped: 3, taggedSkipped: true });
    fake.folderImported(folderImportOf({ rev: 3, phase: "done", plan, result }));
    await vi.waitFor(() => expect(notice.value?.kind).toBe("importTagged"));
    const told = notice.value;
    if (!told) throw new Error("no toast");
    expect(sentence(told)).toBe("Tagged 2 files already in the library, from the import of gallery-dl");
    expect(offersOf(told).map((o) => o.act.id)).toEqual(["showImportTagged", "undo"]);
    expect(fi.resultOpen.value).toBe(false);
  });

  it("keeps Tag off while a subfolder name waits for its answer", async () => {
    const name: api.FolderName = {
      name: "Genshin",
      level: 1,
      kind: "character",
      files: 2,
      becomes: "other_kind",
      tag: 9,
      tagName: "Genshin",
      tagKind: "series",
      byAlias: false,
      sameGets: 2,
    };
    ready(importPlanOf({ files: 2, same: [there(1, 1), there(2, 1)], names: [name] }));
    const tag = await screen.findByRole("button", { name: "Tag 2 files" });
    expect(tag.getAttribute("aria-disabled")).toBe("true");
    expect(tag.getAttribute("title")).toBe("Answer the subfolder names first: 1 needs your answer");
  });

  it("says so when every file has the tags already, or no tag was chosen", async () => {
    ready(importPlanOf({ files: 1, same: [there(1, 0)], sameTagged: 1, tags: [{ ...mori, sameGets: 0 }] }));
    expect(await screen.findByText("Nothing to import or tag")).toBeDefined();
    ready(importPlanOf({ id: 2, files: 1, same: [there(1, 0)], sameTagged: 1 }));
    expect(
      await screen.findByText(
        "Every file in gallery-dl is already in D:\\Refs. Go back and add a tag to put it on them.",
      ),
    ).toBeDefined();
  });
});

describe("an import of some files already there", () => {
  it("ticks Also tag them at first, and an untick imports without", async () => {
    ready(importPlanOf({ files: 10, same: [there(1, 1)], tags: [{ ...mori, sameGets: 1 }] }));
    const also = await screen.findByRole("checkbox", { name: "Also tag the 1 file already in D:\\Refs" });
    expect((also as HTMLInputElement).checked).toBe(true);
    fireEvent.click(button("Import 9 files"));
    await vi.waitFor(() => expect(api.startFolderImport).toHaveBeenCalledWith(1, false, true, [], expect.any(String)));
    fi.planOpen.value = true;
    fireEvent.click(await screen.findByRole("checkbox", { name: "Also tag the 1 file already in D:\\Refs" }));
    fireEvent.click(button("Import 9 files"));
    await vi.waitFor(() =>
      expect(api.startFolderImport).toHaveBeenLastCalledWith(1, false, false, [], expect.any(String)),
    );
  });
});
