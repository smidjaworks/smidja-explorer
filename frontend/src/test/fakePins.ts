// The pins of the fake API (board 34): kept in memory in the owner's order,
// with pins.changed sent after each change, as the Go side does.

import { vi } from "vitest";
import type { DirNode, ListView, Pin, PinList } from "../api";

/** Where the fake finds what is pinned: a folder's node, a file's folder and name. */
export interface PinTargets {
  dir: (id: number) => DirNode;
  file: (id: number) => { dir: number; path: string; name: string };
  act: () => Promise<void>;
  reject: (code: string, reason: string) => Error;
}

/** A pin as the Go side makes it: no name of its own, its kind's icon, in ink, reachable. */
const fresh = (pin: Pick<Pin, "kind" | "dir" | "file" | "path" | "name">, id: number): Pin => ({
  ...pin,
  id,
  label: "",
  icon: pin.kind === "dir" ? "folder" : "image",
  tint: "ink",
  away: "",
  nsfw: false,
  nsfwBy: null,
});

export function fakePins({ dir, file, act, reject }: PinTargets) {
  let list: Pin[] = [];
  let used = false;
  let next = 0;
  const listeners = new Set<() => void>();
  const changed = (): void => listeners.forEach((fn) => fn());

  const add = async (pin: Pick<Pin, "kind" | "dir" | "file" | "path" | "name">, at: number): Promise<Pin> => {
    await act();
    const had = list.find((p) => p.kind === pin.kind && p.dir === pin.dir && p.file === pin.file);
    if (had) return had;
    const made = fresh(pin, ++next);
    list.splice(Math.max(0, Math.min(at, list.length)), 0, made);
    used = true;
    changed();
    return made;
  };
  const edit = async (id: number, change: (p: Pin) => Pin): Promise<Pin> => {
    await act();
    const at = list.findIndex((p) => p.id === id);
    const was = list[at];
    if (!was) throw reject("not_found", "pin_unknown");
    const now = change(was);
    list[at] = now;
    changed();
    return now;
  };

  const spies = {
    pins: vi.fn(async (): Promise<PinList> => ({ rev: 0, pins: [...list], used })),
    pinDir: vi.fn(async (id: number, at: number): Promise<Pin> => {
      const d = dir(id);
      return add({ kind: "dir", dir: id, file: 0, path: d.path, name: d.name }, at);
    }),
    pinFile: vi.fn(async (id: number, at: number): Promise<Pin> => {
      const f = file(id);
      return add({ kind: "file", dir: f.dir, file: id, path: f.path, name: f.name }, at);
    }),
    unpin: vi.fn(async (id: number): Promise<void> => {
      await edit(id, (p) => p);
      list = list.filter((p) => p.id !== id);
      changed();
    }),
    renamePin: vi.fn(async (id: number, label: string): Promise<void> => {
      await edit(id, (p) => ({ ...p, label: label.trim() === p.name ? "" : label.trim() }));
    }),
    setPinIcon: vi.fn(async (id: number, icon: string, tint: string): Promise<void> => {
      await edit(id, (p) => ({ ...p, icon, tint }));
    }),
    movePin: vi.fn(async (id: number, to: number): Promise<void> => {
      const pin = await edit(id, (p) => p);
      list = list.filter((p) => p.id !== id);
      list.splice(Math.max(0, Math.min(to, list.length)), 0, pin);
      changed();
    }),
    lookAgainPin: vi.fn(async (id: number): Promise<Pin> => edit(id, (p) => ({ ...p, away: "" }))),
    pointPinAt: vi.fn(async (id: number, path: string): Promise<Pin> =>
      edit(id, (p) => ({ ...p, kind: "dir", path, name: path.slice(path.lastIndexOf("\\") + 1), away: "" })),
    ),
    onPinsChanged: vi.fn((fn: () => void): (() => void) => {
      listeners.add(fn);
      return () => listeners.delete(fn);
    }),
    saveFolded: vi.fn(async (_folded: readonly string[]): Promise<void> => act()),
    saveSidebarOrder: vi.fn(async (_order: readonly string[]): Promise<void> => act()),
    saveSidebarHidden: vi.fn(async (_hidden: readonly string[]): Promise<void> => act()),
    saveNotInLibraryHidden: vi.fn(async (_paths: readonly string[]): Promise<void> => act()),
    saveList: vi.fn(async (_name: string, _view: ListView): Promise<void> => act()),
  };

  /** Marks a pin's target as gone ("folder") or its drive as away ("drive"), as the Go side finds it. */
  const pinAway = (id: number, why: string): void => {
    list = list.map((p) => (p.id === id ? { ...p, away: why } : p));
  };
  const reset = (): void => {
    list = [];
    used = false;
    next = 0;
    listeners.clear();
  };
  return { spies, pinAway, reset };
}
