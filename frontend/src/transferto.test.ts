import { beforeEach, describe, expect, it, vi } from "vitest";
import * as api from "./api";
import * as transfers from "./transfers";
import { transferTo } from "./transferto";

const items: transfers.Items = { files: [3, 4], dirs: [], from: 1 };

describe("transferTo", () => {
  beforeEach(() => vi.restoreAllMocks());

  it("moves the items into the folder picked", async () => {
    vi.spyOn(api, "pickFolder").mockResolvedValue("D:/Refs/Done");
    vi.spyOn(api, "dirAt").mockResolvedValue(9);
    const start = vi.spyOn(transfers, "start").mockResolvedValue();
    await transferTo("move", items);
    expect(start).toHaveBeenCalledWith("move", items, 9);
  });

  it("does nothing when the dialog is closed", async () => {
    vi.spyOn(api, "pickFolder").mockResolvedValue("");
    const start = vi.spyOn(transfers, "start").mockResolvedValue();
    await transferTo("copy", items);
    expect(start).not.toHaveBeenCalled();
  });
});
