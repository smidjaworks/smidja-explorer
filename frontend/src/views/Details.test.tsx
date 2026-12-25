// The list view's Tags column names a shipped medium as the rest of the app
// does, in the app's language (review 2026-12-04, E30). A folder's row says
// when the folder changed, once a listing has seen it.

import { render, screen } from "@testing-library/preact";
import { afterEach, describe, expect, it, vi } from "vitest";
import * as api from "../api";
import { formatDateTime, setLanguage } from "../i18n";
import { fileRow } from "../test/fakeApi";
import * as tagging from "../tagging";
import { DetailsRow, tagNames } from "./Details";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

describe("the list view's Tags column", () => {
  afterEach(() => setLanguage("en"));

  it("shows a shipped medium in the app's language", async () => {
    await api.addNewTag([102], "medium:sketch");
    await tagging.readVocabulary();
    const sketch = tagging.vocabulary.value.find((x) => x.name === "sketch")?.id ?? 0;
    setLanguage("cs");
    expect(tagNames({ ...fileRow(102), tags: [sketch] })).toContain("skica");
    expect(tagNames({ ...fileRow(102), tags: [sketch] })).not.toContain("sketch");
  });
});

describe("a folder's row", () => {
  const cells = async (modifiedMs: number): Promise<(string | null)[]> => {
    const [folder] = (await api.openDir(1)).dirs ?? [];
    if (!folder) throw new Error("no subfolder");
    render(<DetailsRow item={{ ...folder, modifiedMs }} selected={false} editing={false} />);
    return screen.getAllByRole("gridcell").map((x) => x.textContent);
  };

  it("says when the folder changed", async () => {
    const at = Date.UTC(2020, 4, 6, 7, 8);
    expect(await cells(at)).toContain(formatDateTime(at));
  });

  it("is empty while the date is not known", async () => {
    expect((await cells(0)).join("")).not.toMatch(/\d{4}/);
  });
});
