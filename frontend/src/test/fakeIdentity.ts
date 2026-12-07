// Tag identity in the fake API (ADR 0049): the tag field's kind prefix as
// Go reads it, "This is a different tag", Other names to look at, the
// relations and "Change the kind and merge". The checks and the relations
// are what a test sets; the rest works over the fake's vocabulary.

import { vi } from "vitest";
import type { AliasCheck, Relation, Tag, TagCompletion, TagKind } from "../api";
import { rejection } from "./rejection";

/** What of the fake's tag store tag identity reads and changes. */
export interface IdentityStore {
  vocabulary: Map<number, Tag>;
  carried: Map<number, Set<number>>;
  known: (id: number) => Tag;
}

/** What a test sets: the rows of Other names to look at, and a tag's relations. */
export interface IdentityData {
  checks: AliasCheck[];
  relations: Map<number, Relation[]>;
}

/** The keys of the tag field's prefix, as internal/search holds them. */
const KEYS: Readonly<Record<string, TagKind>> = {
  character: "character",
  series: "series",
  copyright: "series",
  person: "person",
  artist: "artist",
  medium: "medium",
  subject: "subject",
  general: "general",
  meta: "meta",
};

const fold = (text: string): string => text.trim().replace(/\s+/g, " ").toLowerCase();

/** The kind a prefix names and the name after it, unquoted; an unknown prefix is part of the name. */
export function splitKind(text: string): { kind: TagKind | ""; name: string } {
  const at = text.indexOf(":");
  const kind = at < 0 ? undefined : KEYS[text.slice(0, at).trim().toLowerCase()];
  if (kind === undefined) return { kind: "", name: text.trim().replace(/\s+/g, " ") };
  const name = text
    .slice(at + 1)
    .trim()
    .replace(/^"(.*)"$/, "$1")
    .replace(/\s+/g, " ");
  return { kind, name };
}

/** The tags of a kind (any for "") found for a name: the exact name first, then names holding it, then other names. */
function found(list: readonly Tag[], kind: TagKind | "", name: string): Tag[] {
  const want = fold(name);
  const inKind = list.filter((t) => kind === "" || t.type === kind);
  if (want === "") return inKind;
  const isExact = (t: Tag): boolean => fold(t.name) === want || (t.aliases ?? []).includes(want);
  const exact = inKind.filter(isExact);
  const holds = inKind.filter((t) => !isExact(t) && fold(t.name).includes(want));
  const other = inKind.filter(
    (t) => !isExact(t) && !fold(t.name).includes(want) && (t.aliases ?? []).some((a) => a.includes(want)),
  );
  return [...exact, ...holds, ...other];
}

/** The tag AddNew puts on for what is typed: of the kind by name or other name; else 0. */
export function matchOf(list: readonly Tag[], text: string): number {
  const { kind, name } = splitKind(text);
  const want = fold(name);
  const hit = list.find(
    (t) => (kind === "" || t.type === kind) && (fold(t.name) === want || (t.aliases ?? []).includes(want)),
  );
  return hit?.id ?? 0;
}

/** The calls of tag identity over the store. */
export function fakeIdentity(store: IdentityStore, act: () => Promise<void>, made: (name: string) => Tag) {
  const data: IdentityData = { checks: [], relations: new Map() };
  const all = (): Tag[] => [...store.vocabulary.values()];
  const spies = {
    completeTag: vi.fn(async (text: string): Promise<TagCompletion> => {
      const { kind, name } = splitKind(text);
      return {
        kind,
        name,
        tags: found(all(), kind, name)
          .slice(0, 50)
          .map((t) => t.id),
        match: name === "" ? 0 : matchOf(all(), text),
        choose: [],
      };
    }),
    splitAlias: vi.fn(async (tag: number, alias: string, kind: TagKind, name: string): Promise<Tag> => {
      await act();
      const was = store.known(tag);
      if (!(was.aliases ?? []).includes(alias)) throw rejection("not_found", "alias_unknown", { alias });
      store.vocabulary.set(tag, { ...was, aliases: (was.aliases ?? []).filter((a) => a !== alias) });
      data.checks = data.checks.filter((c) => !(c.tag === tag && c.text === alias));
      const there = all().find((t) => t.type === kind && fold(t.name) === fold(name));
      const out = there ?? { ...made(name), type: kind };
      store.vocabulary.set(out.id, out);
      return out;
    }),
    aliasesToCheck: vi.fn(async (): Promise<AliasCheck[]> => [...data.checks]),
    keepAlias: vi.fn(async (tag: number, alias: string): Promise<void> => {
      await act();
      store.known(tag);
      data.checks = data.checks.filter((c) => !(c.tag === tag && c.text === alias));
    }),
    relatedTags: vi.fn(async (tag: number): Promise<Relation[]> => data.relations.get(tag) ?? []),
    changeKindAndMerge: vi.fn(async (from: number, into: number): Promise<void> => {
      await act();
      const src = store.known(from);
      const dst = store.known(into);
      const on = new Set([...(store.carried.get(into) ?? []), ...(store.carried.get(from) ?? [])]);
      store.carried.set(into, on);
      store.vocabulary.set(into, { ...dst, aliases: [...new Set([...(dst.aliases ?? []), fold(src.name)])].sort() });
      store.vocabulary.delete(from);
      store.carried.delete(from);
    }),
  };
  /** The other names of a tag as Managed gives them: where each came from, and whether it is to check. */
  const otherNames = (t: Tag): Tag["otherNames"] =>
    (t.aliases ?? []).map((text) => ({
      text,
      origin: "manual",
      site: "",
      suspect: data.checks.some((c) => c.tag === t.id && c.text === text),
    }));
  const reset = (): void => {
    data.checks = [];
    data.relations.clear();
  };
  return { spies, data, otherNames, reset };
}
