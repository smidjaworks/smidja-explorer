// The list of what is kept up to date with Go: its order, and that every
// module that listens to Go's events is on it. The second part reads the
// sources as text: a module of src/ that exports `listen` registers itself
// and is loaded by liveparts.ts, or is in `elsewhere` below with who starts it.

import { describe, expect, it, vi } from "vitest";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

/** The modules of src/, by path, as text. */
const sources: Readonly<Record<string, string>> = import.meta.glob<string>(["./*.ts", "!./*.test.ts"], {
  query: "?raw",
  import: "default",
  eager: true,
});

/** The modules whose `listen` is started by something other than the list, each with what starts it. */
const elsewhere: Readonly<Record<string, string>> = {
  closing: "app.tsx starts it before Boot, which hands over what was asked before",
  walking: "state.ts gives it what a walk found, when the browser starts",
  filelogview: "it listens when its tab is first opened",
  assistants: "Settings › Assistants listens while it is drawn",
  storage: "Settings › Storage listens while it is drawn",
  taggercompare: "the comparison of the taggers listens while it is drawn",
};

const nameOf = (path: string): string => path.replace(/^\.\//, "").replace(/\.ts$/, "");

describe("the list", () => {
  it("runs the parts in the order they registered, each after the parts it names", async () => {
    vi.resetModules();
    const { live, names, listenAll, readAllAgain } = await import("./live");
    const ran: string[] = [];
    live("b", { listen: () => ran.push("b"), readAgain: () => ran.push("b again"), after: ["c", "nobody"] });
    live("a", { listen: () => ran.push("a") });
    live("c", { readAgain: () => ran.push("c again"), after: ["a"] });
    expect(names()).toEqual(["a", "c", "b"]);
    listenAll();
    expect(ran).toEqual(["a", "b"]);
    ran.length = 0;
    readAllAgain();
    expect(ran).toEqual(["c again", "b again"]);
  });

  it("starts early, hands Boot over and tells each topic to the parts that follow it, in order", async () => {
    vi.resetModules();
    const { live, startEarly, bootAll, tell } = await import("./live");
    const ran: string[] = [];
    live("b", { early: () => ran.push("b early"), onTags: (files, all) => ran.push(`b tags ${files.join()} ${all}`) });
    live("a", {
      booted: (boot) => ran.push(`a booted ${boot === null}`),
      onCounts: (change) => ran.push(`a counts ${change.review}`),
    });
    live("c", {
      early: () => ran.push("c early"),
      onTags: () => ran.push("c tags"),
      onSources: () => ran.push("c sources"),
      after: ["b"],
    });
    startEarly();
    bootAll(null);
    tell("onTags", [1, 2], false);
    tell("onSources");
    tell("onThumbs", [], true);
    expect(ran).toEqual(["b early", "c early", "a booted true", "b tags 1,2 false", "c tags", "c sources"]);
  });

  it("ends when two parts name each other, and keeps the last to register a name", async () => {
    vi.resetModules();
    const { live, names, listenAll } = await import("./live");
    const ran: string[] = [];
    live("a", { listen: () => ran.push("first a"), after: ["b"] });
    live("b", { listen: () => ran.push("b"), after: ["a"] });
    live("a", { listen: () => ran.push("a"), after: ["b"] });
    expect(names().sort()).toEqual(["a", "b"]);
    listenAll();
    expect(ran.sort()).toEqual(["a", "b"]);
  });
});

describe("the parts of the app", () => {
  it("are every module that exports listen, but those started elsewhere", async () => {
    vi.resetModules();
    const { names } = await import("./live");
    await import("./liveparts");
    const registered = new Set(names());
    const listening = Object.entries(sources)
      .filter(([, text]) => /^export (async )?(function|const) listen\b/m.test(text))
      .map(([path]) => nameOf(path));
    expect(listening.length).toBeGreaterThan(20);
    expect(listening.filter((name) => !registered.has(name) && !(name in elsewhere))).toEqual([]);
    expect(Object.keys(elsewhere).filter((name) => registered.has(name) || !listening.includes(name))).toEqual([]);
  });

  it("are each named after their module, loaded by liveparts.ts, and name only parts there are", async () => {
    vi.resetModules();
    const { names, partOf } = await import("./live");
    await import("./liveparts");
    const loaded = [...(sources["./liveparts.ts"] ?? "").matchAll(/^import "\.\/(\w+)";$/gm)].map((m) => m[1]);
    expect(names().sort()).toEqual([...loaded].sort());
    for (const name of names()) {
      expect(sources[`./${name}.ts`], name).toContain(`live("${name}",`);
      expect((partOf(name)?.after ?? []).filter((before) => !names().includes(before))).toEqual([]);
    }
  });

  it("start in an order that tells first the parts told first before: those that share an event", async () => {
    vi.resetModules();
    const { names } = await import("./live");
    await import("./liveparts");
    const order = names();
    const before = (a: string, b: string): boolean => order.indexOf(a) < order.indexOf(b);
    expect(before("jobs", "queuelines")).toBe(true);
    expect(before("queuelines", "findsimilar")).toBe(true);
    expect(before("outside", "models")).toBe(true);
    expect(before("models", "findsimilar")).toBe(true);
    expect(before("sequences", "seqlist")).toBe(true);
    expect(before("undo", "photorules")).toBe(true);
    expect(before("describing", "descriptionsview")).toBe(true);
  });
});

describe("the topics", () => {
  it("are listened to by liveevents.ts alone", () => {
    const subscribing = Object.entries(sources)
      .filter(([, text]) => /\bapi\.on(ThumbsReady|TagsChanged|CountsChanged|SourcesChanged)\(/.test(text))
      .map(([path]) => nameOf(path));
    expect(subscribing).toEqual(["liveevents"]);
  });

  it("tell tagging first of tags changed, before the parts that read what it read", async () => {
    vi.resetModules();
    const { names, partOf } = await import("./live");
    await import("./liveparts");
    const onTags = names().filter((name) => partOf(name)?.onTags !== undefined);
    expect(onTags[0]).toBe("tagging");
    expect(onTags).toEqual(expect.arrayContaining(["duplicates", "filemodels", "viewer", "review", "savedviews"]));
    expect(names().filter((name) => partOf(name)?.onThumbs !== undefined)[0]).toBe("rows");
  });
});
