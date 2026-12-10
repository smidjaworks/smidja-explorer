// Every use case's view of the shared golden files (internal/extensions/blocks/testdata/golden), drawn in the frame of its place.
import { render } from "@testing-library/preact";
import { describe, expect, it } from "vitest";
import { testHost } from "../../test/blockhost";
import type { Place } from "./host";
import type { View } from "./types";
import { ViewFrame } from "./ViewFrame";

interface Golden {
  place: Place;
  view: View;
  problems: string[] | null;
}

const goldens = import.meta.glob<Golden>("../../../../internal/extensions/blocks/testdata/golden/*.json", {
  eager: true,
  import: "default",
});

describe("the use cases' views", () => {
  it("are all found", () => {
    expect(Object.keys(goldens).length).toBeGreaterThan(10);
  });

  it.each(Object.entries(goldens).filter(([, g]) => (g.problems ?? []).length === 0))(
    "draws %s in its place",
    (_, g) => {
      const { container, unmount } = render(
        <ViewFrame
          name="Test"
          title={g.view.title ?? "Test"}
          view={g.view}
          status={{ state: "ready" }}
          host={testHost(g.place)}
          onRetry={() => undefined}
        />,
      );
      expect(container.querySelector(".ap-bframe")).not.toBeNull();
      expect(container.textContent).not.toBe("");
      unmount();
    },
  );
});
