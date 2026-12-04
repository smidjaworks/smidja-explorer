// The list view's Tags column names a shipped medium as the rest of the app
// does, in the app's language (review 2026-12-04, E30).

import { afterEach, describe, expect, it, vi } from "vitest";
import * as api from "../api";
import { setLanguage } from "../i18n";
import { fileRow } from "../test/fakeApi";
import * as tagging from "../tagging";
import { tagNames } from "./Details";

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
