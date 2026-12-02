// useTableSort: the sort a view keeps for its Table; a press on a column
// that does not sort changes nothing.

import { act, renderHook } from "@testing-library/preact";
import { describe, expect, it } from "vitest";
import { useTableSort } from "./useTableSort";

describe("useTableSort", () => {
  it("starts at its sort, takes a press on a column that sorts, and leaves the others", () => {
    const { result } = renderHook(() =>
      useTableSort<"path" | "files">({ key: "path", dir: "ascending" }, ["path", "files"]),
    );
    expect(result.current[0]).toEqual({ key: "path", dir: "ascending" });
    act(() => result.current[1]("files", "descending"));
    expect(result.current[0]).toEqual({ key: "files", dir: "descending" });
    act(() => result.current[1]("act", "ascending"));
    expect(result.current[0]).toEqual({ key: "files", dir: "descending" });
  });
});
