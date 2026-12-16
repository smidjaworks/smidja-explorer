// The chosen tag's files in the tag manager (board 248) over a fake API: the
// rows held read again once the marks change, and none put back after the region went.

import { describe, expect, it, vi } from "vitest";
import type { FileRow } from "./api";
import { freshApi } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

/** The region on tag 1, over a new fake disk. */
async function shown() {
  const { api } = await freshApi();
  const tf = await import("./tagfiles");
  const { tell } = await import("./live");
  tf.follow(1);
  return { api, tf, tell };
}

describe("the rows of the tag's files", () => {
  it("are read again when the marks change, so a tile's badge follows", async () => {
    const { api, tf, tell } = await shown();
    tf.needRows([101]);
    await vi.waitFor(() => expect(tf.rowOf(101)).toBeDefined());
    const row = tf.rowOf(101);
    if (!row) throw new Error("no row");
    expect(row.nsfw).toBe("");
    api.rows.mockImplementation(async () => [{ ...row, nsfw: "file" }]);
    tell("onMarked");
    await vi.waitFor(() => expect(tf.rowOf(101)?.nsfw).toBe("file"));
  });

  it("stay gone when a read ends after the region went", async () => {
    const { api, tf } = await shown();
    const [row] = await api.rows([101]);
    if (!row) throw new Error("no row");
    let answer: (rows: FileRow[]) => void = () => undefined;
    api.rows.mockImplementation(() => new Promise((yes) => (answer = yes)));
    tf.needRows([101]);
    tf.stop();
    answer([row]);
    await new Promise((done) => setTimeout(done, 0));
    expect(tf.heldRows()).toEqual([]);
  });
});
