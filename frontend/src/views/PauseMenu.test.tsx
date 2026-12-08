import { describe, expect, it } from "vitest";
import type { MenuEntry } from "../ui";
import { pauseItems, type PauseChoice } from "./PauseMenu";

const labelsOf = (items: readonly MenuEntry<PauseChoice>[]): string[] =>
  items.map((i) => (i === "-" ? "-" : "label" in i ? i.label : ""));

describe("the one Pause menu (board 174)", () => {
  it("offers the two lengths, then the models' setting, which is not a pause", () => {
    expect(labelsOf(pauseItems(false))).toEqual([
      "Pause for an hour",
      "Pause until I resume",
      "-",
      "Run models only when I say",
    ]);
  });

  it("ticks the models' setting while it is on", () => {
    const manual = pauseItems(true).find((i) => i !== "-" && "value" in i && i.value === "manual");
    expect(manual !== undefined && manual !== "-" && "checked" in manual ? manual.checked : undefined).toBe(true);
  });
});
