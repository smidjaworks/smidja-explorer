// Browse › Sources' dialogs (board 206) over a fake API: Add in two steps,
// Rename and Remove of a source the owner added, and a refusal kept in the
// dialog it came from.

import { beforeEach, describe, expect, it, vi } from "vitest";
import { controlsOf } from "./test/fakeApi";
import { rejection } from "./test/rejection";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const api = await import("./api");
const ms = await import("./marketsources");
const m = await import("./market");

/** A call whose answer is given later. */
function held<T>(): { promise: Promise<T>; answer: (v: T) => void } {
  let answer: (v: T) => void = () => undefined;
  const promise = new Promise<T>((resolve) => (answer = resolve));
  return { promise, answer };
}

beforeEach(() => {
  controlsOf(api).reset();
  m.resetMarket();
  ms.closeSourceDialog();
});

describe("a source's name", () => {
  it("is its address's host, or the address when it has none", () => {
    expect(ms.hostOf("https://market.example.org/v1")).toBe("market.example.org");
    expect(ms.hostOf("not an address")).toBe("not an address");
  });
});

describe("Add a source", () => {
  it("checks nothing until both the address and the key are typed", async () => {
    ms.startAddSource();
    ms.typeSource({ base: "https://market.example.org" });
    await ms.checkSource();
    expect(api.checkMarketSource).not.toHaveBeenCalled();
    expect(ms.sourceDialog.value?.kind).toBe("add");
  });

  it("asks to confirm the key's fingerprint, then adds the source and reads the sources again", async () => {
    ms.startAddSource();
    ms.typeSource({ base: " https://market.example.org/v1 ", key: " key " });
    await ms.checkSource();
    expect(api.checkMarketSource).toHaveBeenCalledWith("https://market.example.org/v1", "key");
    expect(ms.sourceDialog.value).toMatchObject({
      kind: "trust",
      name: "market.example.org",
      fingerprint: "q3mv 8tza 1kce 77rd",
    });
    await ms.trustSource();
    expect(api.addMarketSource).toHaveBeenCalledWith(
      "market.example.org",
      "https://market.example.org/v1",
      "key",
      "q3mv 8tza 1kce 77rd",
    );
    expect(ms.sourceDialog.value).toBeNull();
    expect(m.state.value?.sources.some((s) => s.name === "market.example.org")).toBe(true);
  });

  it("keeps a refused address in the dialog, and typing again clears the refusal", async () => {
    vi.mocked(api.checkMarketSource).mockRejectedValueOnce(rejection("invalid", "bad_key"));
    ms.startAddSource();
    ms.typeSource({ base: "https://market.example.org", key: "key" });
    await ms.checkSource();
    expect(ms.sourceDialog.value).toMatchObject({ kind: "add", busy: false, error: { reason: "bad_key" } });
    ms.typeSource({ key: "other" });
    expect(ms.sourceDialog.value).toMatchObject({ kind: "add", key: "other", error: null });
  });

  it("drops the check's answer when the dialog was closed meanwhile", async () => {
    const check = held<{ base: string; fingerprint: string }>();
    vi.mocked(api.checkMarketSource).mockReturnValueOnce(check.promise);
    ms.startAddSource();
    ms.typeSource({ base: "https://market.example.org", key: "key" });
    const checking = ms.checkSource();
    ms.closeSourceDialog();
    check.answer({ base: "https://market.example.org", fingerprint: "x" });
    await checking;
    expect(ms.sourceDialog.value).toBeNull();
  });

  it("keeps a refused trust in the second step", async () => {
    vi.mocked(api.addMarketSource).mockRejectedValueOnce(rejection("invalid", "source_exists"));
    ms.startAddSource();
    ms.typeSource({ base: "https://market.example.org", key: "key" });
    await ms.checkSource();
    await ms.trustSource();
    expect(ms.sourceDialog.value).toMatchObject({ kind: "trust", busy: false, error: { reason: "source_exists" } });
  });
});

describe("an answer that comes late", () => {
  it("of a check, changes no Add opened since", async () => {
    const check = held<{ base: string; fingerprint: string }>();
    vi.mocked(api.checkMarketSource).mockReturnValueOnce(check.promise);
    ms.startAddSource();
    ms.typeSource({ base: "https://one.example.org", key: "one" });
    const checking = ms.checkSource();
    ms.closeSourceDialog();
    ms.startAddSource();
    ms.typeSource({ base: "https://two.example.org" });
    check.answer({ base: "https://one.example.org", fingerprint: "x" });
    await checking;
    expect(ms.sourceDialog.value).toMatchObject({ kind: "add", base: "https://two.example.org", busy: false });
  });

  it("of a rename, closes no dialog opened since", async () => {
    const rename = held<undefined>();
    vi.mocked(api.renameMarketSource).mockReturnValueOnce(rename.promise);
    ms.startRenameSource("smidja", "Old");
    ms.typeSourceName("New");
    const renaming = ms.confirmRenameSource();
    ms.closeSourceDialog();
    ms.startRemoveSource("kana", "kana");
    rename.answer(undefined);
    await renaming;
    expect(ms.sourceDialog.value).toEqual({ kind: "remove", id: "kana", name: "kana" });
  });

  it("of a trust refused, says nothing in the Add opened since", async () => {
    let refuse: (err: unknown) => void = () => undefined;
    vi.mocked(api.addMarketSource).mockReturnValueOnce(new Promise((_, r) => (refuse = r)));
    ms.startAddSource();
    ms.typeSource({ base: "https://market.example.org", key: "key" });
    await ms.checkSource();
    const trusting = ms.trustSource();
    ms.closeSourceDialog();
    ms.startAddSource();
    ms.typeSource({ base: "https://market.example.org", key: "key" });
    await ms.checkSource();
    refuse(rejection("invalid", "source_exists"));
    await trusting;
    expect(ms.sourceDialog.value).toMatchObject({ kind: "trust", busy: false, error: null });
  });
});

describe("Rename and Remove", () => {
  it("renames a source to the name typed, trimmed, and asks nothing for an empty name", async () => {
    await m.loadState();
    const id = m.state.value?.sources[0]?.id ?? "";
    ms.startRenameSource(id, "Old");
    ms.typeSourceName("  ");
    await ms.confirmRenameSource();
    expect(api.renameMarketSource).not.toHaveBeenCalled();
    ms.typeSourceName(" Mine ");
    await ms.confirmRenameSource();
    expect(api.renameMarketSource).toHaveBeenCalledWith(id, "Mine");
    expect(ms.sourceDialog.value).toBeNull();
    expect(m.state.value?.sources.find((s) => s.id === id)?.name).toBe("Mine");
  });

  it("keeps a refused name in the dialog", async () => {
    vi.mocked(api.renameMarketSource).mockRejectedValueOnce(rejection("invalid", "name_taken"));
    ms.startRenameSource("smidja", "smidja marketplace");
    ms.typeSourceName("Taken");
    await ms.confirmRenameSource();
    expect(ms.sourceDialog.value).toMatchObject({ kind: "rename", busy: false, error: { reason: "name_taken" } });
  });

  it("removes the source once confirmed, and closes the question", async () => {
    await m.loadState();
    const id = m.state.value?.sources[0]?.id ?? "";
    ms.startRemoveSource(id, "smidja marketplace");
    expect(ms.sourceDialog.value).toEqual({ kind: "remove", id, name: "smidja marketplace" });
    await ms.confirmRemoveSource();
    expect(api.removeMarketSource).toHaveBeenCalledWith(id);
    expect(ms.sourceDialog.value).toBeNull();
  });
});
