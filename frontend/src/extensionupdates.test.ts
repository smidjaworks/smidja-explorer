import { beforeEach, describe, expect, it } from "vitest";
import type { ExtensionReview } from "./api";
import { list } from "./extensionlist";
import { groupedKey, stateOf } from "./extensionstate";
import { cancelUpdate, openUpdate, tickUpdate, updateTicks, versionDialog } from "./extensionupdates";
import { extensionFixture as ext, PROFILE } from "./test/fakeExtensions";

const review = (patch: Partial<ExtensionReview> = {}): ExtensionReview => ({
  id: "source-lookup",
  about: {},
  source: "",
  newKeyOf: "",
  level: "signed",
  minLevel: "",
  name: { en: "Source lookup" },
  version: "0.2.0",
  installed: "0.1.0",
  case: "update",
  file: "source-lookup-0.2.0.smidja-extension",
  openedMs: 0,
  signer: "ed25519:k7qx2mfa",
  before: "ed25519:k7qx2mfa",
  newPermissions: ["tags.add", "file.path"],
  newHosts: [],
  newSourceHosts: false,
  newCommands: [],
  runChanged: false,
  iconFallback: false,
  checks: [],
  ...patch,
});

describe("an update", () => {
  beforeEach(() => {
    list.value = { on: true, extensions: [], notice: null, profile: PROFILE, minLevel: "any" };
  });

  it("ticks the new permissions the profile offers ticked, not those it warns of", () => {
    expect(updateTicks(review())).toEqual(["tags.add"]);
  });

  it("is reviewed with what is ticked, and Cancel keeps it waiting in Go", () => {
    openUpdate(review());
    tickUpdate("tags.add", false);
    const d = versionDialog.value;
    expect(d?.kind === "update" ? d.ticked : null).toEqual([]);
    cancelUpdate();
    expect(versionDialog.value).toBeNull();
  });

  it("waiting is the state of an extension that needs nothing else", () => {
    expect(stateOf(ext({ waiting: "0.2.0" }), true)).toBe("updateWaiting");
    expect(stateOf(ext({ waiting: "0.2.0", off: "failures", on: false }), true)).toBe("failures");
  });

  it("names its key in groups of four", () => {
    expect(groupedKey("ed25519:k7qx2mfa9d")).toBe("K7QX 2MFA 9D");
    expect(groupedKey("")).toBe("");
  });
});
