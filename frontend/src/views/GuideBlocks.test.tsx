// A key in a sentence that the guide's search found (board 141): the key
// Badge is marked whole, and the mark inside it is still the match F3 goes
// to.

import { render } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

describe("the guide's runs", () => {
  it("marks the key Badge the search found, and leaves the others plain", async () => {
    const { Runs } = await import("./GuideBlocks");
    const { container } = render(
      <p>
        <Runs
          runs={[
            { text: "Press ", marks: [] },
            { text: "Ctrl", key: true, marks: [{ start: 0, end: 4 }] },
            { text: "+", marks: [] },
            { text: "Y", key: true, marks: [] },
          ]}
        />
      </p>,
    );
    const keys = [...container.querySelectorAll(".ap-badge--key")];
    expect(keys.map((k) => [k.textContent, k.classList.contains("is-marked")])).toEqual([
      ["Ctrl", true],
      ["Y", false],
    ]);
    const marks = container.querySelectorAll(".ap-mark");
    expect(marks).toHaveLength(1);
    expect(marks[0]?.closest(".ap-badge--key.is-marked")).not.toBeNull();
  });
});
