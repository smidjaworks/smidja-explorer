// The tag manager's ignored names (board 38) over a fake API: the list,
// "Stop ignoring" without a question and its toast, and a name ignored by
// hand.

import { describe, expect, it, vi } from "vitest";
import { freshApi } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

describe("the ignored names", () => {
  it("lists them, stops ignoring one at once with a toast, and ignores one typed by hand", async () => {
    const { api, fake } = await freshApi();
    fake.review.ignored = [
      { key: "オリジナル", builtIn: false },
      { key: "highres", builtIn: true },
    ];
    const ignoring = await import("./tagignored");
    const notice = await import("./notice");
    await ignoring.load();
    expect(ignoring.names.value.map((n) => n.key)).toEqual(["オリジナル", "highres"]);

    expect(await ignoring.stop("highres")).toBe(true);
    expect(api.stopIgnoring).toHaveBeenCalledWith("highres");
    expect(ignoring.names.value.map((n) => n.key)).toEqual(["オリジナル"]);
    expect(notice.notice.value).toEqual({ kind: "unignored", name: "highres" });

    expect(await ignoring.add("   ")).toBe(false);
    expect(await ignoring.add(" 1girl ")).toBe(true);
    expect(api.notATag).toHaveBeenLastCalledWith(["1girl"]);
    expect(ignoring.names.value[0]).toEqual({ key: "1girl", builtIn: false });
  });
});
