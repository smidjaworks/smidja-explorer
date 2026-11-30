// Favourites, collections and saved views in the fake API (ADR 0046 §1 and
// §2, boards 40 and 41): kept in memory in the owner's order, each change a
// step of the fake's undo, with collections.changed or views.changed sent
// after it, as the Go side does. Favourites is always there and first.

import { vi } from "vitest";
import type { AddResult, Collection, SavedView, ViewInput } from "../api";
import type { Made } from "./fakeUndo";

/** What the fake needs from the rest: refusals, errors, a step of undo, and whether a file is gone from disk. */
export interface CollectionHooks {
  act: () => Promise<void>;
  reject: (code: string, reason: string, values?: Record<string, string>) => Error;
  made: (m: Made) => void;
  missing: (file: number) => boolean;
}

interface Kept {
  id: number;
  name: string;
  builtin: string;
  files: number[];
}

const FAVOURITES = "favourites";

const favourites = (): Kept => ({ id: 1, name: "Favourites", builtin: FAVOURITES, files: [] });

/** A set of listeners and the way to send to them. */
function sender() {
  const fns = new Set<() => void>();
  return {
    on: (fn: () => void): (() => void) => {
      fns.add(fn);
      return () => fns.delete(fn);
    },
    send: (): void => fns.forEach((fn) => fn()),
    clear: (): void => fns.clear(),
  };
}

export function fakeCollections({ act, reject, made, missing }: CollectionHooks) {
  let kept: Kept[] = [favourites()];
  let next = 1;
  const changed = sender();

  const shown = (k: Kept): Collection => ({
    id: k.id,
    name: k.name,
    builtin: k.builtin,
    files: k.files.length,
    missing: k.files.filter(missing).length,
  });
  const find = (id: number): Kept => {
    const k = kept.find((c) => c.id === id);
    if (!k) throw reject("not_found", "collection_unknown");
    return k;
  };
  const own = (id: number): Kept => {
    const k = find(id);
    if (k.builtin !== "") throw reject("invalid", "collection_builtin");
    return k;
  };
  const named = (name: string, but = 0): void => {
    if (name.trim() === "") throw reject("invalid", "collection_name_empty");
    if (kept.some((c) => c.id !== but && c.name.toLowerCase() === name.trim().toLowerCase())) {
      throw reject("invalid", "collection_name_taken", { name: name.trim() });
    }
  };
  const step = (action: string, k: Kept, files = 0, more: Record<string, string> = {}): void => {
    made({ action, files, args: { name: k.name, builtin: k.builtin, ...more } });
    changed.send();
  };
  const add = (k: Kept, files: readonly number[]): AddResult => {
    const fresh = files.filter((f, i) => !k.files.includes(f) && files.indexOf(f) === i);
    k.files = [...k.files, ...fresh];
    return { added: fresh.length, already: files.length - fresh.length };
  };

  const spies = {
    collections: vi.fn(async (): Promise<Collection[]> => kept.map(shown)),
    createCollection: vi.fn(async (name: string, files: readonly number[]): Promise<Collection> => {
      await act();
      named(name);
      const k: Kept = { id: ++next, name: name.trim(), builtin: "", files: [] };
      kept = [...kept, k];
      add(k, files);
      step("collection.create", k, k.files.length);
      return shown(k);
    }),
    renameCollection: vi.fn(async (id: number, name: string): Promise<void> => {
      await act();
      const k = own(id);
      named(name, id);
      const was = k.name;
      k.name = name.trim();
      step("collection.rename", { ...k, name: was }, 0, { newName: k.name });
    }),
    moveCollection: vi.fn(async (id: number, to: number): Promise<void> => {
      await act();
      const k = own(id);
      const rest = kept.filter((c) => c !== k);
      rest.splice(Math.max(1, Math.min(to, rest.length)), 0, k);
      kept = rest;
      step("collection.move", k);
    }),
    deleteCollection: vi.fn(async (id: number): Promise<void> => {
      await act();
      const k = own(id);
      kept = kept.filter((c) => c !== k);
      step("collection.delete", k, k.files.length);
    }),
    addToCollection: vi.fn(async (id: number, files: readonly number[]): Promise<AddResult> => {
      await act();
      const k = find(id);
      const r = add(k, files);
      step("collection.add", k, r.added);
      return r;
    }),
    removeFromCollection: vi.fn(async (id: number, files: readonly number[]): Promise<number> => {
      await act();
      const k = find(id);
      const before = k.files.length;
      k.files = k.files.filter((f) => !files.includes(f));
      step("collection.remove", k, before - k.files.length);
      return before - k.files.length;
    }),
    reorderCollection: vi.fn(async (id: number, files: readonly number[], to: number): Promise<void> => {
      await act();
      const k = find(id);
      const moved = files.filter((f) => k.files.includes(f));
      const rest = k.files.filter((f) => !moved.includes(f));
      rest.splice(Math.max(0, Math.min(to, rest.length)), 0, ...moved);
      k.files = rest;
      step("collection.reorder", k, moved.length);
    }),
    collectionFiles: vi.fn(async (id: number): Promise<number[]> => [...find(id).files]),
    collectionsOf: vi.fn(async (file: number): Promise<number[]> =>
      kept.filter((c) => c.files.includes(file)).map((c) => c.id),
    ),
    toggleFavourites: vi.fn(async (files: readonly number[]): Promise<boolean> => {
      const fav = find(1);
      const all = files.length > 0 && files.every((f) => fav.files.includes(f));
      if (all) await spies.removeFromCollection(1, files);
      else await spies.addToCollection(1, files);
      return !all;
    }),
    onCollectionsChanged: vi.fn(changed.on),
  };

  return {
    spies,
    /** The files of a collection in its order, for the listing; undefined when there is none such. */
    filesOf: (id: number): number[] | undefined => kept.find((c) => c.id === id)?.files,
    reset: (): void => {
      kept = [favourites()];
      next = 1;
      changed.clear();
    },
  };
}

