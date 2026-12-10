import { describe, expect, it } from "vitest";
import { extensionFixture as ext, PROFILE } from "./test/fakeExtensions";
import {
  attentionCount,
  failureKey,
  failureWords,
  needsReview,
  profileFrom,
  profileOf,
  reviewTicks,
  shownBy,
  stateOf,
  tick,
  textIn,
} from "./extensionstate";

const profile = profileFrom(PROFILE);

describe("an extension's state", () => {
  it("is Off for every row while the switch for all is off", () => {
    expect(stateOf(ext({ off: "failures", on: false }), false)).toBe("allOff");
  });

  it("names why it is off before what it needs", () => {
    expect(stateOf(ext({ on: false, off: "failures" }), true)).toBe("failures");
    expect(stateOf(ext({ on: false, off: "changed" }), true)).toBe("changed");
    expect(stateOf(ext({ reach: "unavailable" }), true)).toBe("needs");
    expect(stateOf(ext({ reach: "needs_runtime" }), true)).toBe("needsRuntime");
    expect(stateOf(ext({ asksMore: ["file.path"] }), true)).toBe("asksMore");
  });

  it("asks for a review while its command is not the one agreed", () => {
    const run = { ...ext().run, runtime: "docker", command: "docker run x", agreed: "" };
    expect(needsReview(ext({ run }))).toBe(true);
    expect(stateOf(ext({ run }), true)).toBe("review");
    expect(needsReview(ext({ run: { ...run, agreed: "docker run x" } }))).toBe(false);
  });

  it("reads its reach only while it is on", () => {
    expect(stateOf(ext({ reach: "not_reachable" }), true)).toBe("notReachable");
    expect(stateOf(ext({ reach: "not_ready" }), true)).toBe("notReady");
    expect(stateOf(ext({ reach: "not_reachable", on: false, off: "owner" }), true)).toBe("off");
    expect(stateOf(ext(), true)).toBe("on");
  });
});

describe("the filters", () => {
  const list = [ext(), ext({ id: "b", on: false, off: "owner" }), ext({ id: "c", off: "failures", on: false })];

  it("count what needs attention, never On or Off", () => {
    expect(attentionCount(list, true)).toBe(1);
    expect(attentionCount(list, false)).toBe(0);
  });

  it("show the extensions switched on, and those that need attention", () => {
    expect(list.filter((e) => shownBy("on", e, true)).map((e) => e.id)).toEqual(["dead-links"]);
    expect(list.filter((e) => shownBy("attention", e, true)).map((e) => e.id)).toEqual(["c"]);
    expect(list.filter((e) => shownBy("all", e, true))).toHaveLength(3);
  });
});

describe("the review's ticks", () => {
  it("start with what is granted and what the profile offers ticked", () => {
    const e = ext({ asked: ["file.facts", "file.path", "file.md5"], granted: ["file.facts"] });
    expect(reviewTicks(profile, e)).toEqual(["file.facts", "file.md5"]);
  });

  it("tick what is asked anew by the profile's offer, as the update review does", () => {
    const e = ext({ asked: ["file.facts"], granted: ["file.facts"], asksMore: ["file.md5", "file.path"] });
    expect(reviewTicks(profile, e)).toEqual(["file.facts", "file.md5"]);
  });

  it("leave a permission the profile lacks unticked", () => {
    expect(profileOf(profile, "files.burn")).toEqual({ group: "give", offered: "unticked" });
    expect(reviewTicks(profile, ext({ asked: ["files.burn", "file.md5"], granted: [] }))).toEqual(["file.md5"]);
    expect(profileOf(profileFrom([{ name: "x", group: "later", offered: "maybe" }]), "x").offered).toBe("unticked");
  });

  it("change one at a time and never take one always given", () => {
    expect(tick(profile, ["file.facts"], "tags.add", true)).toEqual(["file.facts", "tags.add"]);
    expect(tick(profile, ["file.facts", "tags.add"], "tags.add", false)).toEqual(["file.facts"]);
    expect(tick(profile, ["file.facts"], "file.facts", false)).toEqual(["file.facts"]);
  });
});

describe("an extension's text", () => {
  it("is the language's, else English, else its ID", () => {
    expect(textIn({ en: "Dead links", cs: "Mrtvé odkazy" }, "cs", "x")).toBe("Mrtvé odkazy");
    expect(textIn({ en: "Dead links" }, "cs", "x")).toBe("Dead links");
    expect(textIn({}, "cs", "x")).toBe("x");
  });
});

describe("a failure's words", () => {
  it("are the catalogue's key by the kind, none for one it lacks", () => {
    expect(failureKey("timed_out")).toBe("ext.failure.timed_out");
    expect(failureKey("extension_off")).toBe("ext.failure.extension_off");
    expect(failureKey("toString")).toBeUndefined();
  });

  it("read a kind the catalogue lacks as the other failure, never raw, with the tool's code", () => {
    expect(failureWords("timed_out", "")).toEqual({ key: "ext.failure.timed_out", values: { code: "" } });
    expect(failureWords("brand_new", "E42")).toEqual({ key: "ext.failure.other", values: { code: "E42" } });
  });
});
