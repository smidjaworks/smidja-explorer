// The names of the models, from their catalogue entries (ADR 0047 §15):
// review's "Found from", the viewer's "Taggers on this file" and the queue
// name a model by the name its entry gives, never by its ID. They are read
// once, and again when a model shows up that was not among them.

import { signal } from "@preact/signals";
import * as api from "./api";

/** The names by model ID; empty until read. */
export const names = signal<ReadonlyMap<string, string>>(new Map());

let reading: Promise<void> | null = null;
const asked = new Set<string>(); // IDs read again for once already

/** Reads the names; one read at a time. */
export function load(): Promise<void> {
  reading ??= api
    .modelNames()
    .then((m) => {
      names.value = m;
    })
    .catch(() => undefined)
    .finally(() => {
      reading = null;
    });
  return reading;
}

/** A model's name, its ID while the name is not known; an unknown ID has the names read again, once. */
export function nameOf(id: string): string {
  const name = names.value.get(id);
  if (name !== undefined) return name;
  if (id !== "" && !asked.has(id)) {
    asked.add(id);
    void load();
  }
  return id;
}