export function fakeViews({ act, reject, made }: CollectionHooks) {
  let kept: SavedView[] = [];
  let next = 0;
  const changed = sender();

  const named = (name: string, but = 0): void => {
    if (name.trim() === "") throw reject("invalid", "view_name_empty");
    if (kept.some((v) => v.id !== but && v.name.toLowerCase() === name.trim().toLowerCase())) {
      throw reject("invalid", "view_name_taken", { name: name.trim() });
    }
  };
  const find = (id: number): SavedView => {
    const v = kept.find((x) => x.id === id);
    if (!v) throw reject("not_found", "view_unknown");
    return v;
  };
  const step = (action: string, name: string, more: Record<string, string> = {}): void => {
    made({ action, args: { name, ...more } });
    changed.send();
  };

  const spies = {
    savedViews: vi.fn(async (): Promise<SavedView[]> => kept.map((v) => ({ ...v }))),
    saveView: vi.fn(async (input: ViewInput): Promise<SavedView> => {
      await act();
      named(input.name);
      const view: SavedView = {
        id: ++next,
        name: input.name.trim(),
        query: input.query,
        dir: input.dir,
        path: "",
        away: "",
      };
      kept = [...kept, view];
      step("view.save", view.name);
      return view;
    }),
    updateView: vi.fn(async (id: number, input: ViewInput): Promise<void> => {
      await act();
      const was = find(id);
      named(input.name, id);
      kept = kept.map((v) =>
        v.id === id ? { ...v, name: input.name.trim(), query: input.query, dir: input.dir, away: "" } : v,
      );
      step("view.update", was.name, { newName: input.name.trim() });
    }),
    moveView: vi.fn(async (id: number, to: number): Promise<void> => {
      await act();
      const view = find(id);
      const rest = kept.filter((v) => v !== view);
      rest.splice(Math.max(0, Math.min(to, rest.length)), 0, view);
      kept = rest;
      step("view.move", view.name);
    }),
    deleteView: vi.fn(async (id: number): Promise<void> => {
      await act();
      const view = find(id);
      kept = kept.filter((v) => v !== view);
      step("view.delete", view.name);
    }),
    onViewsChanged: vi.fn(changed.on),
  };

  return {
    spies,
    /** Marks a view's folder as gone, as Go does when the folder's row is. */
    away: (id: number, why: string): void => {
      kept = kept.map((v) => (v.id === id ? { ...v, away: why } : v));
    },
    reset: (): void => {
      kept = [];
      next = 0;
      changed.clear();
    },
  };
}
