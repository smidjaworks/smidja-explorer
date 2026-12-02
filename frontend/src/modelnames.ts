// The names of the models, from their catalogue entries (ADR 0047 §15):
// the whole name where the model itself is the subject (the viewer's
// "Taggers on this file", the queue, Settings › Models, every tooltip),
// and the short name where a model says where something came from (the
// source chips, review's "Found from", the Why lines; board 60). They are
// names the catalogue owns: data, not interface text. They are read once,
// and again when a model shows up that was not among them.

import { signal } from "@preact/signals";
import * as api from "./api";

/** The whole names by model ID; empty until read. */
export const names = signal<ReadonlyMap<string, string>>(new Map());
/** The short names by model ID; a model without one is called by its whole name. */
export const shorts = signal<ReadonlyMap<string, string>>(new Map());

let reading: Promise<void> | null = null;
const asked = new Set<string>(); // IDs read again for once already

/** Reads the names; one read at a time. */
export function load(): Promise<void> {
  reading ??= api
    .modelNames()
    .then((m) => {
      names.value = new Map([...m].map(([id, n]) => [id, n.name]));
      shorts.value = new Map([...m].map(([id, n]) => [id, n.short]));
    })
    .catch(() => undefined)
    .finally(() => {
      reading = null;
    });
  return reading;
}

/** A model's whole name, its ID while the name is not known; an unknown ID has the names read again, once. */
export function nameOf(id: string): string {
  const name = names.value.get(id);
  if (name !== undefined) return name;
  if (id !== "" && !asked.has(id)) {
    asked.add(id);
    void load();
  }
  return id;
}

/** A model's short name, for where it says where something came from: else its whole name, else its ID. */
export const shortNameOf = (id: string): string => shorts.value.get(id) ?? nameOf(id);
